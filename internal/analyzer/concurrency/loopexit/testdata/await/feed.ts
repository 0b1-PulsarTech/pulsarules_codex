import { save } from './repo';

async function load() {}
function plain() {}
async function* pages() {}
function typed(): Promise<void> { return Promise.resolve(); }

class Feed {
  async push() {}

  async run(client) {
    this.push();
    load();
    typed();
    save();
    plain();
    pages();
    client.push();
    await load();
    void load();
    load().catch(() => {});
    load().then(plain, plain);
    const one = load();
    const all = [load()];
    keep(load());
    return load();
  }
}

async function spare() {}

export function shadow(spare) {
  spare();
}
