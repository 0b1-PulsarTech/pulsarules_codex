part of 'errortexts.dart';

void _checkBinary(_ErrorTextCollector run, BinaryExpression node) {
  final op = node.operator.type;
  if (op != TokenType.EQ_EQ && op != TokenType.BANG_EQ) return;
  _checkPair(run, node.leftOperand, node.rightOperand, node);
}

void _checkPair(
  _ErrorTextCollector run,
  Expression left,
  Expression right,
  AstNode site,
) {
  final at = site.offset;
  final leftMatch = _textForm(left, run.scopes);
  if (leftMatch != null) {
    final text = _knownText(right, run.constants, run.scopes, at);
    if (text != null) {
      _record(run, site, at, leftMatch, text);
      return;
    }
  }
  final rightMatch = _textForm(right, run.scopes);
  if (rightMatch != null) {
    final text = _knownText(left, run.constants, run.scopes, at);
    if (text != null) _record(run, site, at, rightMatch, text);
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
  final match = _textForm(target, run.scopes);
  if (match == null) return;
  final text = _knownText(
    args.first.argumentExpression,
    run.constants,
    run.scopes,
    node.offset,
  );
  if (text != null) _record(run, node, node.offset, match, text);
}

void _checkSwitchStatement(_ErrorTextCollector run, SwitchStatement node) {
  final match = _textForm(node.expression, run.scopes);
  if (match == null) return;
  final at = node.offset;
  for (final member in node.members) {
    final String? text;
    if (member is SwitchCase) {
      text = _knownText(member.expression, run.constants, run.scopes, at);
    } else if (member is SwitchPatternCase) {
      text = _patternText(run, member.guardedPattern.pattern, at);
    } else {
      text = null;
    }
    if (text != null) {
      _record(run, node, at, match, text);
      return;
    }
  }
}

void _checkSwitchExpression(_ErrorTextCollector run, SwitchExpression node) {
  final match = _textForm(node.expression, run.scopes);
  if (match == null) return;
  final at = node.offset;
  for (final item in node.cases) {
    final text = _patternText(run, item.guardedPattern.pattern, at);
    if (text != null) {
      _record(run, node, at, match, text);
      return;
    }
  }
}

String? _patternText(
  _ErrorTextCollector run,
  DartPattern? pattern,
  int at,
) {
  if (pattern is ConstantPattern) {
    return _knownText(pattern.expression, run.constants, run.scopes, at);
  }
  if (pattern is ParenthesizedPattern) {
    return _patternText(run, pattern.pattern, at);
  }
  if (pattern is CastPattern) {
    return _patternText(run, pattern.pattern, at);
  }
  if (pattern is LogicalOrPattern) {
    return _patternText(run, pattern.leftOperand, at) ??
        _patternText(run, pattern.rightOperand, at);
  }
  return null;
}

void _record(
  _ErrorTextCollector run,
  AstNode site,
  int at,
  _TextForm match,
  String text,
) {
  final first = match.source.split('.').first;
  var caught = false;
  if (!(match.conversion && match.source.contains('.'))) {
    for (final binding in run.catches) {
      if (binding.name != first) continue;
      if (_lastBinding(first, at, run.scopes.sublist(binding.depth + 1)) == null) {
        caught = true;
        break;
      }
    }
  }
  run.facts.add({
    'line': run.lines.at(site.offset),
    'source': match.source,
    'caught': caught,
    'text': text,
  });
}
