class Repo {
  Future<void> save() async {}
}
class Sub extends Repo {
  void run() { save(); } // miss
}
void main() async { }
void go() { main(); } // ok
FutureOr<void> maybe() {}
void go2() { maybe(); } // ok
