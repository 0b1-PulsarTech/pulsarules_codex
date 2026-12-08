import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/names/alias_names.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/names/name_roles.dart';

class NameCollector extends RecursiveAstVisitor<void>
    with LocalDepth, AliasNames {
  NameCollector(this.lines);

  final Lines lines;
  final names = <Map<String, Object>>[];
  final _types = <bool>[];

  void _add(
    Token? token,
    String kind, {
    bool member = false,
    bool owned = true,
    bool interface = false,
    List<String?> derived = const [],
  }) {
    if (token == null || isBlankName(token.lexeme)) return;
    names.add({
      'name': token.lexeme,
      'kind': kind,
      'line': lines.of(token),
      'exported': member && _atTypeLevel && !isPrivate(token.lexeme),
      'exempt': false,
      if (interface) 'interface': true,
      ...roleFacts(kind, token.lexeme, derived, owned: owned),
    });
  }

  bool get _atTypeLevel => local == 0 && (_types.isEmpty || _types.last);

  void _member(Token? token, String kind, [List<String?> derived = const []]) =>
      _add(token, kind, member: true, derived: derived);

  void _type(
    Token? name,
    void Function() visitChildren, {
    bool interface = false,
  }) {
    _add(name, 'type', member: true, interface: interface);
    _types.add(name != null && !isPrivate(name.lexeme));
    visitChildren();
    _types.removeLast();
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) => _type(
    node.namePart.typeName,
    () => super.visitClassDeclaration(node),
    interface: node.abstractKeyword != null && node.interfaceKeyword != null,
  );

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
  void addAlias(Token? name) => _member(name, 'type');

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
    final list = node.parent;
    if (list is! VariableDeclarationList) {
      super.visitVariableDeclaration(node);
      return;
    }
    final owner = list.parent;
    final constant = list.isConst ? 'constant' : 'variable';
    final derived = declaredTypes(node, list);
    if (owner is FieldDeclaration) {
      _member(node.name, list.isConst ? 'constant' : 'field', derived);
    } else if (owner is TopLevelVariableDeclaration) {
      _member(node.name, constant, derived);
    } else if (owner is ForPartsWithDeclarations) {
      _add(node.name, 'loop variable', derived: derived);
    } else {
      _add(node.name, constant, derived: derived);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitDeclaredIdentifier(DeclaredIdentifier node) {
    _add(node.name, 'loop variable', derived: [typeNameOf(node.type)]);
    super.visitDeclaredIdentifier(node);
  }

  @override
  void visitDeclaredVariablePattern(DeclaredVariablePattern node) {
    _add(node.name, 'variable');
    super.visitDeclaredVariablePattern(node);
  }

  @override
  void visitFormalParameterList(FormalParameterList node) {
    final owned = ownsParameters(node.parent);
    for (final parameter in node.parameters) {
      if (parameter is FieldFormalParameter ||
          parameter is SuperFormalParameter) {
        continue;
      }
      _add(
        parameter.name,
        'parameter',
        owned: owned,
        derived: parameterTypes(parameter),
      );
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
}
