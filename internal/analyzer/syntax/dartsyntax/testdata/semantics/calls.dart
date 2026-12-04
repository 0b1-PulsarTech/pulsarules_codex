import 'dart:io' as io;
import 'package:grpc/grpc.dart' as grpc;

void run(String token, Object cfg) {
  io.exit(2);
  final out = log.info('a ${token} ${cfg.key}', token.toString());
  check(grpc.StatusCode.unknown);
  probe(mk(token), -(3));
  status = grpc.StatusCode.unknown;
}
