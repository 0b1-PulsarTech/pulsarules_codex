import { save } from './repo';
export const a = () => save(); // ok
export function b() { void save(); } // ok
export function c() { save().catch(() => {}); } // ok
export function d() { save().then(() => {}, () => {}); } // ok
export function e() { return save(); } // ok
export function f() { save(); } // BAD
export async function g() { await save(); } // ok
export function h() { const x = [save()]; } // ok
[1].forEach(() => save()); // ok
