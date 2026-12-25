import { save } from './repo';
export function run({ save }: { save: () => void }) {
  save(); // ok
}
