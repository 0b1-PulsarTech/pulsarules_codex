import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

const _rethrowKind = 'rethrow';

class ErrorCollector extends RecursiveAstVisitor<void> {
  ErrorCollector(this.lines);

  static final _matcher = RegExp(r'^throws[A-Z]\w*$');

  final Lines lines;
  final throws = <Map<String, Object>>[];
  final catches = <Map<String, Object>>[];
  final matchers = <Map<String, Object>>[];
  final nullResults = <Map<String, Object>>[];
  final classes = <Map<String, Object>>[];

  @override
  void visitThrowExpression(ThrowExpression node) {
    final type = _thrownType(node.expression);
    final grade = _gradeOf(type);
    throws.add({
      'line': lines.of(node.throwKeyword),
      'kind': 'throw',
      'type': type,
      if (grade.isNotEmpty) 'grade': grade,
    });
    super.visitThrowExpression(node);
  }

  @override
  void visitRethrowExpression(RethrowExpression node) {
    throws.add({
      'line': lines.of(node.rethrowKeyword),
      'kind': _rethrowKind,
      'type': _rethrowKind,
    });
    super.visitRethrowExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    const throwWithTrace = 'throwWithStackTrace';
    final name = node.methodName;
    if (name.name == throwWithTrace && node.target == null) {
      throws.add({
        'line': lines.of(name.token),
        'kind': _rethrowKind,
        'type': throwWithTrace,
      });
    }
    if (name.name == 'catchError') {
      catches.add({'line': lines.of(name.token), 'type': ''});
    }
    super.visitMethodInvocation(node);
  }

  @override
  void visitCatchClause(CatchClause node) {
    catches.add({
      'line': lines.of(node.beginToken),
      'type': _caughtType(node.exceptionType),
    });
    super.visitCatchClause(node);
  }

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (_matcher.hasMatch(node.name)) {
      matchers.add({'line': lines.of(node.token), 'name': node.name});
    }
    super.visitSimpleIdentifier(node);
  }

  @override
  void visitRecordLiteral(RecordLiteral node) {
    final nulls = {
      for (final field in node.fields2)
        if (field is RecordLiteralNamedField &&
            field.fieldExpression2 is NullLiteral)
          field.name.lexeme,
    };
    if (nulls.containsAll(const ['value', 'error'])) {
      nullResults.add({'line': lines.of(node.leftParenthesis)});
    }
    super.visitRecordLiteral(node);
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) {
    classes.add({
      'name': node.namePart.typeName.lexeme,
      if (node.extendsClause != null || node.withClause != null)
        'inherits': true,
      'supers': [
        if (node.extendsClause case final extended?)
          extended.superclass.name.lexeme,
        if (node.implementsClause case final implemented?)
          for (final type in implemented.interfaces) type.name.lexeme,
      ],
    });
    super.visitClassDeclaration(node);
  }
}

String _thrownType(Expression expression) {
  var token = expression.beginToken;
  if (token.lexeme == 'const' || token.lexeme == 'new') token = token.next!;
  final name = token.lexeme;
  if (name.isEmpty) return '';
  return name[0] == name[0].toUpperCase() && name[0] != name[0].toLowerCase()
      ? name
      : '';
}

String _gradeOf(String name) {
  const faults = {
    'Error',
    'ArgumentError',
    'StateError',
    'UnsupportedError',
    'UnimplementedError',
    'AssertionError',
    'RangeError',
    'IndexError',
    'TypeError',
    'ConcurrentModificationError',
    'NoSuchMethodError',
    'StackOverflowError',
    'OutOfMemoryError',
    'FlutterError',
  };
  if (name.isEmpty) return '';
  if (faults.contains(name)) return 'fault';
  return name == 'Exception' ? 'generic' : 'specific';
}

String _caughtType(TypeAnnotation? type) =>
    type == null ? '' : type.toSource().replaceAll(RegExp(r'<.*$|\?'), '');
