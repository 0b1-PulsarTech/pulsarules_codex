import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/frame.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> signaturesOf(CompilationUnit unit, Lines lines) {
  final collector = _SignatureCollector(lines);
  unit.accept(collector);
  return collector.signatures;
}

Map<String, Object> signatureFacts(Frame frame) => {
  if (frame.testContainer && frame.kind == 'closure') 'test': true,
};

class _SignatureCollector extends RecursiveAstVisitor<void> {
  _SignatureCollector(this.lines);

  final Lines lines;
  final signatures = <Map<String, Object>>[];

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    _add(
      node.name.lexeme,
      node.firstTokenAfterCommentAndMetadata,
      node.returnType,
    );
    super.visitFunctionDeclaration(node);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _add(
      node.name.lexeme,
      node.firstTokenAfterCommentAndMetadata,
      node.returnType,
    );
    super.visitMethodDeclaration(node);
  }

  @override
  void visitFunctionTypeAlias(FunctionTypeAlias node) {
    _add(
      node.name.lexeme,
      node.firstTokenAfterCommentAndMetadata,
      node.returnType,
    );
    super.visitFunctionTypeAlias(node);
  }

  @override
  void visitGenericFunctionType(GenericFunctionType node) {
    final alias = node.parent;
    if (alias is GenericTypeAlias) {
      _add(
        alias.name.lexeme,
        alias.firstTokenAfterCommentAndMetadata,
        node.returnType,
      );
      super.visitGenericFunctionType(node);
      return;
    }
    _add('function type', node.beginToken, node.returnType);
    super.visitGenericFunctionType(node);
  }

  void _add(String name, Token first, TypeAnnotation? returned) {
    final results = _recordResults(returned);
    if (results.isEmpty) return;
    signatures.add({'name': name, 'line': lines.of(first), 'results': results});
  }
}

List<Map<String, Object>> _recordResults(TypeAnnotation? type) {
  const wrappers = {'Future', 'FutureOr'};
  var current = type;
  while (current is NamedType &&
      wrappers.contains(current.name.lexeme) &&
      current.typeArguments?.arguments.length == 1) {
    current = current.typeArguments!.arguments.first;
  }
  if (current is! RecordTypeAnnotation) return const [];
  return [
    for (final field in current.positionalFields)
      {
        if (field.name != null) 'name': field.name!.lexeme,
        'type': field.type.toSource(),
      },
  ];
}
