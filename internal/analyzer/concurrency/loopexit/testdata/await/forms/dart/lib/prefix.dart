import 'package:ext/ext.dart';
import 'repo.dart' as repo;
void run() {
  save(); // ok
  repo.save(); // BAD
}
