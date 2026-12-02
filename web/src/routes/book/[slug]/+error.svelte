<script lang="ts">
	import { page } from '$app/state';

	const missing = $derived(page.status === 404);
</script>

<svelte:head><title>{missing ? 'Hotel not found' : 'Page not available'}</title></svelte:head>

<main class="page">
	<h1>{missing ? 'We could not find this hotel' : 'This page is not available right now'}</h1>
	<p>{missing ? 'Check the address you were given, or ask the hotel for its booking link.' : 'Try again in a minute.'}</p>
</main>
