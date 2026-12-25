class Repo {
  Repo({required this.save});
  final void Function() save;
  void run() { save(); } // ok
}
