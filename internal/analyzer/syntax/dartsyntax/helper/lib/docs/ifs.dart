import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

class IfTreeCollector extends RecursiveAstVisitor<void> {
  IfTreeCollector(this.lines);

  final Lines lines;
  final ifs = <Map<String, Object>>[];
  var _bodies = 0;

  @override
  void visitBlockFunctionBody(BlockFunctionBody node) {
    _bodies++;
    super.visitBlockFunctionBody(node);
    _bodies--;
  }

  @override
  void visitIfStatement(IfStatement node) {
    if (_bodies == 0) {
      super.visitIfStatement(node);
      return;
    }
    final tree = _IfTree()..grow(node, 0);
    ifs.add({
      'line': lines.of(node.ifKeyword),
      'nestedDepths': tree.nestedDepths,
      'elseArms': tree.elseArms,
    });
  }
}

class _IfTree {
  final nestedDepths = <int>[];
  var elseArms = 0;

  void grow(IfStatement node, int depth) {
    node.thenStatement.accept(_NestedIfs(this, depth + 1));
    final other = node.elseStatement;
    if (other == null) return;
    elseArms++;
    if (other is IfStatement) {
      grow(other, depth);
      return;
    }
    other.accept(_NestedIfs(this, depth + 1));
  }
}

class _NestedIfs extends RecursiveAstVisitor<void> {
  _NestedIfs(this.tree, this.depth);

  final _IfTree tree;
  final int depth;

  @override
  void visitIfStatement(IfStatement node) {
    tree.nestedDepths.add(depth);
    tree.grow(node, depth);
  }
}
