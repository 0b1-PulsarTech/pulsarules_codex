import { save } from './repo';
export function run(ok: boolean) { ok && save(); } // miss
export function run2(ok: boolean) { ok ? save() : null; } // miss
