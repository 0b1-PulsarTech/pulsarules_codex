import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

const importGroups = ['dart:', 'package:', 'relative'];

int _group(String uri) {
  if (uri.startsWith('dart:')) return 0;
  return uri.startsWith('package:') ? 1 : 2;
}

List<Map<String, Object>> importsOf(CompilationUnit unit, Lines lines) => [
  for (final directive in unit.directives.whereType<ImportDirective>())
    {
      'literal': directive.uri.toSource(),
      'line': lines.of(directive.firstTokenAfterCommentAndMetadata),
      'group': _group(directive.uri.stringValue ?? ''),
      'prefix': directive.prefix?.name ?? '',
      'show': [
        for (final shown in directive.combinators.whereType<ShowCombinator>())
          for (final name in shown.shownNames) name.name,
      ].join(' '),
      'hide': [
        for (final hidden in directive.combinators.whereType<HideCombinator>())
          for (final name in hidden.hiddenNames) name.name,
      ].join(' '),
    },
];

List<Map<String, Object>> exportsOf(CompilationUnit unit, Lines lines) => [
  for (final directive in unit.directives)
    if (directive is UriBasedDirective &&
        (directive is ExportDirective || directive is PartDirective))
      {
        'literal': directive.uri.toSource(),
        'line': lines.of(directive.firstTokenAfterCommentAndMetadata),
      },
];
