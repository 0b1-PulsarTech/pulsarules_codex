import 'dart:async';
import 'repo.dart';
void a() => save(); // ok
Future<void> b() => save(); // ok
void c() { unawaited(save()); } // ok
void d() { save().ignore(); } // ok
void e() { save().catchError((_) {}); } // ok
void f() { save(); } // BAD
Future<void> g() async { await save(); } // ok
void h() { final x = [save()]; } // ok
void i() { [1].forEach((_) => save()); } // ok
