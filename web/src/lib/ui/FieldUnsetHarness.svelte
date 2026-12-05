<script lang="ts">
	import Field from './Field.svelte';

	// Test only: a field bound to a record entry that does not exist yet.
	let prices = $state<Record<string, string>>({});
</script>

<Field label="Price" bind:value={prices['room-1']} />
