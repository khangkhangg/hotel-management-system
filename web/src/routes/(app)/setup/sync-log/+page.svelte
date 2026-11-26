<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Line = { direction: string; status: string; message: string; at: string };

	let lines = $state<Line[]>([]);
	let loaded = $state(false);
	let message = $state('');

	function load() {
		message = '';
		api
			.get<Line[]>('/api/channel/log')
			.then((l) => ((lines = l), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	$effect(load);
</script>

<svelte:head><title>{t('log.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('log.title')} note={t('log.note')} />
<LoadState {loaded} {message} what={t('log.title')} onretry={load} />

{#if loaded && lines.length === 0}
	<EmptyState title={t('log.emptyTitle')} text={t('log.empty')}>
		{#snippet action()}<Button href="/setup/channels" variant="secondary">{t('log.emptyAction')}</Button>{/snippet}
	</EmptyState>
{:else}
	<ul class="list">
		{#each lines as l, i (i)}
			<li>
				<StatusBadge tone={l.status === 'ok' ? 'success' : 'danger'}>{t(`log.status.${l.status}`)}</StatusBadge>
				<span class="muted">{t(`log.direction.${l.direction}`)} · {formatWhen(l.at)}</span>
				<p>{l.message}</p>
			</li>
		{/each}
	</ul>
{/if}

<style>
	p {
		margin: 0;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: var(--page-width);
	}
	li {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
