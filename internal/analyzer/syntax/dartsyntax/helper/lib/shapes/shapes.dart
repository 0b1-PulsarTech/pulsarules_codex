import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/shapes/types.dart';

List<Map<String, Object>> typeShapesOf(
  CompilationUnit unit,
  Lines lines,
  TypeFacts facts,
) {
  final builder = _ShapeBuilder(lines, facts);
  return [
    for (final declaration in unit.declarations)
      ?switch (declaration) {
        ClassDeclaration() => builder.classShape(declaration),
        GenericTypeAlias() => builder.recordShape(declaration),
        _ => null,
      },
  ];
}

class _ShapeBuilder {
  _ShapeBuilder(this.lines, this.facts);

  final Lines lines;
  final TypeFacts facts;

  Map<String, Object> _field(
    String name,
    TypeAnnotation type,
    int line,
    Set<String> scope, {
    bool embedded = false,
  }) {
    final text = type.toSource();
    return {
      'name': name,
      'type': text,
      'line': line,
      'bool': !embedded && text == 'bool',
      'embedded': embedded,
      'kind': facts.kindOf(type, scope),
      'refs': facts.refsOf([type], scope),
    };
  }

  Map<String, Object>? classShape(ClassDeclaration node) {
    final name = node.namePart.typeName.lexeme;
    if (facts.resolver.interfaces.contains(name)) return null;
    final scope = typeParameterNames(node.namePart.typeParameters);
    final embedded = [
      if (node.extendsClause case final extended?) extended.superclass,
      if (node.withClause case final mixins?) ...mixins.mixinTypes,
    ].where((type) => !facts.resolver.isSkipped(type.name.lexeme));
    final fields = [
      for (final type in embedded)
        _field(
          type.name.lexeme,
          type,
          lines.of(type.name),
          scope,
          embedded: true,
        ),
      for (final member in node.body.members)
        if (member is FieldDeclaration && !member.isStatic)
          for (final variable in member.fields.variables)
            if (member.fields.type case final type?)
              _field(
                variable.name.lexeme,
                type,
                lines.of(variable.name),
                scope,
              ),
    ];
    return _shape(node, name, 'class', fields);
  }

  Map<String, Object>? recordShape(GenericTypeAlias node) {
    final type = node.type;
    if (type is! RecordTypeAnnotation) return null;
    final scope = typeParameterNames(node.typeParameters);
    final fields = <Map<String, Object>>[];
    for (final (index, field) in type.positionalFields.indexed) {
      final name = field.name?.lexeme ?? '\$${index + 1}';
      fields.add(
        _field(name, field.type, lines.of(field.type.beginToken), scope),
      );
    }
    for (final field in type.namedFields?.fields ?? const []) {
      final name = field.name.lexeme;
      fields.add(
        _field(name, field.type, lines.of(field.type.beginToken), scope),
      );
    }
    return _shape(node, node.name.lexeme, 'record', fields);
  }

  Map<String, Object>? _shape(
    AnnotatedNode node,
    String name,
    String kind,
    List<Map<String, Object>> fields,
  ) {
    if (fields.isEmpty) return null;
    return {
      'name': name,
      'line': lines.of(node.firstTokenAfterCommentAndMetadata),
      'endLine': lines.endOf(node),
      'kind': kind,
      'wire': false,
      'fields': fields,
    };
  }
}
