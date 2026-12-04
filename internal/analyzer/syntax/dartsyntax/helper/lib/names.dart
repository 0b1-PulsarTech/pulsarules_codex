import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'lines.dart';

class NameCollector extends RecursiveAstVisitor<void> {
  NameCollector(this.lines);

  final Lines lines;
  final names = <Map<String, Object>>[];
  final _types = <bool>[];
  int _local = 0;

  void _add(Token? token, String kind, {bool member = false}) {
    if (token == null || isBlankName(token.lexeme)) return;
    names.add({
      'name': token.lexeme,
      'kind': kind,
      'line': lines.of(token),
      'exported': member && _atTypeLevel && !isPrivate(token.lexeme),
      'exempt': false,
    });
  }

  bool get _atTypeLevel => _local == 0 && (_types.isEmpty || _types.last);

  void _member(Token? token, String kind) => _add(token, kind, member: true);

  void _type(Token? name, void Function() visitChildren) {
    _member(name, 'type');
    _types.add(name != null && !isPrivate(name.lexeme));
    visitChildren();
    _types.removeLast();
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) =>
      _type(node.namePart.typeName, () => super.visitClassDeclaration(node));

  @override
  void visitMixinDeclaration(MixinDeclaration node) =>
      _type(node.name, () => super.visitMixinDeclaration(node));

  @override
  void visitEnumDeclaration(EnumDeclaration node) =>
      _type(node.namePart.typeName, () => super.visitEnumDeclaration(node));

  @override
  void visitExtensionDeclaration(ExtensionDeclaration node) =>
      _type(node.name, () => super.visitExtensionDeclaration(node));

  @override
  void visitExtensionTypeDeclaration(ExtensionTypeDeclaration node) => _type(
    node.namePart.typeName,
    () => super.visitExtensionTypeDeclaration(node),
  );

  @override
  void visitGenericTypeAlias(GenericTypeAlias node) {
    _member(node.name, 'type');
    super.visitGenericTypeAlias(node);
  }

  @override
  void visitFunctionTypeAlias(FunctionTypeAlias node) {
    _member(node.name, 'type');
    super.visitFunctionTypeAlias(node);
  }

  @override
  void visitClassTypeAlias(ClassTypeAlias node) {
    _member(node.name, 'type');
    super.visitClassTypeAlias(node);
  }

  @override
  void visitEnumConstantDeclaration(EnumConstantDeclaration node) {
    _member(node.name, 'enum value');
    super.visitEnumConstantDeclaration(node);
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    _member(node.name, 'function');
    super.visitFunctionDeclaration(node);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    if (!node.isOperator) _member(node.name, 'method');
    super.visitMethodDeclaration(node);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final list = node.parent as VariableDeclarationList;
    final owner = list.parent;
    final constant = list.isConst ? 'constant' : 'variable';
    if (owner is FieldDeclaration) {
      _member(node.name, list.isConst ? 'constant' : 'field');
    } else if (owner is TopLevelVariableDeclaration) {
      _member(node.name, constant);
    } else if (owner is ForPartsWithDeclarations) {
      _add(node.name, 'loop variable');
    } else {
      _add(node.name, constant);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitDeclaredIdentifier(DeclaredIdentifier node) {
    _add(node.name, 'loop variable');
    super.visitDeclaredIdentifier(node);
  }

  @override
  void visitDeclaredVariablePattern(DeclaredVariablePattern node) {
    _add(node.name, 'variable');
    super.visitDeclaredVariablePattern(node);
  }

  @override
  void visitFormalParameterList(FormalParameterList node) {
    for (final parameter in node.parameters) {
      if (parameter is FieldFormalParameter ||
          parameter is SuperFormalParameter) {
        continue;
      }
      _add(parameter.name, 'parameter');
    }
    super.visitFormalParameterList(node);
  }

  @override
  void visitImportDirective(ImportDirective node) {
    _add(node.prefix?.token, 'import alias');
    super.visitImportDirective(node);
  }

  @override
  void visitLabel(Label node) {
    final owner = node.parent;
    if (owner is LabeledStatement || owner is SwitchMember)
      _add(node.name, 'label');
    super.visitLabel(node);
  }

  @override
  void visitCatchClause(CatchClause node) {
    _add(node.exceptionParameter?.name, 'catch parameter');
    _add(node.stackTraceParameter?.name, 'catch parameter');
    super.visitCatchClause(node);
  }

  @override
  void visitTypeParameter(TypeParameter node) {
    _add(node.name, 'type parameter');
    super.visitTypeParameter(node);
  }

  @override
  void visitBlockFunctionBody(BlockFunctionBody node) {
    _local++;
    super.visitBlockFunctionBody(node);
    _local--;
  }

  @override
  void visitExpressionFunctionBody(ExpressionFunctionBody node) {
    _local++;
    super.visitExpressionFunctionBody(node);
    _local--;
  }
}
