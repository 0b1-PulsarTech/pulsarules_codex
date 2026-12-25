import 'package:ext/ext.dart' as repo;
import 'repo.dart' as repo hide save;
void go() { repo.save(); } // ok
