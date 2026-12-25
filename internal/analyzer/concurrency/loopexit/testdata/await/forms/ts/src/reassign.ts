let save = async () => {};
export function swap(other: any) { save = other; }
export function run() {
  save(); // ok
}
