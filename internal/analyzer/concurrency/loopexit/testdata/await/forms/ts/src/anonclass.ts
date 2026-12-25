export class Repo {
  async save() {}
  make() {
    return class {
      save() {}
      run() {
        this.save(); // ok
      }
    };
  }
}
