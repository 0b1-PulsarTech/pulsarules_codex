import 'repo.dart';
import 'package:ext/ext.dart';
class A extends Other { void go() { save(); } } // ok
mixin M on Other { void go() { save(); } } // ok
extension E on Other { void go() { save(); } } // ok
class B with Other { void go() { save(); } } // ok
enum K { a; void go() { save(); } } // miss
