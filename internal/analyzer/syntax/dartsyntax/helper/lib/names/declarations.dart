import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> declarationsOf(CompilationUnit unit, Lines lines) {
  final declared = <(String, Map<String, Object>)>[];
  for (final member in unit.declarations) {
    if (member is! TopLevelVariableDeclaration) continue;
    final list = member.variables;
    for (final variable in list.variables) {
      final name = variable.name.lexeme;
      declared.add((
        name,
        {
          'name': name,
          'kind': list.isConst ? 'const' : (list.isFinal ? 'final' : 'var'),
          'type': list.type?.toSource() ?? '',
          'init': _initKind(variable.initializer),
          'ctor': _ctorOf(variable.initializer),
          'line': lines.of(variable.name),
          'private': isPrivate(name),
        },
      ));
    }
  }
  final owners = <String, List<String>>{};
  final names = {
    for (final (name, fact) in declared)
      if (fact['private'] == true) name,
  };
  if (names.isNotEmpty) unit.accept(_UseCollector(names, owners));
  return [
    for (final (name, fact) in declared)
      {...fact, if (owners.containsKey(name)) 'owners': owners[name]!},
  ];
}

String _ctorOf(Expression? init) => switch (init) {
  MethodInvocation() => init.methodName.name,
  InstanceCreationExpression() => init.constructorName.type.name.lexeme,
  _ => '',
};

String _initKind(Expression? init) {
  if (init == null) return '';
  if (init is MethodInvocation || init is InstanceCreationExpression) {
    return 'call';
  }
  if (init is ListLiteral || init is SetOrMapLiteral) return 'composite';
  return 'literal';
}

class _UseCollector extends RecursiveAstVisitor<void> {
  _UseCollector(this.names, this.owners);

  final Set<String> names;
  final Map<String, List<String>> owners;
  String _owner = '';

  void _within(String owner, void Function() visit) {
    final saved = _owner;
    _owner = owner;
    visit();
    _owner = saved;
  }

  @override
  void visitTopLevelVariableDeclaration(TopLevelVariableDeclaration node) {
    _within('', () => super.visitTopLevelVariableDeclaration(node));
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    _within(node.name.lexeme, () => super.visitFunctionDeclaration(node));
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _within(node.name.lexeme, () => super.visitMethodDeclaration(node));
  }

  @override
  void visitConstructorDeclaration(ConstructorDeclaration node) {
    _within(
      node.typeName?.name ?? '',
      () => super.visitConstructorDeclaration(node),
    );
  }

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (names.contains(node.name) && !_isMember(node)) {
      final seen = owners.putIfAbsent(node.name, () => []);
      if (!seen.contains(_owner)) seen.add(_owner);
    }
    super.visitSimpleIdentifier(node);
  }
}

bool _isMember(SimpleIdentifier node) {
  final parent = node.parent;
  return (parent is PrefixedIdentifier && parent.identifier == node) ||
      (parent is PropertyAccess && parent.propertyName == node) ||
      (parent is MethodInvocation &&
          parent.methodName == node &&
          parent.target != null);
}
