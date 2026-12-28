import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/names/alias_names.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/names/name_roles.dart';

class NameCollector extends RecursiveAstVisitor<void>
    with LocalDepth, TypeNames, AliasNames {
  NameCollector(this.lines);

  final Lines lines;
  final names = <Map<String, Object>>[];

  @override
  void addName(
    Token? token,
    String kind, {
    bool member = false,
    bool owned = true,
    bool interface = false,
    bool implicit = false,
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
      if (implicit) 'implicit': true,
      ...roleFacts(kind, token.lexeme, derived, owned: owned),
    });
  }

  bool get _atTypeLevel => local == 0 && (types.isEmpty || types.last);

  void _member(Token? token, String kind, [List<String?> derived = const []]) =>
      addName(token, kind, member: true, derived: derived);

  @override
  void addAlias(Token? name, [TypeAnnotation? target]) {
    final before = names.length;
    _member(name, 'type');
    if (target != null && names.length > before) {
      names.last['target'] = target.toSource();
    }
  }

  @override
  void visitEnumConstantDeclaration(EnumConstantDeclaration node) {
    _member(node.name, 'enum value');
    super.visitEnumConstantDeclaration(node);
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    addName(
      node.name,
      'function',
      member: true,
      implicit: isEntryPoint(node.metadata),
    );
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
      addName(node.name, 'loop variable', derived: derived);
    } else {
      addName(node.name, constant, derived: derived);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitDeclaredIdentifier(DeclaredIdentifier node) {
    addName(node.name, 'loop variable', derived: [typeNameOf(node.type)]);
    super.visitDeclaredIdentifier(node);
  }

  @override
  void visitDeclaredVariablePattern(DeclaredVariablePattern node) {
    addName(node.name, 'variable');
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
      addName(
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
    addName(node.prefix?.token, 'import alias');
    super.visitImportDirective(node);
  }

  @override
  void visitLabel(Label node) {
    final owner = node.parent;
    if (owner is LabeledStatement || owner is SwitchMember)
      addName(node.name, 'label');
    super.visitLabel(node);
  }

  @override
  void visitCatchClause(CatchClause node) {
    addName(node.exceptionParameter?.name, 'catch parameter');
    addName(node.stackTraceParameter?.name, 'catch parameter');
    super.visitCatchClause(node);
  }

  @override
  void visitTypeParameter(TypeParameter node) {
    addName(node.name, 'type parameter');
    super.visitTypeParameter(node);
  }
}
