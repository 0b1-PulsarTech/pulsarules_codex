var sink = false;

void use(bool value) {}

class Box {
  bool on = false;
}

void ifFlag(bool on) {
  if (on) {}
}

int ternaryFlag(bool on) => on ? 1 : 2;

void switchFlag(bool on) {
  switch (on) {
    case true:
      break;
    default:
  }
}

int switchExpressionFlag(bool on) => switch (on) {
  true => 1,
  _ => 2,
};

List<int> collectionFlag(bool on) => [if (on) 1];

void storeFlag(bool on) {
  sink = on;
}

void passFlag(bool on) {
  use(on);
}

void memberFlag(bool on, Box box) {
  if (box.on) {}
}

void whileFlag(bool on) {
  while (on) {}
}

void closureFlag(bool on) {
  void inner() {
    if (on) {}
  }

  inner();
}

class Base {
  void ping(bool on) {}
}

class Child extends Base {
  @override
  void ping(bool on) {
    if (on) {}
  }

  void other(bool on) {
    if (on) {}
  }
}

void callCondition(bool on) {
  if (use(on)) {}
}
