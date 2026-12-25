export class Repo {
  async save() {}
  run(target: any) {
    target.go = function () {
      this.save(); // ok
    };
  }
}
