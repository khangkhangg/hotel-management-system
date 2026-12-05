<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Dialog from '#lib/ui/Dialog.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { connection } from './connection.svelte.ts';

	let open = $state(false);
	const n = $derived(connection.kept.length);
	const refused = $derived(connection.refused);
	const label = $derived(!connection.online ? (n ? t('offline.chip', { n }) : t('offline.chipNone')) : t('offline.notSentChip', { n: refused.length }));
</script>

{#if !connection.online || refused.length}
	<button type="button" class="chip" onclick={() => (open = true)}>
		<StatusBadge tone="warning"><span class="lbl">{label}</span></StatusBadge>
	</button>
	<Dialog title={refused.length ? t('offline.refusedTitle', { n: n + refused.length }) : t('offline.sheetTitle', { n })} bind:open onclose={() => (connection.refused = [])}>
		{#if n || refused.length}
			<table>
				<thead><tr><th scope="col">{t('offline.change')}</th><th scope="col">{t('offline.status')}</th></tr></thead>
				<tbody>
					{#each connection.kept as c (c.id)}
						<tr><td>{t('rooms.room', { number: c.room })}: {c.label}</td><td>{t('offline.kept')}</td></tr>
					{/each}
					{#each refused as c (c.id)}
						<tr><td>{t('rooms.room', { number: c.room })}: {c.label}</td><td>{t('offline.notSent', { why: c.error ?? '' })}</td></tr>
					{/each}
				</tbody>
			</table>
		{:else}
			<p>{t('offline.sheetEmpty')}</p>
		{/if}
		{#if n}<p class="help">{t('offline.sheetHelp')}</p>{/if}
		{#snippet actions()}
			{#if n}<Button onclick={() => connection.send().catch(() => {})}>{t('offline.sendNow')}</Button>{/if}
		{/snippet}
	</Dialog>
{/if}

<style>
	.chip {
		border: 0;
		background: none;
		padding: 0;
		cursor: pointer;
		min-block-size: var(--control-height);
		display: inline-flex;
		align-items: center;
	}
	/* on the narrowest phones the amber dot is enough: the banner at the bottom says what is wrong */
	@media (max-width: 399px) {
		.lbl {
			position: absolute;
			inline-size: 1px;
			block-size: 1px;
			overflow: hidden;
			clip-path: inset(50%);
		}
		.chip {
			min-inline-size: var(--control-height);
			justify-content: center;
		}
	}
	.chip:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
		border-radius: var(--radius-full);
	}
	table {
		inline-size: 100%;
		border-collapse: collapse;
		font: var(--font-body);
	}
	th,
	td {
		text-align: start;
		padding: var(--space-2) var(--space-3);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	th {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	.help {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
