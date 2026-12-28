import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/defaults.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> contractsOf(CompilationUnit unit, Lines lines) => [
  for (final (owner, members) in _abstractOwners(unit))
    for (final member in members)
      if (member is MethodDeclaration && _isContract(member))
        {
          'name': member.name.lexeme,
          'owner': owner,
          'line': lines.of(member.firstTokenAfterCommentAndMetadata),
          'endLine': lines.of(member.endToken),
          'paramTypes': paramTypes(member.parameters?.parameters ?? const []),
          'returns': member.returnType?.toSource() ?? '',
        },
];

Iterable<(String, List<ClassMember>)> _abstractOwners(
  CompilationUnit unit,
) sync* {
  for (final declaration in unit.declarations) {
    if (declaration is ClassDeclaration) {
      yield (declaration.namePart.typeName.lexeme, declaration.body.members);
    } else if (declaration is MixinDeclaration) {
      yield (declaration.name.lexeme, declaration.body.members);
    }
  }
}

bool _isContract(MethodDeclaration method) =>
    method.isAbstract &&
    !method.metadata.any((item) => item.name.name == 'override');
