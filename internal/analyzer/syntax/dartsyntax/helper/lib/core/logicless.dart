import 'package:analyzer/dart/ast/ast.dart';

bool withoutLogic(CompilationUnit unit) => unit.declarations.every(
  (declaration) =>
      declaration is GenericTypeAlias ||
      declaration is FunctionTypeAlias ||
      (declaration is ClassDeclaration && _isPort(declaration)),
);

bool _isPort(ClassDeclaration node) {
  if (node.abstractKeyword == null || node.mixinKeyword != null) return false;
  final body = node.body;
  return body is BlockClassBody && body.members.every(_isSignature);
}

bool _isSignature(ClassMember member) => switch (member) {
  MethodDeclaration() => !member.isStatic && member.body is EmptyFunctionBody,
  FieldDeclaration() =>
    !member.isStatic &&
        member.fields.variables.every(
          (variable) => variable.initializer == null,
        ),
  ConstructorDeclaration() =>
    member.factoryKeyword == null &&
        member.body is EmptyFunctionBody &&
        member.initializers.isEmpty,
  _ => false,
};
