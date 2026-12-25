import { save } from './repo';
export const run = (save: () => void) => { save(); }; // ok
