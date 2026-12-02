<script lang="ts">
	import type { Info } from '#lib/guest/types.ts';
	import Page from '../../+page.svelte';

	let { data }: { data: { info: Info } } = $props();
</script>

<!-- The confirmation has its own address, so a refresh or Back lands on it. The page reads the code from the address. -->
<Page {data} />
