import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/calls/calls.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/holds/state.dart';

List<Map<String, Object>> holdsOf(CompilationUnit unit, Lines lines) {
  final collector = _HoldCollector(lines, importPrefixes(unit));
  unit.accept(collector);
  return collector.holds
    ..sort((left, right) => (left['line'] as int) - (right['line'] as int));
}

class _HoldCollector extends RecursiveAstVisitor<void> {
  _HoldCollector(this.lines, this.prefixes);

  final Lines lines;
  final Map<String, String> prefixes;
  final holds = <Map<String, Object>>[];
  final frames = <Frame>[];

  @override
  void visitBlockFunctionBody(BlockFunctionBody node) =>
      _scoped(() => super.visitBlockFunctionBody(node));

  @override
  void visitExpressionFunctionBody(ExpressionFunctionBody node) =>
      _scoped(() => super.visitExpressionFunctionBody(node));

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    if (frames.isNotEmpty) {
      frames.last.declared.add(node.name.lexeme);
      _bind(node.name.lexeme, node.initializer);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final target = node.leftHandSide;
    if (node.operator.type == TokenType.EQ && target is SimpleIdentifier) {
      if (node.parent is ExpressionStatement) {
        _bind(target.name, node.rightHandSide);
      } else if (frames.isNotEmpty) {
        // An assignment used as a value hands the handle to whatever reads it.
        frames.last.of(target.name).isDropped = true;
      }
    }
    super.visitAssignmentExpression(node);
  }

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (frames.isNotEmpty) _use(node);
  }

  void _scoped(void Function() visit) {
    final frame = Frame();
    frames.add(frame);
    visit();
    frames.removeLast();
    holds.addAll(frame.kept());
  }

  void _bind(String handle, Expression? value) {
    final current = _unwrapped(value);
    if (frames.isEmpty || current is! MethodInvocation) return;
    final callee = calleeOf(current, prefixes)..remove('local');
    frames.last.opened.add({
      'line': lines.at(current.offset),
      'handle': handle,
      ...callee,
    });
  }

  void _use(SimpleIdentifier node) {
    AstNode child = node;
    var parent = node.parent;
    while (parent is ParenthesizedExpression ||
        (parent is PostfixExpression &&
            parent.operator.type == TokenType.BANG)) {
      child = parent!;
      parent = child.parent;
    }
    if (parent == null || onlySpells(parent, child)) return;
    // A use from an inner body hands the value of an outer name to that body.
    for (final outer in frames.take(frames.length - 1)) {
      outer.of(node.name).isDropped = true;
    }
    frames.last.of(node.name).read(parent, child, prefixes);
  }
}

Expression? _unwrapped(Expression? value) => switch (value) {
  ParenthesizedExpression(:final expression) => _unwrapped(expression),
  AwaitExpression(:final expression) => _unwrapped(expression),
  AsExpression(:final expression) => _unwrapped(expression),
  PostfixExpression(:final operator, :final operand)
      when operator.type == TokenType.BANG =>
    _unwrapped(operand),
  _ => value,
};
