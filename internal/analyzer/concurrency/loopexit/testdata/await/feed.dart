import 'dart:async';
import 'repo.dart';

Future<void> load() async {}
void plain() {}
Stream<int> pages() async* {}

class Feed {
  Future<void> push() async {}

  Future<void> run(Client client) async {
    push();
    this.push();
    load();
    save();
    plain();
    pages();
    client.push();
    await load();
    unawaited(load());
    load().ignore();
    load().catchError((Object _) {});
    final one = load();
    final all = [load()];
    keep(load());
    return load();
  }
}

class Heir extends Base {
  void run() {
    load();
  }
}
