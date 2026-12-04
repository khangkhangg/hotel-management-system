<script lang="ts">
	import { page } from '$app/state';
	import { translate } from '#lib/guest/locale.ts';
	import Button from '#lib/ui/Button.svelte';

	const missing = $derived(page.status === 404);
	const lang = $derived((page.data as { lang?: string }).lang ?? 'en');
	const t = (key: string) => translate(lang, key);
</script>

<svelte:head><title>{missing ? t('guest.notFound.title') : t('guest.outage.title')}</title></svelte:head>

<main class="page">
	<h1>{missing ? t('guest.notFound.title') : t('guest.outage.title')}</h1>
	<p>{missing ? t('guest.notFound.body') : t('guest.outage.body')}</p>
	{#if missing}
		<Button variant="primary" href="/">{t('guest.notFound.action')}</Button>
	{:else}
		<Button variant="primary" onclick={() => location.reload()}>{t('guest.outage.retry')}</Button>
	{/if}
</main>

<style>
	.page { max-inline-size: 45ch; margin-inline: auto; padding: var(--space-4); }
</style>
