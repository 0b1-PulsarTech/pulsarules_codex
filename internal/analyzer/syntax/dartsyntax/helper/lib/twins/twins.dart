import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/twins/parts.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> twinsOf(CompilationUnit unit, Lines lines) {
  final collector = _TwinCollector(lines);
  unit.accept(collector);
  return collector.twins;
}

class _TwinCollector extends RecursiveAstVisitor<void> {
  _TwinCollector(this.lines);

  final Lines lines;
  final twins = <Map<String, Object>>[];

  @override
  void visitIfStatement(IfStatement node) {
    final twin = _isElseIf(node) ? null : _twin(node);
    if (twin != null) twins.add(twin);
    super.visitIfStatement(node);
  }

  Map<String, Object>? _twin(IfStatement node) {
    final keyword = node.elseKeyword;
    final other = node.elseStatement;
    if (keyword == null || other == null || node.caseClause != null) {
      return null;
    }
    const maxStatements = 3;
    final thenBody = _bodyOf(node.thenStatement);
    final elseBody = _bodyOf(other);
    if (thenBody.length != elseBody.length ||
        thenBody.isEmpty ||
        thenBody.length > maxStatements) {
      return null;
    }
    final thenParts = statementParts(thenBody);
    final elseParts = statementParts(elseBody);
    if (thenParts == null || elseParts == null) return null;
    return {
      'line': lines.of(node.ifKeyword),
      'elseLine': lines.of(keyword),
      'condition': partOf(node.expression),
      'then': thenParts,
      'else': elseParts,
    };
  }
}

bool _isElseIf(IfStatement node) {
  final parent = node.parent;
  return parent is IfStatement && identical(parent.elseStatement, node);
}

List<Statement> _bodyOf(Statement node) =>
    node is Block ? node.statements : [node];
