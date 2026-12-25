export class Repo {
  save(cb: () => void): void;
  save(): Promise<void>;
  save(cb?: any): any {}
  run() { this.save(() => {}); } // ok
}
