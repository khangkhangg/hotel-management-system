<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { tabsFor } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';

	// A role lands on its first Money tab (revenue has only Reports).
	onMount(() => {
		const first = session.role ? tabsFor(session.role, '/money')[0] : undefined;
		goto(first?.href ?? '/money/payments', { replaceState: true });
	});
</script>

<SkeletonRows />
