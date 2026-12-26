part of 'errortexts.dart';

List<Map<String, Object>> errorTextsOf(CompilationUnit unit, Lines lines) {
  final collector = _ErrorTextCollector(lines, _knownTexts(unit));
  unit.accept(collector);
  return collector.facts;
}

void _hideParameters(_ErrorTextCollector run, FormalParameterList? parameters) {
  final scope = run._top;
  if (parameters == null) return;
  for (final parameter in parameters.parameters) {
    final name = parameter.name;
    if (name == null || isBlankName(name.lexeme)) continue;
    scope.bind(name.lexeme, null, 0);
  }
}

void _within(_ErrorTextCollector run, void Function() visit) {
  run._push();
  visit();
  run._pop();
}

void _visitBranch(_ErrorTextCollector run, Statement? statement) {
  if (statement == null) return;
  run._push();
  statement.accept(run);
  run._pop();
}

void _hideLoopVariables(_AliasScope scope, ForLoopParts parts) {
  if (parts is ForPartsWithDeclarations) {
    for (final variable in parts.variables.variables) {
      scope.bind(variable.name.lexeme, null, 0);
    }
    return;
  }
  if (parts is ForEachPartsWithDeclaration) {
    scope.bind(parts.loopVariable.name.lexeme, null, 0);
    return;
  }
  if (parts is ForEachPartsWithIdentifier) {
    scope.bind(parts.identifier.name, null, 0);
    return;
  }
  if (parts is ForEachPartsWithPattern) {
    _hidePattern(scope, parts.pattern);
  }
}

void _hidePattern(_AliasScope scope, DartPattern? pattern) {
  if (pattern is VariablePattern) {
    if (!isBlankName(pattern.name.lexeme)) {
      scope.bind(pattern.name.lexeme, null, pattern.end);
    }
    return;
  }
  if (pattern is RecordPattern) {
    _hideFields(scope, pattern.fields);
    return;
  }
  if (pattern is ObjectPattern) {
    _hideFields(scope, pattern.fields);
    return;
  }
  if (pattern is ParenthesizedPattern) {
    _hidePattern(scope, pattern.pattern);
    return;
  }
  if (pattern is CastPattern) {
    _hidePattern(scope, pattern.pattern);
  }
}

void _hideFields(_AliasScope scope, Iterable<PatternField> fields) {
  for (final field in fields) {
    _hidePattern(scope, field.pattern);
  }
}
