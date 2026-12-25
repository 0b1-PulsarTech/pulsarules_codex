class Repo {
  Future<void> save() async {}
  void run() {
    void save() {}
    save(); // ok
  }
}
