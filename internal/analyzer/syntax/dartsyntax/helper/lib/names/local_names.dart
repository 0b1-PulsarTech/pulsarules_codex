import 'package:analyzer/dart/ast/ast.dart';

bool isLocal(SimpleIdentifier target) {
  final name = target.name;
  for (AstNode? node = target.parent; node != null; node = node.parent) {
    if (node is FunctionExpression && _paramsDeclare(node.parameters, name)) {
      return true;
    }
    if (node is MethodDeclaration && _paramsDeclare(node.parameters, name)) {
      return true;
    }
    if (node is ConstructorDeclaration &&
        _paramsDeclare(node.parameters, name)) {
      return true;
    }
    if (node is Block && _blockDeclares(node, name)) return true;
    if (node is ForStatement && _forDeclares(node, name)) return true;
    if (node is CatchClause && _catchDeclares(node, name)) return true;
  }
  return false;
}

bool _paramsDeclare(FormalParameterList? list, String name) {
  for (final parameter in list?.parameters ?? const <FormalParameter>[]) {
    if (parameter is FieldFormalParameter ||
        parameter is SuperFormalParameter) {
      continue;
    }
    if (parameter.name?.lexeme == name) return true;
  }
  return false;
}

bool _blockDeclares(Block block, String name) {
  for (final statement in block.statements) {
    if (statement is VariableDeclarationStatement) {
      for (final variable in statement.variables.variables) {
        if (variable.name.lexeme == name) return true;
      }
    } else if (statement is FunctionDeclarationStatement) {
      if (statement.functionDeclaration.name.lexeme == name) return true;
    }
  }
  return false;
}

bool _forDeclares(ForStatement node, String name) {
  final parts = node.forLoopParts;
  if (parts is ForPartsWithDeclarations) {
    for (final variable in parts.variables.variables) {
      if (variable.name.lexeme == name) return true;
    }
  } else if (parts is ForEachPartsWithDeclaration) {
    if (parts.loopVariable.name.lexeme == name) return true;
  }
  return false;
}

bool _catchDeclares(CatchClause node, String name) =>
    node.exceptionParameter?.name.lexeme == name ||
    node.stackTraceParameter?.name.lexeme == name;
