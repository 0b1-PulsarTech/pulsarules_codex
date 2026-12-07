class Placement {
  const Placement({this.nested = false, this.testContainer = false});

  final bool nested, testContainer;
}

class Frame {
  Frame({
    required this.name,
    required this.kind,
    required this.line,
    required this.start,
    required this.end,
    required this.firstStatement,
    required this.params,
    required this.flags,
    required this.paramDefaults,
    required this.paramTypes,
    required this.nested,
    required this.testContainer,
    this.override = false,
  });

  final String name, kind;
  final int line, start, end, firstStatement, params;
  final List<Map<String, Object>> flags;
  final List<String> paramDefaults;
  final List<Map<String, Object>> paramTypes;
  final bool nested, testContainer, override;
  int complexity = 1;

  bool get feedsParent => nested && !testContainer;

  Map<String, Object> toJson() => {
    'name': name,
    'kind': kind,
    'line': line,
    'bodyStart': start,
    'bodyEnd': end,
    'firstStatement': firstStatement,
    'params': params,
    'flags': flags,
    'paramDefaults': paramDefaults,
    'paramTypes': paramTypes,
    'complexity': complexity,
    'testContainer': testContainer,
    'nested': nested,
    'override': override,
  };
}
