<script lang="ts">
	import { page } from '$app/state';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';

	const missing = $derived(page.status === 404);
</script>

<svelte:head><title>{missing ? t('notFound.title') : t('error.page.title')} · {t('app.name')}</title></svelte:head>

<main class="page">
	<h1>{missing ? t('notFound.title') : t('error.page.title')}</h1>
	{#if !missing}<p>{t('error.page.body')}</p>{/if}
	{#if missing}
		<Button href="/">{t('error.page.home')}</Button>
	{:else}
		<Button onclick={() => location.reload()}>{t('common.retry')}</Button>
		<Button variant="quiet" href="/">{t('error.page.home')}</Button>
	{/if}
</main>

<style>
	.page { max-inline-size: 45ch; margin-inline: auto; padding: var(--space-4); }
</style>
