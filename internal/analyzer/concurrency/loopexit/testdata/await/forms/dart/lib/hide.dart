import 'package:ext/ext.dart';
import 'repo.dart' hide save;
void run() {
  save(); // ok
  load(); // BAD
}
