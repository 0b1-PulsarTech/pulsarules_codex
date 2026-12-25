import 'repo.dart';
void run((void Function(), int) pair) {
  final (save, _) = pair;
  save(); // ok
}
class A { void go({required void Function() load}) { load(); } } // ok
