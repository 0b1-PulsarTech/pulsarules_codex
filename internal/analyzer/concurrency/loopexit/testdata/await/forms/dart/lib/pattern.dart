class Repo {
  Future<void> save() async {}
  void run((void Function(), int) pair) {
    final (save, _) = pair;
    save(); // ok
  }
}
Future<void> load() async {}
void go((void Function(), int) pair) {
  final (load, _) = pair;
  load(); // ok
}
void go2(List<void Function()> all) {
  for (final load in all) { load(); } // ok
}
void go3(Object value) {
  if (value case void Function() load) { load(); } // ok
}
