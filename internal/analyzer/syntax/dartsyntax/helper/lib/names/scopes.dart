import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> scopesOf(CompilationUnit unit, Lines lines) {
  final collector = _ScopeCollector(lines);
  unit.accept(collector);
  return collector.scopes;
}

class _Frame {
  _Frame(this.line);

  final int line;
  int id = 0;
  List<Map<String, Object>>? names;
}

class _ScopeCollector extends RecursiveAstVisitor<void> {
  _ScopeCollector(this.lines);

  final Lines lines;
  final scopes = <Map<String, Object>>[];
  final _stack = <_Frame>[];
  int _seq = 0;

  void _within(AstNode node, void Function() visit) {
    _stack.add(_Frame(lines.at(node.offset)));
    visit();
    _stack.removeLast();
  }

  void _declare(Token? name, {bool isLiteralParam = false}) {
    if (name == null || isBlankName(name.lexeme)) return;
    final frame = _stack.last;
    if (frame.id == 0) {
      final parent = _stack.reversed
          .skip(1)
          .firstWhere((outer) => outer.id != 0, orElse: () => _Frame(0));
      final names = <Map<String, Object>>[];
      frame
        ..id = scopes.length + 1
        ..names = names;
      scopes.add({
        'id': frame.id,
        'parent': parent.id,
        'line': frame.line,
        'names': names,
      });
    }
    frame.names!.add({
      'name': name.lexeme,
      'line': lines.of(name),
      'seq': ++_seq,
      if (isLiteralParam) 'literalParam': true,
    });
  }

  void _declareParams(
    FormalParameterList? params, {
    bool isLiteral = false,
  }) {
    for (final param in params?.parameters ?? const <FormalParameter>[]) {
      _declare(param.name, isLiteralParam: isLiteral);
    }
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {
    final isLiteral = node.parent is! FunctionDeclaration;
    _within(node, () {
      _declareParams(node.parameters, isLiteral: isLiteral);
      node.body.accept(this);
    });
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _within(node, () {
      _declareParams(node.parameters);
      node.body.accept(this);
    });
  }

  @override
  void visitConstructorDeclaration(ConstructorDeclaration node) {
    _within(node, () {
      _declareParams(node.parameters);
      for (final init in node.initializers) {
        init.accept(this);
      }
      node.body.accept(this);
    });
  }

  @override
  void visitBlock(Block node) => _within(node, () => super.visitBlock(node));

  @override
  void visitVariableDeclarationStatement(VariableDeclarationStatement node) {
    for (final variable in node.variables.variables) {
      variable.initializer?.accept(this);
      _declare(variable.name);
    }
  }

  @override
  void visitFunctionDeclarationStatement(FunctionDeclarationStatement node) {
    _declare(node.functionDeclaration.name);
    super.visitFunctionDeclarationStatement(node);
  }

  @override
  void visitForStatement(ForStatement node) {
    _within(node, () {
      final parts = node.forLoopParts;
      if (parts is ForPartsWithDeclarations) {
        for (final variable in parts.variables.variables) {
          _declare(variable.name);
        }
      } else if (parts is ForEachPartsWithDeclaration) {
        _declare(parts.loopVariable.name);
      }
      super.visitForStatement(node);
    });
  }

  @override
  void visitCatchClause(CatchClause node) {
    _within(node, () {
      _declare(node.exceptionParameter?.name);
      _declare(node.stackTraceParameter?.name);
      super.visitCatchClause(node);
    });
  }
}
