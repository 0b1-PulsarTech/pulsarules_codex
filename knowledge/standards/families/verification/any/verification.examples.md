Clause 10 - the suite checks the browser it launched.

```ts
// bad: the suite never looks at which browser mode it got
const browser = await chromium.launch({ headless: true });
```

```ts
// good: the new headless mode, and a fast failure on the old one
const browser = await chromium.launch({ args: ["--headless=new", "--hide-scrollbars"] });
if (browser.version().startsWith("HeadlessChrome")) {
  throw new Error("old headless mode: screenshots would not match a real browser");
}
```

Clause 11 - the clock pin comes first.

```ts
// bad: stamp.ts reads Date.now() at load, before the pin runs
import { createdAt } from "../src/stamp";
import "./support/pin-clock";
```

```ts
// good: the pin evaluates before any module that reads the clock
import "./support/pin-clock";
import { createdAt } from "../src/stamp";
```
