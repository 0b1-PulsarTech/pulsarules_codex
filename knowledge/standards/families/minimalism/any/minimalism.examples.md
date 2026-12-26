{{clauses "search-before-writing"}} - a local copy of a function a shared module exports.

Bad:

```js
const waitFor = (page, predicate, arg) =>
  page.waitForFunction(predicate, { timeout: 8000 }, arg);
```

Good:

```js
import { waitFor } from './harness/wait.mjs';
```
