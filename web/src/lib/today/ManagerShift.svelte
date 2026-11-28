<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import type { Now } from '#lib/team/team.ts';
	import WorkingToday from './WorkingToday.svelte';

	// Who works today, under the manager's lists. A failed load hides the block: the day's own lists above are the page.
	let now = $state<Now | null>(null);
	onMount(async () => {
		now = await api.get<Now>('/api/team/now').catch(() => null);
	});
</script>

{#if now}<WorkingToday {now} />{/if}
