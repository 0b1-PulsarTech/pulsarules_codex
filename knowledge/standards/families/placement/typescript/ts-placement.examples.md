{{clauses "public-surface"}} - one public entry; everything else under `src/`, never reached by path.

Bad:

```ts
import { Invoice } from "@acme/billing/src/invoice/invoice";
```

Good:

```json
{
  "name": "@acme/billing",
  "exports": { ".": "./src/index.ts" }
}
```

```ts
// packages/billing/src/index.ts
export { Invoice } from "./invoice/invoice";
export type { InvoiceRepository } from "./invoice/invoice_repository";
```

```ts
// packages/web/src/checkout/checkout_page.ts
import { Invoice } from "@acme/billing";
```

{{clauses "executable-entry"}} - an executable wires the library; the library starts nothing.

```ts
// packages/relay/bin/relay.ts
import { Relay, loadConfig } from "../src/index";

const [config, error] = loadConfig(process.env);
if (error !== null) {
  process.exit(1);
}
await new Relay(config).run(AbortSignal.timeout(60_000));
```
