part of 'errortexts.dart';

class _AliasSpan {
  const _AliasSpan(this.from, this.to);

  final int from;
  final int to;
}

class _AliasEntry {
  const _AliasEntry.assign(this.value, this.span) : hide = false;

  const _AliasEntry.hide(this.span)
    : hide = true,
      value = null;

  final Expression? value;
  final _AliasSpan? span;
  final bool hide;
}

class _AliasScope {
  final entries = <String, List<_AliasEntry>>{};
  final active = <String>{};

  void assign(String name, Expression value, _AliasSpan span) {
    entries.putIfAbsent(name, () => []).add(_AliasEntry.assign(value, span));
  }

  void hide(String name) {
    entries.putIfAbsent(name, () => []).add(const _AliasEntry.hide(null));
  }

  bool hiddenAt(String name, int at) {
    final list = entries[name];
    if (list == null) return false;
    for (final item in list) {
      if (!item.hide) continue;
      final span = item.span;
      if (span == null || (span.from <= at && at < span.to)) return true;
    }
    return false;
  }

  _AliasEntry? assignedAt(String name, int at) {
    final list = entries[name];
    if (list == null) return null;
    _AliasEntry? best;
    for (final item in list) {
      if (item.hide) continue;
      final span = item.span;
      if (span != null && span.to > at) continue;
      final bestSpan = best?.span;
      if (best == null ||
          span == null ||
          bestSpan == null ||
          span.from >= bestSpan.from) {
        best = item;
      }
    }
    return best;
  }
}

_TextForm? _aliasSource(String name, int at, List<_AliasScope> scopes) {
  for (var index = scopes.length - 1; index >= 0; index--) {
    final scope = scopes[index];
    if (scope.hiddenAt(name, at)) return null;
    final assigned = scope.assignedAt(name, at);
    if (assigned == null) continue;
    if (scope.active.contains(name)) return null;
    scope.active.add(name);
    final result = _textForm(assigned.value, scopes.sublist(0, index + 1));
    scope.active.remove(name);
    return result;
  }
  return null;
}

bool _hiddenFrom(String name, int at, List<_AliasScope> scopes, int from) {
  for (var index = scopes.length - 1; index >= from; index--) {
    if (scopes[index].hiddenAt(name, at)) return true;
  }
  return false;
}

bool _bound(String name, int at, List<_AliasScope> scopes) {
  for (var index = scopes.length - 1; index >= 0; index--) {
    final scope = scopes[index];
    if (scope.hiddenAt(name, at) || scope.assignedAt(name, at) != null) {
      return true;
    }
  }
  return false;
}
