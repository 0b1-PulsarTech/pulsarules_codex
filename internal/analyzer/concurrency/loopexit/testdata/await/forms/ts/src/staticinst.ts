class Base { save() {} }
export class Repo extends Base {
  static async save() {}
  run() {
    this.save(); // ok
  }
}
