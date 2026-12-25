export class Repo {
  constructor(private save: () => void) {}
  run() { this.save(); } // ok
}
