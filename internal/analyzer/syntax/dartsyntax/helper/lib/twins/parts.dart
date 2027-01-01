import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';

typedef Part = Map<String, Object>;

List<Part>? statementParts(List<Statement> body) {
  final parts = <Part>[];
  for (final stmt in body) {
    if (stmt is! ExpressionStatement) return null;
    final expression = stmt.expression;
    final call = expression is AwaitExpression
        ? expression.expression
        : expression;
    if (call is! MethodInvocation &&
        call is! FunctionExpressionInvocation &&
        call is! AssignmentExpression &&
        !_isStep(call)) {
      return null;
    }
    parts.add(partOf(expression));
  }
  return parts;
}

String textOf(AstNode node) => node.toSource();

bool _isStep(Expression node) =>
    (node is PostfixExpression &&
        (node.operator.type == TokenType.PLUS_PLUS ||
            node.operator.type == TokenType.MINUS_MINUS)) ||
    (node is PrefixExpression &&
        (node.operator.type == TokenType.PLUS_PLUS ||
            node.operator.type == TokenType.MINUS_MINUS));

Part _part(
  String kind,
  AstNode node, [
  String name = '',
  List<Expression> parts = const [],
]) => {
  'kind': kind,
  'name': name,
  'text': textOf(node),
  if (parts.isNotEmpty) 'parts': [for (final part in parts) partOf(part)],
};

Part partOf(Expression node) {
  final expr = node.unParenthesized;
  return switch (expr) {
    SimpleIdentifier() => _part(_isValue(expr) ? 'name' : 'other', expr),
    ThisExpression() => _part('name', expr),
    // A record is a literal to the analyzer, and it runs what is written in it.
    Literal()
        when expr is! TypedLiteral &&
            expr is! RecordLiteral &&
            !_isInterpolated(expr) =>
      _part('literal', expr),
    PrefixedIdentifier() ||
    PropertyAccess() ||
    IndexExpression() => _access(expr),
    MethodInvocation() => _call(expr),
    FunctionExpression() || CascadeExpression() => _part('fixed', expr),
    ConditionalExpression() => _part('choice', expr),
    _ => _operation(expr),
  };
}

bool _isInterpolated(Expression node) =>
    node is StringInterpolation ||
    node is AdjacentStrings && node.strings.any(_isInterpolated);

// A class and an import prefix cannot be stored in a variable and then called.
bool _isValue(SimpleIdentifier node) {
  final unit = node.root;
  return !RegExp('^_*[A-Z]').hasMatch(node.name) &&
      (unit is! CompilationUnit ||
          !unit.directives.whereType<ImportDirective>().any(
            (directive) => directive.prefix?.name == node.name,
          ));
}

Part _access(Expression expr) => switch (expr) {
  PrefixedIdentifier(:final prefix, :final identifier) => _part(
    'member',
    expr,
    identifier.name,
    [prefix],
  ),
  PropertyAccess(:final target?, :final operator, :final propertyName) => _part(
    'member',
    expr,
    '${operator.lexeme}${propertyName.name}',
    [target],
  ),
  IndexExpression(:final target?, :final index) => _part('index', expr, '', [
    target,
    index,
  ]),
  _ => _part('other', expr),
};

Part _operation(Expression expr) => switch (expr) {
  AssignmentExpression(:final leftHandSide, :final rightHandSide) => _part(
    'assign',
    expr,
    expr.operator.lexeme,
    [leftHandSide, rightHandSide],
  ),
  BinaryExpression(:final leftOperand, :final rightOperand) => _part(
    'wrap',
    expr,
    expr.operator.lexeme,
    [leftOperand, rightOperand],
  ),
  PostfixExpression(:final operand) => _part(
    _isStep(expr) ? 'step' : 'wrap',
    expr,
    expr.operator.lexeme,
    [operand],
  ),
  PrefixExpression(:final operand) => _part(
    _isStep(expr) ? 'step' : 'wrap',
    expr,
    expr.operator.lexeme,
    [operand],
  ),
  IsExpression(:final expression) => _part('wrap', expr, 'is', [expression]),
  AwaitExpression(:final expression) => _part('wrap', expr, 'await', [
    expression,
  ]),
  _ => _part('other', expr),
};

Part _call(MethodInvocation node) {
  final target = node.realTarget;
  final name = node.methodName;
  final callee = target == null || node.isCascaded
      ? _part('name', name)
      : <String, Object>{
          'kind': 'member',
          'name': '${node.operator?.lexeme ?? '.'}${name.name}',
          'text':
              '${textOf(target)}${node.operator?.lexeme ?? '.'}${name.name}',
          'parts': [partOf(target)],
        };
  return {
    'kind': 'call',
    'name': node.typeArguments?.toSource() ?? '',
    'text': textOf(node),
    'parts': [
      callee,
      for (final argument in node.argumentList.arguments) _argument(argument),
    ],
  };
}

Part _argument(Argument node) {
  if (node is! NamedArgument) return partOf(node.argumentExpression);
  return {
    'kind': 'wrap',
    'name': '${node.name.lexeme}:',
    'text': textOf(node),
    'parts': [partOf(node.argumentExpression)],
  };
}
