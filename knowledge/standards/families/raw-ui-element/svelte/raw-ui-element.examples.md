```svelte
<!-- bad: a molecule reaching for the raw element -->
<form>
  <button type="submit" class="btn">Save</button>
</form>
```

```svelte
<!-- good: the molecule composes the atom -->
<script lang="ts">
  import Button from '$lib/presentation/atoms/Button.svelte';
</script>

<form>
  <Button type="submit">Save</Button>
</form>
```
