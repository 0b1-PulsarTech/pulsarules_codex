import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

const _sizes = {'length', 'isEmpty', 'isNotEmpty'};

bool mentions(AstNode node, String target, {required bool skipCalls}) {
  final finder = _Mentions(target, skipCalls);
  node.accept(finder);
  return finder.found;
}

bool isSortOf(MethodInvocation node, String target) =>
    node.methodName.name == 'sort' && node.realTarget?.toSource() == target;

class _Mentions extends RecursiveAstVisitor<void> {
  _Mentions(this.target, this.skipCalls);

  final String target;
  final bool skipCalls;
  bool found = false;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (node.name == target) found = true;
  }

  @override
  void visitNamedArgument(NamedArgument node) =>
      node.argumentExpression.accept(this);

  @override
  void visitPrefixedIdentifier(PrefixedIdentifier node) {
    if (node.toSource() == target) {
      found = true;
    } else if (!_sizes.contains(node.identifier.name)) {
      node.prefix.accept(this);
    }
  }

  @override
  void visitPropertyAccess(PropertyAccess node) {
    if (node.toSource() == target) {
      found = true;
    } else if (!_sizes.contains(node.propertyName.name)) {
      node.target?.accept(this);
    }
  }

  @override
  void visitCascadeExpression(CascadeExpression node) {
    final sorted = node.cascadeSections.any(
      (section) =>
          section is MethodInvocation &&
          section.methodName.name == 'sort' &&
          node.target.toSource() == target,
    );
    if (!sorted) super.visitCascadeExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    if (skipCalls) return;
    node.realTarget?.accept(this);
    node.argumentList.accept(this);
  }
}
