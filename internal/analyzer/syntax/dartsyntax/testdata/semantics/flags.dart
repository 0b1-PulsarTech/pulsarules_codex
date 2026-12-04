void run(
  bool on,
  int count, {
  bool? off,
  required bool force,
  bool verbose = false,
  List<bool> many = const [],
}) {}

class Toggle {
  Toggle(this.enabled, bool locked) {}

  final bool enabled;

  void flip(bool value) {}

  bool get state => enabled;
}

final handler = (bool ok) => ok;
