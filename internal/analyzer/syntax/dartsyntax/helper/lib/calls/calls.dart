import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/durations.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> callsOf(CompilationUnit unit, Lines lines) {
  final collector = _CallCollector(lines, importPrefixes(unit));
  unit.accept(collector);
  return collector.calls;
}

Map<String, String> importPrefixes(CompilationUnit unit) => {
  for (final directive in unit.directives.whereType<ImportDirective>())
    if (directive.prefix != null)
      directive.prefix!.name: directive.uri.stringValue ?? '',
};

class _CallCollector extends RecursiveAstVisitor<void> {
  _CallCollector(this.lines, this.prefixes);

  final Lines lines;
  final Map<String, String> prefixes;
  final calls = <Map<String, Object>>[];

  @override
  void visitMethodInvocation(MethodInvocation node) {
    calls.add(_call(node));
    super.visitMethodInvocation(node);
  }

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    final ctor = node.constructorName;
    if (ctor.name != null && ctor.type.typeArguments != null) {
      calls.add({
        'line': lines.at(node.offset),
        'endLine': lines.endOf(node),
        'name': ctor.name!.name,
        'receiver': ctor.type.name.lexeme,
        'args': [
          for (final arg in node.argumentList.arguments) _arg(unnamed(arg)),
        ],
      });
    }
    super.visitInstanceCreationExpression(node);
  }

  Map<String, Object> _call(MethodInvocation node) {
    final target = node.target;
    final call = <String, Object>{
      'line': lines.at(node.offset),
      'endLine': lines.endOf(node),
      'name': node.methodName.name,
    };
    if (target is SimpleIdentifier && prefixes.containsKey(target.name)) {
      call['package'] = prefixes[target.name]!;
      call['local'] = target.name;
    } else if (target != null) {
      call['receiver'] = target.toSource();
    }
    if (node.parent is ReturnStatement) call['isReturned'] = true;
    if (node.parent is ExpressionStatement) call['isStatement'] = true;
    final assign = _assignTarget(node);
    if (assign != null) call['assign'] = assign;
    call['args'] = [
      for (final arg in node.argumentList.arguments) _arg(unnamed(arg)),
    ];
    final keys = [
      for (final arg in node.argumentList.arguments)
        if (arg is NamedArgument) arg.name.lexeme,
    ];
    if (keys.isNotEmpty) call['keys'] = keys;
    final chain = _chainOf(node);
    if (chain.isNotEmpty) call['chain'] = chain;
    return call;
  }

  List<String> _chainOf(MethodInvocation node) {
    final chain = <String>[];
    var current = node;
    while (true) {
      final parent = current.parent;
      if (parent is! MethodInvocation || parent.target != current) break;
      chain.add(parent.methodName.name);
      current = parent;
    }
    return chain;
  }

  Map<String, Object> _arg(Expression expr) {
    final arg = <String, Object>{
      'text': expr.toSource(),
      'idents': _names(expr),
    };
    if (expr is SimpleIdentifier) arg['ident'] = expr.name;
    if (expr is BooleanLiteral) arg['bool'] = true;
    if (expr is SimpleStringLiteral) {
      arg['str'] = expr.value;
      arg['hasStr'] = true;
    }
    if (expr is ListLiteral) {
      arg['strs'] = [
        for (final item in expr.elements)
          if (item is SimpleStringLiteral) item.value,
      ];
    }
    arg.addAll(durationFacts(expr));
    final number = _intValue(expr);
    if (number != null) {
      arg['int'] = number;
      arg['hasInt'] = true;
    }
    if (expr is MethodInvocation && !_isConversion(expr)) {
      arg['inner'] = [_call(expr)];
    }
    return arg;
  }

  List<String> _names(Expression? expr) {
    if (expr == null) return const [];
    if (expr is SimpleIdentifier) {
      return prefixes.containsKey(expr.name) ? const [] : [expr.name];
    }
    if (expr is PrefixedIdentifier) return [expr.identifier.name];
    if (expr is PropertyAccess) return [expr.propertyName.name];
    if (expr is ParenthesizedExpression) return _names(expr.expression);
    if (expr is PrefixExpression) return _names(expr.operand);
    if (expr is IndexExpression) return _names(expr.target);
    if (expr is BinaryExpression) {
      return [..._names(expr.leftOperand), ..._names(expr.rightOperand)];
    }
    if (expr is StringInterpolation) {
      return [
        for (final part in expr.elements.whereType<InterpolationExpression>())
          ..._names(part.expression),
      ];
    }
    if (expr is MethodInvocation && _isConversion(expr)) {
      return _names(expr.target);
    }
    return const [];
  }
}

Expression unnamed(Argument arg) => arg.argumentExpression;

bool _isConversion(MethodInvocation call) =>
    call.methodName.name == 'toString' && call.argumentList.arguments.isEmpty;

String? _assignTarget(MethodInvocation node) {
  final parent = node.parent;
  if (parent is VariableDeclaration && parent.initializer == node) {
    return parent.name.lexeme;
  }
  if (parent is AssignmentExpression && parent.rightHandSide == node) {
    final target = parent.leftHandSide;
    if (target is SimpleIdentifier) return target.name;
  }
  return null;
}

int? _intValue(Expression expr) {
  var sign = 1;
  var inner = expr;
  while (inner is ParenthesizedExpression) {
    inner = inner.expression;
  }
  if (inner is PrefixExpression && inner.operator.lexeme == '-') {
    sign = -1;
    inner = inner.operand;
  }
  while (inner is ParenthesizedExpression) {
    inner = inner.expression;
  }
  if (inner is IntegerLiteral && inner.value != null) {
    return sign * inner.value!;
  }
  return null;
}
