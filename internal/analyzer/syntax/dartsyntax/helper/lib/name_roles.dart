import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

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

const _unjudged = {
  'import alias',
  'type parameter',
  'label',
  'field',
};

Map<String, Object> roleFacts(
  String kind,
  String name,
  List<String?> derived, {
  bool owned = true,
}) {
  final lower = name.toLowerCase();
  return {
    'sibling': true,
    'judged': owned && !_unjudged.contains(kind),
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

List<String?> declaredTypes(VariableDeclaration node) {
  final list = node.parent as VariableDeclarationList;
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
