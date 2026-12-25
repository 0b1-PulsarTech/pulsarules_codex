void save() async {}
void run() {
  save(); // ok
}
class Page {
  void _load() async {}
  void open() {
    _load(); // ok
  }
}
