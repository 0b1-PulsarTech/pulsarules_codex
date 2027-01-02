import 'package:analyzer/dart/ast/ast.dart';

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
    this.setter = false,
    this.isAsync = false,
    this.owner = '',
    this.returns = '',
    this.topLevel = false,
  });

  final String name, kind;
  final int line, start, end, firstStatement, params;
  final List<Map<String, Object>> flags;
  final List<String> paramDefaults;
  final List<Map<String, Object>> paramTypes;
  final bool nested, testContainer, override, setter, isAsync, topLevel;
  final String owner, returns;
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
    if (setter) 'setter': true,
    'async': isAsync,
    'class': owner,
    'returns': returns,
    'topLevel': topLevel,
  };
}

bool isAwaitable(Declaration node) {
  final (returned, body) = switch (node) {
    FunctionDeclaration() => (node.returnType, node.functionExpression.body),
    MethodDeclaration() => (node.returnType, node.body),
    _ => (null, null),
  };
  if (body == null || body.isGenerator) return false;
  // A declared void hands the caller nothing to await, async body or not.
  if (returned is NamedType && returned.name.lexeme == 'void') return false;
  return body.isAsynchronous ||
      (returned is NamedType && returned.name.lexeme == 'Future');
}

String returnsOf(Declaration? node) {
  final returned = switch (node) {
    FunctionDeclaration() => node.returnType,
    MethodDeclaration() => node.returnType,
    _ => null,
  };
  return returned?.toSource() ?? '';
}

String ownerOf(Declaration node) {
  if (node is! MethodDeclaration) return '';
  return switch (node.thisOrAncestorOfType<CompilationUnitMember>()) {
    ClassDeclaration(:final namePart) => namePart.typeName.lexeme,
    EnumDeclaration(:final namePart) => namePart.typeName.lexeme,
    ExtensionTypeDeclaration(:final namePart) => namePart.typeName.lexeme,
    MixinDeclaration(:final name) => name.lexeme,
    // An extension member reaches the extended type, which this file does not list.
    _ => '<extension>',
  };
}
