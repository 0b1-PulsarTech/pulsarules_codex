import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/loops/appends.dart';
import 'package:pulsarules_dart_summary/loops/flow.dart';
import 'package:pulsarules_dart_summary/loops/kinds.dart';

List<Map<String, Object>> unorderedLoopsOf(CompilationUnit unit, Lines lines) {
  final collector = _Collector(lines);
  unit.accept(collector);
  return collector.loops;
}

class _Collector extends RecursiveAstVisitor<void> {
  _Collector(this.lines);

  final Lines lines;
  final loops = <Map<String, Object>>[];
  Scope _fields = Scope();

  @override
  void visitClassDeclaration(ClassDeclaration node) {
    final outer = _fields;
    _fields = Scope();
    node.accept(_Fields(_fields));
    super.visitClassDeclaration(node);
    _fields = outer;
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _frame(node.name.lexeme, node.parameters, node.body);
    super.visitMethodDeclaration(node);
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {
    final owner = node.parent;
    final name = owner is FunctionDeclaration ? owner.name.lexeme : '';
    _frame(name, node.parameters, node.body);
    super.visitFunctionExpression(node);
  }

  void _frame(String name, FormalParameterList? params, FunctionBody body) {
    final scope = Scope(_fields);
    for (final param in params?.parameters ?? const <FormalParameter>[]) {
      final paramName = param.name?.lexeme;
      if (paramName != null) scope.bind(paramName, param.type, null);
    }
    final frame = _Frame(lines, name, body, scope);
    body.accept(frame);
    loops.addAll(frame.loops);
  }
}

class _Fields extends RecursiveAstVisitor<void> {
  _Fields(this.scope);

  final Scope scope;

  @override
  void visitFieldDeclaration(FieldDeclaration node) {
    for (final variable in node.fields.variables) {
      final name = variable.name.lexeme;
      scope.bind(name, node.fields.type, variable.initializer);
      scope.bind('this.$name', node.fields.type, variable.initializer);
    }
  }
}

class _Frame extends RecursiveAstVisitor<void> {
  _Frame(this.lines, this.name, this.body, this.scope);

  final Lines lines;
  final String name;
  final FunctionBody body;
  final Scope scope;
  final loops = <Map<String, Object>>[];

  @override
  void visitFunctionExpression(FunctionExpression node) {}

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    node.initializer?.accept(this);
    final list = node.parent;
    final type = list is VariableDeclarationList ? list.type : null;
    scope.bind(node.name.lexeme, type, node.initializer);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    node.rightHandSide.accept(this);
    scope.bind(node.leftHandSide.toSource(), null, node.rightHandSide);
  }

  @override
  void visitForStatement(ForStatement node) {
    final parts = node.forLoopParts;
    if (parts is ForEachParts) {
      final kind = scope.kindOf(parts.iterable);
      if (kind != null) _emit(node, parts.iterable, kind);
      if (parts is ForEachPartsWithDeclaration) {
        scope.forget(parts.loopVariable.name.lexeme);
      }
    }
    super.visitForStatement(node);
  }

  void _emit(ForStatement loop, Expression ranged, String kind) {
    final targets = appendTargets(loop, scope);
    if (targets.isEmpty) return;
    loops.add({
      'line': lines.at(loop.offset),
      'endLine': lines.endOf(loop),
      'func': name,
      'ranged': ranged.toSource(),
      'container': kind,
      'appends': [
        for (final target in targets) flowOf(lines, body, loop, target),
      ],
    });
  }
}
