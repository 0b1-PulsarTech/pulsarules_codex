import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';

import 'package:pulsarules_dart_summary/core/blocks.dart';
import 'package:pulsarules_dart_summary/core/complexity.dart';
import 'package:pulsarules_dart_summary/core/defaults.dart';
import 'package:pulsarules_dart_summary/core/flags.dart';
import 'package:pulsarules_dart_summary/core/frame.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

class FunctionCollector extends ComplexityCounter {
  FunctionCollector(this.lines, this.isTest);

  final Lines lines;
  final bool isTest;
  final functions = <Frame>[];
  final blocks = <Map<String, Object>>[];

  void _scope(Frame? frame, void Function() visitChildren) {
    if (frame == null) {
      visitChildren();
      return;
    }
    functions.add(frame);
    stack.add(frame);
    visitChildren();
    stack.removeLast();
  }

  Frame? _frame(
    String name,
    String kind,
    Token first,
    FunctionBody body, {
    required FormalParameterList? params,
    bool isOverride = false,
    bool isSetter = false,
    Placement placement = const Placement(),
    Declaration? declaration,
  }) {
    final int start, end, firstStatement;
    switch (body) {
      case BlockFunctionBody():
        start = lines.of(body.block.leftBracket);
        end = lines.of(body.block.rightBracket);
        final statements = body.block.statements;
        firstStatement = statements.isEmpty
            ? 0
            : lines.of(statements.first.beginToken);
        if (!placement.nested || placement.testContainer) {
          blocks.addAll(blockDepths(body.block, lines));
        }
      case ExpressionFunctionBody():
        start = lines.of(body.expression.beginToken);
        end = lines.endOf(body.expression);
        firstStatement = start;
      default:
        return null;
    }
    final all = params?.parameters ?? const <FormalParameter>[];
    final named = all.where((param) => param.isNamed).length;
    return Frame(
      name: name,
      kind: kind,
      line: lines.of(first),
      start: start,
      end: end,
      firstStatement: firstStatement,
      params: all.length - named,
      flags: boolParams(all, lines, body),
      paramDefaults: paramDefaults(all),
      paramTypes: paramTypes(all),
      override: isOverride,
      setter: isSetter,
      nested: placement.nested,
      testContainer: placement.testContainer,
      isAsync: declaration != null && isAwaitable(declaration),
      owner: declaration == null ? '' : ownerOf(declaration),
      returns: returnsOf(declaration),
      topLevel: declaration?.parent is CompilationUnit,
    );
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    final expression = node.functionExpression;
    final frame = _frame(
      node.name.lexeme,
      node.isGetter || node.isSetter ? 'accessor' : 'function',
      node.firstTokenAfterCommentAndMetadata,
      expression.body,
      params: expression.parameters,
      isSetter: node.isSetter,
      placement: Placement(
        testContainer:
            isTest &&
            node.name.lexeme == 'main' &&
            node.parent is CompilationUnit,
      ),
      declaration: node,
    );
    _scope(frame, () => super.visitFunctionDeclaration(node));
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    final frame = _frame(
      node.name.lexeme,
      node.isGetter || node.isSetter ? 'accessor' : 'method',
      node.firstTokenAfterCommentAndMetadata,
      node.body,
      params: node.parameters,
      isSetter: node.isSetter,
      isOverride: node.metadata.any(
        (annotation) => annotation.name.name == 'override',
      ),
      declaration: node,
    );
    _scope(frame, () => super.visitMethodDeclaration(node));
  }

  @override
  void visitConstructorDeclaration(ConstructorDeclaration node) {
    final owner = node.typeName?.name ?? '';
    final suffix = node.name == null ? '' : '.${node.name!.lexeme}';
    final frame = _frame(
      '$owner$suffix',
      'constructor',
      node.firstTokenAfterCommentAndMetadata,
      node.body,
      params: node.parameters,
    );
    _scope(frame, () => super.visitConstructorDeclaration(node));
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {
    final parent = node.parent;
    if (parent is FunctionDeclaration) {
      super.visitFunctionExpression(node);
      return;
    }
    final bound = parent is VariableDeclaration && parent.initializer == node;
    final frame = _frame(
      bound ? parent.name.lexeme : 'closure',
      'closure',
      node.beginToken,
      node.body,
      params: node.parameters,
      placement: Placement(
        nested: !bound,
        testContainer: isTest && _isTestArgument(node),
      ),
    );
    _scope(frame, () => super.visitFunctionExpression(node));
  }

  bool _isTestArgument(FunctionExpression node) {
    const testCalls = {
      'test',
      'testWidgets',
      'group',
      'setUp',
      'setUpAll',
      'tearDown',
      'tearDownAll',
    };
    final list = node.parent;
    final call = list?.parent;
    return list is ArgumentList &&
        call is MethodInvocation &&
        call.target == null &&
        testCalls.contains(call.methodName.name);
  }
}
