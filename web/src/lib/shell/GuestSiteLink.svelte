<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Icon from '#lib/ui/Icon.svelte';

	let slug = $state('');
	onMount(async () => {
		try {
			slug = (await api.get<{ slug: string }>('/api/site')).slug;
		} catch {
			// no address, so no link
		}
	});
</script>

{#if slug}
	<a class="link" href={`/book/${slug}`} target="_blank" rel="noopener" aria-label={t('site.viewGuest')} title={t('site.viewGuest')}><Icon name="globe" /></a>
{/if}

<style>
	.link {
		display: grid;
		place-items: center;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-md);
		color: var(--color-text);
	}
	@media (hover: hover) {
		.link:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.link:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
</style>
