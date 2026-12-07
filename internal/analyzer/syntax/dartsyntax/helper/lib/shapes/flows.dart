import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/shapes/builds.dart';
import 'package:pulsarules_dart_summary/shapes/types.dart';

typedef _Ref = Map<String, String>;
typedef _Owner = ({
  String name,
  Set<String> scope,
  _Ref self,
  bool abstractive,
});

List<Map<String, Object>> flowsOf(
  CompilationUnit unit,
  Lines lines,
  TypeFacts facts,
) {
  final builder = _FlowBuilder(lines, facts);
  for (final declaration in unit.declarations) {
    switch (declaration) {
      case FunctionDeclaration(isGetter: false, isSetter: false):
        builder.function(declaration);
      case ClassDeclaration():
        builder.members(declaration);
      default:
    }
  }
  return builder.flows;
}

class _FlowBuilder {
  _FlowBuilder(this.lines, this.facts);

  final Lines lines;
  final TypeFacts facts;
  final flows = <Map<String, Object>>[];

  void function(FunctionDeclaration node) {
    final expression = node.functionExpression;
    final scope = typeParameterNames(expression.typeParameters);
    _add(
      node.name.lexeme,
      node.firstTokenAfterCommentAndMetadata.offset,
      inputs: _types(expression.parameters, scope),
      outputs: facts.refsOf([node.returnType], scope),
      builds: _builds([expression.body], scope),
    );
  }

  void members(ClassDeclaration node) {
    final owner = (
      name: node.namePart.typeName.lexeme,
      scope: typeParameterNames(node.namePart.typeParameters),
      self: {
        'package': facts.resolver.packagePath,
        'name': node.namePart.typeName.lexeme,
      },
      abstractive:
          node.abstractKeyword != null || node.interfaceKeyword != null,
    );
    for (final member in node.body.members) {
      switch (member) {
        case MethodDeclaration(isGetter: false, isSetter: false):
          _method(owner, member);
        case ConstructorDeclaration():
          _constructor(owner, member);
        default:
      }
    }
  }

  void _method(_Owner owner, MethodDeclaration node) {
    final scope = {...owner.scope, ...typeParameterNames(node.typeParameters)};
    final isPort =
        owner.abstractive &&
        node.body is EmptyFunctionBody &&
        node.externalKeyword == null;
    final self = owner.self;
    _add(
      '${owner.name}.${node.name.lexeme}',
      node.firstTokenAfterCommentAndMetadata.offset,
      port: isPort,
      inputs: [
        if (!node.isStatic && !isPort) self,
        ..._types(node.parameters, scope),
      ],
      outputs: facts.refsOf([node.returnType], scope),
      builds: isPort ? const [] : _builds([node.body], scope),
    );
  }

  void _constructor(_Owner owner, ConstructorDeclaration node) {
    final name = node.name?.lexeme;
    if (name == null && node.factoryKeyword == null) return;
    final target = node.factoryRedirectionTarget?.typeReference;
    final redirect = target == null
        ? null
        : facts.refOf(
            target.importPrefix?.name.lexeme,
            target.name.lexeme,
            owner.scope,
          );
    _add(
      name == null ? owner.name : '${owner.name}.$name',
      node.firstTokenAfterCommentAndMetadata.offset,
      inputs: _types(node.parameters, owner.scope),
      outputs: [owner.self],
      builds: _unique([
        ..._builds([node.body, ...node.initializers], owner.scope),
        ?redirect,
      ]),
    );
  }

  List<_Ref> _types(FormalParameterList? parameters, Set<String> scope) =>
      facts.refsOf([
        for (final item in parameters?.parameters ?? const []) item.type,
      ], scope);

  List<_Ref> _builds(List<AstNode> nodes, Set<String> scope) {
    final collector = BuildCollector(facts, scope);
    for (final node in nodes) {
      node.accept(collector);
    }
    return collector.refs.values.toList();
  }

  void _add(
    String name,
    int offset, {
    bool port = false,
    required List<_Ref> inputs,
    required List<_Ref> outputs,
    required List<_Ref> builds,
  }) {
    if (!port && inputs.isEmpty && outputs.isEmpty && builds.isEmpty) return;
    flows.add({
      'func': name,
      'line': lines.at(offset),
      'port': port,
      'inputs': _unique(inputs),
      'outputs': outputs,
      'builds': builds,
    });
  }
}

List<_Ref> _unique(List<_Ref> refs) =>
    {for (final ref in refs) '${ref['package']}#${ref['name']}': ref}.values
        .toList();
