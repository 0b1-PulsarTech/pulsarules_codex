import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> swallowsOf(CompilationUnit unit, Lines lines) {
  final collector = _SwallowCollector(lines);
  unit.accept(collector);
  return collector.found;
}

class _SwallowCollector extends RecursiveAstVisitor<void> {
  _SwallowCollector(this.lines);

  final Lines lines;
  final found = <Map<String, Object>>[];

  @override
  void visitCatchClause(CatchClause node) {
    final type = node.exceptionType;
    _add(
      node,
      _blockKind(node.body),
      type == null
          ? const []
          : [type.toSource().replaceAll(RegExp(r'<.*$|\?'), '')],
    );
    super.visitCatchClause(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    final args = node.argumentList.arguments;
    if (node.methodName.name == 'catchError' && args.length == 1) {
      final handler = args.first.argumentExpression;
      if (handler is FunctionExpression) {
        _add(handler, _bodyKind(handler.body), const []);
      }
    }
    super.visitMethodInvocation(node);
  }

  void _add(AstNode node, String? kind, List<String> types) {
    if (kind == null) return;
    found.add({
      'line': lines.at(node.offset),
      'endLine': lines.endOf(node),
      'kind': kind,
      'types': types,
    });
  }
}

String? _bodyKind(FunctionBody body) {
  if (body is BlockFunctionBody) return _blockKind(body.block);
  if (body is ExpressionFunctionBody && _isDefault(body.expression)) {
    return 'default';
  }
  return null;
}

String? _blockKind(Block block) {
  var kind = 'empty';
  for (final statement in block.statements) {
    if (statement is EmptyStatement || statement is ContinueStatement) continue;
    if (statement is! ReturnStatement) return null;
    final value = statement.expression;
    if (value != null && !_isDefault(value)) return null;
    kind = 'default';
  }
  return kind;
}

bool _isDefault(Expression value) => switch (value.unParenthesized) {
  NullLiteral() ||
  BooleanLiteral() ||
  IntegerLiteral() ||
  DoubleLiteral() => true,
  SimpleStringLiteral(value: final text) => text.isEmpty,
  ListLiteral(elements: final items) => items.isEmpty,
  SetOrMapLiteral(elements: final items) => items.isEmpty,
  _ => false,
};
