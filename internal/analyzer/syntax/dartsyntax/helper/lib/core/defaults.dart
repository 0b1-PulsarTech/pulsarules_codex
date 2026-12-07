import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

List<String> paramDefaults(Iterable<FormalParameter> params) {
  final collector = _IdentifierCollector();
  for (final param in params) {
    if (param is! RegularFormalParameter) continue;
    param.defaultClause?.value.accept(collector);
  }
  return collector.names;
}

List<Map<String, Object>> paramTypes(Iterable<FormalParameter> params) {
  final types = <Map<String, Object>>[];
  for (final param in params) {
    final regular = param is RegularFormalParameter ? param : null;
    types.add({
      'name': param.name?.lexeme ?? '',
      'type': regular?.type?.toSource() ?? '',
      'optional': param.isOptional,
    });
  }
  return types;
}

class _IdentifierCollector extends RecursiveAstVisitor<void> {
  final names = <String>[];

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    names.add(node.name);
  }
}
