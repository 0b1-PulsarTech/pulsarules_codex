export function save(cb: () => void): void;
export function save(): Promise<void>;
export function save(cb?: () => void): any { }
save(() => {}); // ok
