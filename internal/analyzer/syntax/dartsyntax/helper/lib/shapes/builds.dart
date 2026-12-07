import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/shapes/types.dart';

class BuildCollector extends RecursiveAstVisitor<void> {
  BuildCollector(this.facts, this.scope);

  final TypeFacts facts;
  final Set<String> scope;
  final refs = <String, Map<String, String>>{};

  void _add(String? prefix, String name) {
    if (name.isEmpty || name[0] != name[0].toUpperCase() || name[0] == '_') {
      return;
    }
    final ref = facts.refOf(prefix, name, scope);
    if (ref != null) refs.putIfAbsent('${ref['package']}#$name', () => ref);
  }

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    final type = node.constructorName.type;
    _add(type.importPrefix?.name.lexeme, type.name.lexeme);
    super.visitInstanceCreationExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    final name = node.methodName.name;
    switch (node.target) {
      case null:
        _add(null, name);
      case SimpleIdentifier(name: final target)
          when target[0] != target[0].toLowerCase():
        _add(null, target);
      case SimpleIdentifier(name: final prefix):
        _add(prefix, name);
      case PrefixedIdentifier(:final prefix, :final identifier):
        _add(prefix.name, identifier.name);
      default:
    }
    super.visitMethodInvocation(node);
  }
}
