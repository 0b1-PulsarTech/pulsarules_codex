export class Repo {
  async save() {}
  make() {
    return {
      save() {},
      run() {
        this.save(); // ok
      },
    };
  }
}
