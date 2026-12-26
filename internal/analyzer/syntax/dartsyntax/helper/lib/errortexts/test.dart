part of 'errortexts.dart';

void _checkBinary(_ErrorTextCollector run, BinaryExpression node) {
  final op = node.operator.type;
  if (op != TokenType.EQ_EQ && op != TokenType.BANG_EQ) return;
  _checkPair(run, node.leftOperand, node.rightOperand, node.beginToken);
}

void _checkPair(
  _ErrorTextCollector run,
  Expression left,
  Expression right,
  Token token,
) {
  final leftSource = _textForm(left, run.scopes);
  if (leftSource != null) {
    final text = _knownText(right, run.constants);
    if (text != null) {
      _record(run, token, leftSource, text);
      return;
    }
  }
  final rightSource = _textForm(right, run.scopes);
  if (rightSource != null) {
    final text = _knownText(left, run.constants);
    if (text != null) _record(run, token, rightSource, text);
  }
}

void _checkInvocation(_ErrorTextCollector run, MethodInvocation node) {
  final name = node.methodName.name;
  if (name != 'contains' && name != 'startsWith' && name != 'endsWith') {
    return;
  }
  final target = node.target;
  final args = node.argumentList.arguments;
  if (target == null || args.isEmpty) return;
  final source = _textForm(target, run.scopes);
  if (source == null) return;
  final text = _knownText(args.first.argumentExpression, run.constants);
  if (text != null) _record(run, node.beginToken, source, text);
}

void _checkSwitchStatement(_ErrorTextCollector run, SwitchStatement node) {
  final source = _textForm(node.expression, run.scopes);
  if (source == null) return;
  for (final member in node.members) {
    final String? text;
    if (member is SwitchCase) {
      text = _knownText(member.expression, run.constants);
    } else if (member is SwitchPatternCase) {
      text = _patternText(run, member.guardedPattern.pattern);
    } else {
      text = null;
    }
    if (text != null) {
      _record(run, node.switchKeyword, source, text);
      return;
    }
  }
}

void _checkSwitchExpression(_ErrorTextCollector run, SwitchExpression node) {
  final source = _textForm(node.expression, run.scopes);
  if (source == null) return;
  for (final item in node.cases) {
    final text = _patternText(run, item.guardedPattern.pattern);
    if (text != null) {
      _record(run, node.switchKeyword, source, text);
      return;
    }
  }
}

String? _patternText(_ErrorTextCollector run, DartPattern? pattern) {
  if (pattern is ConstantPattern) {
    return _knownText(pattern.expression, run.constants);
  }
  if (pattern is ParenthesizedPattern) {
    return _patternText(run, pattern.pattern);
  }
  if (pattern is CastPattern) {
    return _patternText(run, pattern.pattern);
  }
  if (pattern is LogicalOrPattern) {
    return _patternText(run, pattern.leftOperand) ??
        _patternText(run, pattern.rightOperand);
  }
  return null;
}

void _record(
  _ErrorTextCollector run,
  Token token,
  String source,
  String text,
) {
  final first = source.split('.').first;
  run.facts.add({
    'line': run.lines.of(token),
    'source': source,
    'caught': run.catches.contains(first),
    'text': text,
  });
}
