Clauses 1 to 3 - the root load() negotiates the locale and returns the resolved strings, against a
client-side i18n runtime.

Bad:

```svelte
<script lang="ts">
  import { _ } from "svelte-i18n";
</script>

<button>{$_("save")}</button>
```

Good:

```ts
// src/lib/server/catalogue.ts
export const locales = ["en", "pt"] as const;
export type Locale = (typeof locales)[number];

export const catalogue = {
  lead: { save: { en: "Save", pt: "Salvar" } },
} satisfies Record<string, Record<string, Record<Locale, string>>>;

export function messagesFor(locale: Locale) {
  return { lead: { save: catalogue.lead.save[locale] } };
}

function isLocale(value: string | undefined): value is Locale {
  return locales.some((locale) => locale === value);
}

export function resolveLocale(cookie: string | undefined, header: string | null): Locale {
  const asked = (header ?? "").split(",").map((part) => part.split(";")[0].trim().split("-")[0]);
  return [cookie, ...asked].filter(isLocale)[0] ?? "en";
}
```

```ts
// src/routes/+layout.server.ts
import type { LayoutServerLoad } from "./$types";
import { messagesFor, resolveLocale } from "$lib/server/catalogue";

export const load: LayoutServerLoad = ({ cookies, request }) => {
  const locale = resolveLocale(cookies.get("locale"), request.headers.get("accept-language"));
  return { locale, messages: messagesFor(locale) };
};
```

```svelte
<script lang="ts">
  let { data } = $props();
</script>

<button>{data.messages.lead.save}</button>
```
