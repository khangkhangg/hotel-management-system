<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import { connection } from './connection.svelte.ts';

	let { wide }: { wide: boolean } = $props();
</script>

{#if !connection.online}
	<p class="banner" role="status" class:wide>{connection.kept.length ? t('offline.banner') : t('offline.bannerNone')}</p>
{/if}

<style>
	/* fixed, so nothing on the page moves when the connection goes */
	.banner {
		position: fixed;
		inset-inline: 0;
		inset-block-end: calc(var(--bottom-bar-height) + env(safe-area-inset-bottom));
		z-index: var(--layer-toast);
		margin: 0;
		padding: var(--space-2) var(--space-4);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
		border-block-start: var(--border-width) solid var(--color-status-warning-border);
		font: var(--font-body);
	}
	@media (min-width: 640px) {
		.banner {
			inset-inline-start: var(--rail-width);
			inset-block-end: 0;
		}
		.banner.wide {
			inset-inline-start: var(--sidebar-width);
		}
	}
</style>
