import 'package:analyzer/dart/ast/ast.dart';

ArgumentList? _durationArgs(Expression expr) {
  if (expr is InstanceCreationExpression &&
      expr.constructorName.type.name.lexeme == 'Duration' &&
      expr.constructorName.name == null) {
    return expr.argumentList;
  }
  if (expr is MethodInvocation &&
      expr.target == null &&
      expr.methodName.name == 'Duration') {
    return expr.argumentList;
  }
  return null;
}

double? _literalValue(Expression expr) {
  if (expr is IntegerLiteral && expr.value != null) {
    return expr.value!.toDouble();
  }
  if (expr is DoubleLiteral) return expr.value;
  return null;
}

Map<String, Object> durationFacts(Expression expr) {
  const unitMillis = <String, double>{
    'microseconds': 0.001,
    'milliseconds': 1,
    'seconds': 1000,
    'minutes': 60000,
    'hours': 3600000,
    'days': 86400000,
  };
  final list = _durationArgs(expr);
  if (list == null || list.arguments.isEmpty) return const {};
  var total = 0.0;
  var literal = true;
  double? unit;
  for (final arg in list.arguments) {
    final factor = arg is NamedArgument ? unitMillis[arg.name.lexeme] : null;
    if (factor == null) return const {};
    unit = factor;
    final value = _literalValue(arg.argumentExpression);
    if (value == null) {
      literal = false;
    } else {
      total += value * factor;
    }
  }
  final facts = <String, Object>{};
  if (list.arguments.length == 1) facts['unit'] = unit!;
  if (literal) {
    facts['millis'] = total;
    facts['hasMillis'] = true;
  }
  return facts;
}
