import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

mixin LocalDepth on RecursiveAstVisitor<void> {
  int local = 0;

  @override
  void visitBlockFunctionBody(BlockFunctionBody node) {
    local++;
    super.visitBlockFunctionBody(node);
    local--;
  }

  @override
  void visitExpressionFunctionBody(ExpressionFunctionBody node) {
    local++;
    super.visitExpressionFunctionBody(node);
    local--;
  }
}

mixin TypeNames on RecursiveAstVisitor<void> {
  final types = <bool>[];

  void addName(
    Token? token,
    String kind, {
    bool member = false,
    bool owned = true,
    bool interface = false,
    bool implicit = false,
    List<String?> derived = const [],
  });

  void addType(
    Token? name,
    void Function() visitChildren, {
    bool interface = false,
    bool implicit = false,
  }) {
    addName(
      name,
      'type',
      member: true,
      interface: interface,
      implicit: implicit,
    );
    types.add(name != null && !isPrivate(name.lexeme));
    visitChildren();
    types.removeLast();
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) => addType(
    node.namePart.typeName,
    () => super.visitClassDeclaration(node),
    interface: node.abstractKeyword != null && node.interfaceKeyword != null,
    implicit: isEntryPoint(node.metadata),
  );

  @override
  void visitMixinDeclaration(MixinDeclaration node) => addType(
    node.name,
    () => super.visitMixinDeclaration(node),
    implicit: isEntryPoint(node.metadata),
  );

  @override
  void visitEnumDeclaration(EnumDeclaration node) => addType(
    node.namePart.typeName,
    () => super.visitEnumDeclaration(node),
    implicit: isEntryPoint(node.metadata),
  );

  @override
  void visitExtensionDeclaration(ExtensionDeclaration node) => addType(
    node.name,
    () => super.visitExtensionDeclaration(node),
    implicit: node.name != null || isEntryPoint(node.metadata),
  );

  @override
  void visitExtensionTypeDeclaration(ExtensionTypeDeclaration node) => addType(
    node.namePart.typeName,
    () => super.visitExtensionTypeDeclaration(node),
    implicit: isEntryPoint(node.metadata),
  );
}

bool isEntryPoint(List<Annotation> metadata) {
  bool marksEntry(Annotation annotation) {
    final arguments = annotation.arguments?.arguments;
    if (annotation.name.name != 'pragma' || arguments?.length != 1) {
      return false;
    }
    final value = arguments!.first;
    return value is SimpleStringLiteral && value.value == 'vm:entry-point';
  }

  return metadata.any(marksEntry);
}

Map<String, Object> roleFacts(
  String kind,
  String name,
  List<String?> derived, {
  bool owned = true,
}) {
  const unjudged = {'import alias', 'type parameter', 'label', 'field'};
  final lower = name.toLowerCase();
  return {
    'sibling': true,
    'judged': owned && !unjudged.contains(kind),
    'typeDerived': derived.any((from) => from?.toLowerCase() == lower),
  };
}

bool ownsParameters(AstNode? owner) {
  if (owner is FunctionExpression) {
    return owner.parent is FunctionDeclaration &&
        owner.parent!.parent is CompilationUnit;
  }
  return owner is MethodDeclaration || owner is ConstructorDeclaration;
}

String? typeNameOf(TypeAnnotation? type) =>
    type is NamedType ? type.name.lexeme : null;

List<String?> declaredTypes(
  VariableDeclaration node,
  VariableDeclarationList list,
) {
  final init = node.initializer;
  String? built;
  if (init is InstanceCreationExpression) {
    built = init.constructorName.type.name.lexeme;
  } else if (init is MethodInvocation && init.target == null) {
    final name = init.methodName.name;
    built = name.isNotEmpty && name[0].toUpperCase() == name[0] ? name : null;
  }
  return [typeNameOf(list.type), built];
}

List<String?> parameterTypes(FormalParameter parameter) => [
  typeNameOf(parameter.type),
];
