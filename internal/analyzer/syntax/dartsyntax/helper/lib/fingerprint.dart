import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/syntactic_entity.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'frame.dart';
import 'lines.dart';

final _cache = Expando<Map<String, Map<String, Object>>>();

Map<String, Object> fingerprintFacts(CompilationUnit unit, Frame frame) {
  final shapes = _cache[unit] ??= _shapesOf(unit);
  return shapes['${frame.name}@${frame.line}'] ?? const {};
}

Map<String, Map<String, Object>> _shapesOf(CompilationUnit unit) {
  final collector = _ShapeCollector(Lines(unit.lineInfo));
  unit.accept(collector);
  return collector.shapes;
}

class _ShapeCollector extends RecursiveAstVisitor<void> {
  _ShapeCollector(this.lines);

  final Lines lines;
  final shapes = <String, Map<String, Object>>{};

  void _record(
    String name,
    Token first,
    List<AstNode?> signature,
    FunctionBody body,
  ) {
    final shape = StringBuffer();
    for (final part in signature) {
      _describe(shape, part);
    }
    _describe(shape, body);
    final text = shape.toString();
    final counter = _StatementCounter();
    body.accept(counter);
    shapes['$name@${lines.of(first)}'] = {
      'fingerprint': text,
      'statements': counter.count,
    };
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    if (!node.isGetter && !node.isSetter) {
      _record(
        node.name.lexeme,
        node.firstTokenAfterCommentAndMetadata,
        [
          node.returnType,
          node.functionExpression.typeParameters,
          node.functionExpression.parameters,
        ],
        node.functionExpression.body,
      );
    }
    super.visitFunctionDeclaration(node);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    if (!node.isGetter && !node.isSetter) {
      _record(
        node.name.lexeme,
        node.firstTokenAfterCommentAndMetadata,
        [node.returnType, node.typeParameters, node.parameters],
        node.body,
      );
    }
    super.visitMethodDeclaration(node);
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {
    final parent = node.parent;
    if (parent is VariableDeclaration && parent.initializer == node) {
      _record(
        parent.name.lexeme,
        node.beginToken,
        [node.typeParameters, node.parameters],
        node.body,
      );
    }
    super.visitFunctionExpression(node);
  }
}

void _describe(StringBuffer shape, SyntacticEntity? entity) {
  if (entity is Token) {
    shape.write('(${entity.lexeme})');
    return;
  }
  if (entity is! AstNode) return;
  shape.write('(${entity.runtimeType}');
  for (final child in entity.childEntities) {
    _describe(shape, child);
  }
  shape.write(')');
}

class _StatementCounter extends GeneralizingAstVisitor<void> {
  var count = 0;

  @override
  void visitStatement(Statement node) {
    if (node is! Block && node is! EmptyStatement) count++;
    super.visitStatement(node);
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {}
}
