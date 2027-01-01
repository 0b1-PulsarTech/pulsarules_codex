import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/analysis/utilities.dart';

import 'package:pulsarules_dart_summary/calls/calls.dart';
import 'package:pulsarules_dart_summary/calls/comparisons.dart';
import 'package:pulsarules_dart_summary/calls/self_pairs.dart';
import 'package:pulsarules_dart_summary/loops/unordered_loops.dart';
import 'package:pulsarules_dart_summary/names/constants.dart';
import 'package:pulsarules_dart_summary/names/declarations.dart';
import 'package:pulsarules_dart_summary/docs/contracts.dart';
import 'package:pulsarules_dart_summary/docs/docs.dart';
import 'package:pulsarules_dart_summary/docs/elses.dart';
import 'package:pulsarules_dart_summary/docs/errors.dart';
import 'package:pulsarules_dart_summary/errortexts/errortexts.dart';
import 'package:pulsarules_dart_summary/docs/ifs.dart';
import 'package:pulsarules_dart_summary/calls/escapes.dart';
import 'package:pulsarules_dart_summary/calls/fields.dart';
import 'package:pulsarules_dart_summary/calls/fingerprint.dart';
import 'package:pulsarules_dart_summary/core/functions.dart';
import 'package:pulsarules_dart_summary/holds/holds.dart';
import 'package:pulsarules_dart_summary/names/imports.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/core/logicless.dart';
import 'package:pulsarules_dart_summary/names/names.dart';
import 'package:pulsarules_dart_summary/core/numbers.dart';
import 'package:pulsarules_dart_summary/calls/refs.dart';
import 'package:pulsarules_dart_summary/names/scopes.dart';
import 'package:pulsarules_dart_summary/docs/signatures.dart';
import 'package:pulsarules_dart_summary/docs/swallows.dart';
import 'package:pulsarules_dart_summary/calls/nil_guards.dart';
import 'package:pulsarules_dart_summary/calls/settings.dart';
import 'package:pulsarules_dart_summary/shapes/flows.dart';
import 'package:pulsarules_dart_summary/shapes/resolver.dart';
import 'package:pulsarules_dart_summary/shapes/shapes.dart';
import 'package:pulsarules_dart_summary/shapes/type_escapes.dart';
import 'package:pulsarules_dart_summary/shapes/types.dart';
import 'package:pulsarules_dart_summary/twins/twins.dart';

enum SourceKind { library, test }

typedef Source = ({
  String path,
  String content,
  SourceKind kind,
  PackageInfo package,
});

Map<String, Object> summarize(Source source) {
  final isTest = source.kind == SourceKind.test;
  final result = parseString(
    content: source.content,
    path: source.path,
    throwIfDiagnostics: false,
  );
  final lines = Lines(result.lineInfo);
  final unit = result.unit;
  final functions = FunctionCollector(lines, isTest);
  final names = NameCollector(lines);
  final docs = DocCollector(lines, isTest);
  unit.accept(functions);
  unit.accept(names);
  final elses = ElseCollector(lines);
  final numbers = NumberCollector(lines);
  unit.accept(docs);
  unit.accept(elses);
  final ifs = IfTreeCollector(lines);
  unit.accept(ifs);
  unit.accept(numbers);
  final errors = ErrorCollector(lines);
  unit.accept(errors);
  final shapes = shapesOf(unit);
  final types = TypeFacts(Resolver(source.path, source.package, unit));
  return {
    'packagePath': types.resolver.packagePath,
    'shapes': typeShapesOf(unit, lines, types),
    'typeFlows': flowsOf(unit, lines, types),
    'typeEscapes': typeEscapesOf(unit, lines),
    'unorderedLoops': unorderedLoopsOf(unit, lines),
    'functions': functions.functions
        .map(
          (frame) => {
            ...frame.toJson(),
            ...signatureFacts(frame),
            ...fingerprintFacts(shapes, frame),
          },
        )
        .toList(),
    'signatures': signaturesOf(unit, lines),
    'contracts': contractsOf(unit, lines),
    'calls': callsOf(unit, lines),
    'escapes': escapesOf(unit, lines),
    'refs': refsOf(unit, lines),
    'fields': fieldsOf(unit, lines),
    'comparisons': comparisonsOf(unit, lines),
    'selfPairs': selfPairsOf(unit, lines),
    'twins': twinsOf(unit, lines),
    'holds': holdsOf(unit, lines),
    'errorTexts': errorTextsOf(unit, lines),
    'declarations': declarationsOf(unit, lines),
    'constants': constantsOf(unit),
    'scopes': scopesOf(unit, lines),
    'blocks': functions.blocks,
    'imports': importsOf(unit, lines),
    'importGroups': importGroups,
    'names': names.names,
    'docSites': docs.sites,
    'elses': elses.elses,
    'ifs': ifs.ifs,
    'numbers': numbers.numbers,
    'throws': errors.throws,
    'catches': errors.catches,
    'matchers': errors.matchers,
    'nullResults': errors.nullResults,
    'swallows': swallowsOf(unit, lines),
    'settings': settingsOf(unit, lines),
    'nilGuards': nilGuardsOf(unit, lines),
    'classes': errors.classes,
    'exports': exportsOf(unit, lines),
    'withoutLogic': withoutLogic(unit),
    'parseError': _firstError(result, lines),
  };
}

String _firstError(ParseStringResult result, Lines lines) {
  if (result.errors.isEmpty) return '';
  final error = result.errors.first;
  return 'line ${lines.at(error.offset)}: ${error.message}';
}
