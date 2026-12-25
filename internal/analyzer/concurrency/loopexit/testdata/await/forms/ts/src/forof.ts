async function save() {}
export function run(items: (() => void)[]) {
  for (const save of items) save(); // ok
}
