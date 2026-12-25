class Repo {
  Future<void> save() async {}
  void run(void Function() save) {
    save(); // ok
  }
}
