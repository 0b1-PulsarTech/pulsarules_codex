{{clauses "classify-into-one-level" "route-owns-data-and-navigation" "raw-elements-in-atoms"}} - an organism that owns navigation, reads the route's data and uses a raw button,
against an atom wrapped by an organism that takes callbacks, with the route doing the navigating.

Bad:

```svelte
<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
</script>

<button onclick={() => goto("/leads")}>Save {page.data.lead.name}</button>
```

Good:

```svelte
<!-- web/src/lib/presentation/atoms/Button.svelte -->
<script lang="ts">
  let { label, onclick }: { label: string; onclick: () => void } = $props();
</script>

<button type="button" {onclick}>{label}</button>
```

```svelte
<!-- web/src/lib/presentation/organisms/LeadForm.svelte -->
<script lang="ts">
  import Button from "$lib/presentation/atoms/Button.svelte";

  let { saveLabel, onsave }: { saveLabel: string; onsave: () => void } = $props();
</script>

<section>
  <Button label={saveLabel} onclick={onsave} />
</section>
```

```svelte
<!-- src/routes/leads/new/+page.svelte -->
<script lang="ts">
  import { goto } from "$app/navigation";
  import LeadForm from "$lib/presentation/organisms/LeadForm.svelte";

  let { data } = $props();
</script>

<LeadForm saveLabel={data.messages.lead.save} onsave={() => goto("/leads")} />
```
