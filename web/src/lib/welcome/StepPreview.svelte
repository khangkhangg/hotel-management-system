<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';

	let slug = $state('');
	let loaded = $state(false);
	let message = $state('');

	function load() {
		message = '';
		api
			.get<{ slug: string }>('/api/site')
			.then((s) => ((slug = s.slug), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	export async function save(): Promise<void> {}
</script>

<LoadState {loaded} {message} what={t('welcome.step.preview')} onretry={load} />
{#if loaded}
	<p class="muted">{t('welcome.preview.text')}</p>
	<div><Button href={`/book/${slug}`}>{t('siteContent.preview')}</Button></div>
{/if}

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
