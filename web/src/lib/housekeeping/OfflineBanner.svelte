<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { t } from '#lib/i18n.ts';
	import { offline } from './offline.svelte.ts';

	const n = $derived(offline.queue.length);
	const waiting = $derived(n === 0 ? t('offline.nothing') : n === 1 ? t('offline.waitingOne') : t('offline.waiting', { n }));
	// One state at a time: no connection, sending, or the result of the last send.
	const state = $derived(!offline.online ? 'down' : offline.syncing ? 'sync' : offline.result ? 'done' : '');
</script>

{#if state}
	<div class="banner" class:down={state === 'down'} role="status" aria-live="polite">
		<p>{state === 'down' ? waiting : state === 'sync' ? t('offline.syncing', { n }) : offline.result}</p>
		{#if state === 'done'}<Button variant="quiet" onclick={() => offline.dismiss()}>{t('offline.dismiss')}</Button>{/if}
	</div>
{/if}

<style>
	.banner {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--pad-control-x);
		border-radius: var(--radius-md);
		background: var(--color-status-success-bg);
		color: var(--color-status-success-fg);
		font: var(--font-body);
	}
	.down {
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	p {
		margin: 0;
	}
</style>
