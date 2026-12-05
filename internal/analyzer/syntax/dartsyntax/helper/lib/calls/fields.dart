import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> fieldsOf(CompilationUnit unit, Lines lines) {
  final collector = _FieldCollector(lines);
  unit.accept(collector);
  return collector.fields;
}

class _FieldCollector extends RecursiveAstVisitor<void> {
  _FieldCollector(this.lines);

  final Lines lines;
  final fields = <Map<String, Object>>[];

  @override
  void visitFieldDeclaration(FieldDeclaration node) {
    final type = node.fields.type;
    if (type != null) {
      for (final variable in node.fields.variables) {
        fields.add({
          'name': variable.name.lexeme,
          'line': lines.of(variable.name),
          'type': type.toSource(),
        });
      }
    }
    super.visitFieldDeclaration(node);
  }
}
