import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';

import 'package:pulsarules_dart_summary/calls/calls.dart';

class Frame {
  final declared = <String>{};
  final opened = <Map<String, Object>>[];
  final states = <String, HandleState>{};

  HandleState of(String name) => states.putIfAbsent(name, HandleState.new);

  // A parameter and a name of an outer function are not declared here.
  Iterable<Map<String, Object>> kept() sync* {
    for (final hold in opened) {
      final handle = hold['handle'] as String;
      final state = of(handle);
      if (state.isDropped || !declared.contains(handle)) continue;
      yield {
        ...hold,
        if (state.uses.isNotEmpty) 'uses': state.uses.toList(),
        if (state.given.isNotEmpty) 'given': state.given.toList(),
      };
    }
  }
}

bool onlySpells(AstNode parent, AstNode child) =>
    (parent is PropertyAccess && parent.propertyName == child) ||
    (parent is PrefixedIdentifier && parent.identifier == child) ||
    // A name called with no target is the value itself being called.
    (parent is MethodInvocation &&
        parent.methodName == child &&
        parent.target != null) ||
    parent is Label ||
    (parent is AssignmentExpression &&
        parent.operator.type == TokenType.EQ &&
        parent.leftHandSide == child);

class HandleState {
  // Dart sets keep insertion order.
  final uses = <String>{};
  final given = <String>{};
  var isDropped = false;

  void read(AstNode parent, AstNode child, Map<String, String> prefixes) {
    switch (parent) {
      case PrefixedIdentifier(:final prefix, :final identifier)
          when prefix == child:
        uses.add('${identifier.name}@value');
      case PropertyAccess(:final target, :final propertyName)
          when target == child:
        uses.add('${propertyName.name}@value');
      case MethodInvocation(:final target, :final methodName)
          when target == child:
        uses.add('${methodName.name}${_isDiscarded(parent) ? '' : '@result'}');
      case ArgumentList():
        _give(parent.parent, '', prefixes);
      case NamedArgument(:final name):
        _give(parent.parent?.parent, '#${name.lexeme}', prefixes);
      case _ when !_isComparison(parent):
        isDropped = true;
      case _:
    }
  }

  // A callee with no name cannot be judged, so the hold goes with it.
  void _give(AstNode? call, String suffix, Map<String, String> prefixes) {
    if (call is! MethodInvocation) {
      isDropped = true;
      return;
    }
    final callee = calleeOf(call, prefixes);
    final owner = callee['package'] ?? callee['receiver'] ?? callee['via'];
    final name = callee['name'] as String;
    given.add('${owner == null ? name : '$owner.$name'}$suffix');
  }
}

// A RandomAccessFile method often answers with the same handle.
bool _isDiscarded(AstNode call) {
  final parent = call.parent;
  return parent is ExpressionStatement ||
      (parent is AwaitExpression && parent.parent is ExpressionStatement);
}

bool _isComparison(AstNode node) =>
    node is BinaryExpression &&
    (node.operator.type == TokenType.EQ_EQ ||
        node.operator.type == TokenType.BANG_EQ);
