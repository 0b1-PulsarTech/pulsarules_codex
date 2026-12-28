import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

mixin AliasNames on RecursiveAstVisitor<void> {
  void addAlias(Token? name, [TypeAnnotation? target]);

  @override
  void visitGenericTypeAlias(GenericTypeAlias node) {
    addAlias(node.name, node.type is RecordTypeAnnotation ? null : node.type);
    super.visitGenericTypeAlias(node);
  }

  @override
  void visitFunctionTypeAlias(FunctionTypeAlias node) {
    addAlias(node.name);
    super.visitFunctionTypeAlias(node);
  }

  @override
  void visitClassTypeAlias(ClassTypeAlias node) {
    addAlias(node.name);
    super.visitClassTypeAlias(node);
  }
}
