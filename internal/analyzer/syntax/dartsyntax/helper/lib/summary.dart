import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/analysis/utilities.dart';

import 'calls.dart';
import 'comparisons.dart';
import 'declarations.dart';
import 'docs.dart';
import 'elses.dart';
import 'errors.dart';
import 'escapes.dart';
import 'fields.dart';
import 'fingerprint.dart';
import 'functions.dart';
import 'imports.dart';
import 'lines.dart';
import 'logicless.dart';
import 'names.dart';
import 'numbers.dart';
import 'refs.dart';
import 'scopes.dart';
import 'signatures.dart';

enum SourceKind { library, test }

Map<String, Object> summarize(String path, String content, SourceKind kind) {
  final isTest = kind == SourceKind.test;
  final result = parseString(
    content: content,
    path: path,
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
  unit.accept(numbers);
  final errors = ErrorCollector(lines);
  unit.accept(errors);
  final shapes = shapesOf(unit);
  return {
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
    'calls': callsOf(unit, lines),
    'escapes': escapesOf(unit, lines),
    'refs': refsOf(unit, lines),
    'fields': fieldsOf(unit, lines),
    'comparisons': comparisonsOf(unit, lines),
    'declarations': declarationsOf(unit, lines),
    'scopes': scopesOf(unit, lines),
    'blocks': functions.blocks,
    'imports': importsOf(unit, lines),
    'importGroups': importGroups,
    'names': names.names,
    'docSites': docs.sites,
    'elses': elses.elses,
    'numbers': numbers.numbers,
    'throws': errors.throws,
    'catches': errors.catches,
    'matchers': errors.matchers,
    'nullResults': errors.nullResults,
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
