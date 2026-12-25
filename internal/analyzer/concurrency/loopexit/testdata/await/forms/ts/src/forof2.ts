async function save() {}
export function run(items: any[]) {
  for (const [key, save] of items) { save(); } // ok
}
