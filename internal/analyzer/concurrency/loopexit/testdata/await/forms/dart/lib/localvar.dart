class Repo {
  Future<void> save() async {}
  void run(Map<String, void Function()> all) {
    final save = all['x']!;
    save(); // ok
  }
}
