import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/loops/mentions.dart';

const _writes = {
  'write',
  'writeln',
  'writeAll',
  'print',
  'jsonEncode',
  'writeAsString',
  'writeAsStringSync',
  'writeAsLines',
  'writeAsLinesSync',
  'send',
};

Map<String, Object> flowOf(
  Lines lines,
  AstNode body,
  ForStatement loop,
  String target,
) {
  final flow = _Flow(lines, loop, target);
  body.accept(flow);
  final first = flow.leaks.isEmpty
      ? null
      : flow.leaks.reduce(
          (best, next) => next.offset < best.offset ? next : best,
        );
  return {
    'target': target,
    'line': lines.at(loop.offset),
    'sorted': flow.sorts.any(
      (offset) => first == null || offset < first.offset,
    ),
    if (first != null) ...{
      'leak': first.kind,
      'leakLine': first.line,
      'leakDetail': first.detail,
    },
  };
}

class _Leak {
  _Leak(this.offset, this.line, this.kind, this.detail);

  final int offset;
  final int line;
  final String kind;
  final String detail;
}

class _Flow extends RecursiveAstVisitor<void> {
  _Flow(this.lines, this.loop, this.target);

  final Lines lines;
  final ForStatement loop;
  final String target;
  final leaks = <_Leak>[];
  final sorts = <int>[];

  @override
  void visitFunctionExpression(FunctionExpression node) {}

  void _leak(AstNode at, String kind, String detail) =>
      leaks.add(_Leak(at.offset, lines.at(at.offset), kind, detail));

  @override
  void visitReturnStatement(ReturnStatement node) {
    final value = node.expression;
    if (node.offset >= loop.end &&
        value != null &&
        mentions(value, target, skipCalls: true)) {
      _leak(node, 'return', 'return');
    }
    super.visitReturnStatement(node);
  }

  @override
  void visitYieldStatement(YieldStatement node) {
    if (node.offset >= loop.end &&
        mentions(node.expression, target, skipCalls: true)) {
      _leak(node, 'return', 'yield');
    }
    super.visitYieldStatement(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    if (node.offset >= loop.end) _call(node);
    super.visitMethodInvocation(node);
  }

  void _call(MethodInvocation node) {
    final name = node.methodName.name;
    final receiver = node.realTarget?.toSource();
    final detail = receiver == null ? name : '$receiver.$name';
    if (isSortOf(node, target)) {
      sorts.add(node.offset);
    } else if (name == 'join' && receiver == target) {
      _leak(node, 'join', detail);
    } else if (_writes.contains(name) &&
        mentions(node.argumentList, target, skipCalls: false)) {
      _leak(node, 'write', detail);
    }
  }

  @override
  void visitForStatement(ForStatement node) {
    final parts = node.forLoopParts;
    if (node.offset >= loop.end &&
        parts is ForEachParts &&
        parts.iterable.toSource() == target) {
      final writer = _WriteFinder();
      node.body.accept(writer);
      if (writer.found case final name?) _leak(node, 'write', name);
    }
    super.visitForStatement(node);
  }
}

class _WriteFinder extends RecursiveAstVisitor<void> {
  String? found;

  @override
  void visitMethodInvocation(MethodInvocation node) {
    if (_writes.contains(node.methodName.name)) {
      found ??= node.realTarget == null
          ? node.methodName.name
          : '${node.realTarget!.toSource()}.${node.methodName.name}';
    }
    super.visitMethodInvocation(node);
  }
}
