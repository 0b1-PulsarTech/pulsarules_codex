part of 'errortexts.dart';

class _Binding {
  const _Binding(this.value, this.end);

  final Expression? value;
  final int end;
}

typedef _AliasScope = Map<String, List<_Binding>>;

typedef _Found = ({_Binding binding, List<_AliasScope> outer});

_Found? _lastBinding(String name, int at, List<_AliasScope> scopes) {
  for (var index = scopes.length - 1; index >= 0; index--) {
    _Binding? best;
    for (final item in scopes[index][name] ?? const <_Binding>[]) {
      if (item.end <= at && (best == null || item.end >= best.end)) best = item;
    }
    if (best != null) {
      return (binding: best, outer: scopes.sublist(0, index + 1));
    }
  }
  return null;
}

_TextForm? _aliasSource(String name, int at, List<_AliasScope> scopes) {
  final found = _lastBinding(name, at, scopes);
  return found == null ? null : _textForm(found.binding.value, found.outer);
}

extension on _AliasScope {
  void bind(String name, Expression? value, int end) =>
      putIfAbsent(name, () => []).add(_Binding(value, end));
}
