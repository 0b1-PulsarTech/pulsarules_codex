import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/names/name_roles.dart';

const hashMap = 'hash-map';
const hashSet = 'hash-set';

const _hashTypes = {'HashMap': hashMap, 'HashSet': hashSet};

class Scope {
  Scope([Scope? parent])
    : kinds = {...?parent?.kinds},
      keyed = {...?parent?.keyed};

  final Map<String, String> kinds;
  final Set<String> keyed;

  void bind(String name, TypeAnnotation? type, Expression? value) {
    final kind = _hashTypes[typeNameOf(type)] ?? kindOf(value);
    if (kind == null) {
      kinds.remove(name);
    } else {
      kinds[name] = kind;
    }
    const keyedTypes = {
      'Set',
      'Map',
      'HashSet',
      'HashMap',
      'LinkedHashSet',
      'LinkedHashMap',
      'SplayTreeSet',
      'SplayTreeMap',
    };
    final isKeyed =
        keyedTypes.contains(typeNameOf(type)) ||
        value is SetOrMapLiteral ||
        kind != null;
    if (isKeyed) {
      keyed.add(name);
    } else {
      keyed.remove(name);
    }
  }

  void forget(String name) {
    kinds.remove(name);
    keyed.remove(name);
  }

  String? kindOf(Expression? node) {
    switch (node) {
      case ParenthesizedExpression():
        return kindOf(node.expression);
      case SimpleIdentifier():
        return kinds[node.name];
      case PrefixedIdentifier():
        return kinds[node.toSource()] ?? _view(node.prefix, node.identifier);
      case PropertyAccess():
        return kinds[node.toSource()] ?? _view(node.target, node.propertyName);
      case MethodInvocation():
        return _constructed(node.toSource());
      case InstanceCreationExpression():
        return _constructed(node.toSource());
    }
    return null;
  }

  String? _constructed(String source) {
    final start = RegExp(r'^(?:new\s+|const\s+)?(HashMap|HashSet)\s*[<(.]');
    return _hashTypes[start.firstMatch(source)?.group(1)];
  }

  String? _view(Expression? inner, SimpleIdentifier member) {
    const views = {'keys', 'values', 'entries'};
    if (!views.contains(member.name)) return null;
    return kindOf(inner) == hashMap ? hashMap : null;
  }
}
