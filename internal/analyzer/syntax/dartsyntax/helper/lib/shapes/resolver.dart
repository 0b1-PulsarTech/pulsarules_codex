import 'package:analyzer/dart/ast/ast.dart';

typedef PackageInfo = ({String name, String dir});

const _skipped = {
  'int',
  'double',
  'num',
  'String',
  'bool',
  'Object',
  'dynamic',
  'void',
  'Null',
  'Never',
  'List',
  'Map',
  'Set',
  'Iterable',
  'Iterator',
  'Future',
  'FutureOr',
  'Stream',
  'StreamController',
  'StreamSubscription',
  'Completer',
  'Timer',
  'DateTime',
  'Duration',
  'Uri',
  'Type',
  'Function',
  'Symbol',
  'Record',
  'Enum',
  'BigInt',
  'RegExp',
  'StringBuffer',
  'Error',
  'Exception',
  'Comparable',
  'Uint8List',
  'Random',
  'File',
  'Directory',
};

class _Import {
  _Import(this.target, this.prefix, this.shows, this.hides);

  final String target;
  final String? prefix;
  final Set<String> shows;
  final Set<String> hides;

  bool get isSdk => target.startsWith('dart:');

  bool exposes(String name) =>
      shows.isEmpty ? !hides.contains(name) : shows.contains(name);
}

class Resolver {
  Resolver(this.path, this.info, CompilationUnit unit) {
    packagePath = canonical(path);
    for (final directive in unit.directives.whereType<ImportDirective>()) {
      _imports.add(
        _Import(
          _target(directive.uri.stringValue ?? ''),
          directive.prefix?.name,
          _shown(directive),
          _hidden(directive),
        ),
      );
    }
    for (final declaration in unit.declarations) {
      _declare(declaration);
    }
  }

  final String path;
  final PackageInfo info;
  late final String packagePath;
  final _imports = <_Import>[];
  final locals = <String>{};
  final interfaces = <String>{};
  final funcTypes = <String>{};

  String canonical(String repoPath) {
    if (info.name.isEmpty) return repoPath;
    final lib = info.dir.isEmpty ? 'lib/' : '${info.dir}/lib/';
    return repoPath.startsWith(lib)
        ? 'package:${info.name}/${repoPath.substring(lib.length)}'
        : repoPath;
  }

  String? packageOf(String? prefix, String name, Set<String> scope) {
    if (prefix != null) {
      final match = _imports.where((item) => item.prefix == prefix);
      if (match.isEmpty) return '';
      return match.first.isSdk ? null : match.first.target;
    }
    if (scope.contains(name)) return null;
    if (locals.contains(name)) return packagePath;
    final plain = _imports.where((item) => item.prefix == null).toList();
    final shown = plain.where((item) => item.shows.contains(name)).toList();
    if (shown.length == 1) return shown.first.isSdk ? null : shown.first.target;
    if (_skipped.contains(name)) return null;
    final open = plain
        .where((item) => !item.isSdk && item.exposes(name))
        .toList();
    return open.length == 1 ? open.first.target : '';
  }

  bool isSkipped(String name) => _skipped.contains(name);

  String _target(String uri) {
    if (uri.startsWith('package:') || uri.startsWith('dart:')) return uri;
    return canonical(Uri.parse(path).resolve(uri).path);
  }

  void _declare(CompilationUnitMember declaration) {
    switch (declaration) {
      case ClassDeclaration(
        :final namePart,
        :final abstractKeyword,
        :final interfaceKeyword,
      ):
        final name = namePart.typeName.lexeme;
        locals.add(name);
        if (abstractKeyword != null && interfaceKeyword != null) {
          interfaces.add(name);
        }
      case MixinDeclaration(:final name):
        locals.add(name.lexeme);
      case EnumDeclaration(:final namePart):
        locals.add(namePart.typeName.lexeme);
      case ExtensionTypeDeclaration(:final namePart):
        locals.add(namePart.typeName.lexeme);
      case FunctionTypeAlias(:final name):
        locals.add(name.lexeme);
        funcTypes.add(name.lexeme);
      case GenericTypeAlias(:final name, :final functionType):
        locals.add(name.lexeme);
        if (functionType != null) funcTypes.add(name.lexeme);
      case ClassTypeAlias(:final name):
        locals.add(name.lexeme);
      default:
    }
  }
}

Set<String> _shown(ImportDirective directive) => {
  for (final combinator in directive.combinators.whereType<ShowCombinator>())
    for (final name in combinator.shownNames) name.name,
};

Set<String> _hidden(ImportDirective directive) => {
  for (final combinator in directive.combinators.whereType<HideCombinator>())
    for (final name in combinator.hiddenNames) name.name,
};
