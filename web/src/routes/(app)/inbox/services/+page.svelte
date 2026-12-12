<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { dateFormat } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Row = { id: string; service: string; date: string; time: string; people: number; note: string; status: 'pending' | 'confirmed' | 'declined' | 'done'; reason: string; price: number; unit: string; code: string; guest: string; room: string; currency: string };

	let rows = $state<Row[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);
	let mode = $state<'' | 'decline' | 'move'>('');
	let target = $state<Row | null>(null);
	let reason = $state('');
	let pickup = $state<Record<string, string>>({});
	let date = $state('');
	let time = $state('');

	async function load() {
		try {
			message = '';
			rows = await api.get<Row[]>('/api/service-requests');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function act(r: Row, what: 'accept' | 'decline' | 'move' | 'done', body: object = {}) {
		busy = true;
		message = ok = '';
		try {
			await api.post(`/api/service-requests/${r.id}/${what}`, body);
			ok = t(`requests.did.${what}`);
			mode = '';
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	function ask(r: Row, m: 'decline' | 'move') {
		target = r;
		mode = m;
		reason = '';
		date = r.date;
		time = r.time;
	}

	const price = (r: Row) => (r.price === 0 ? t('requests.free') : formatMoney(r.unit === 'per_person' ? r.price * r.people : r.price, r.currency || session.currency));
	const when = (r: Row) => (!r.date ? t('requests.noSlot') : r.time ? dateFormat({ dateStyle: 'medium', timeStyle: 'short' }).format(new Date(`${r.date}T${r.time}`)) : dateFormat({ dateStyle: 'medium' }).format(new Date(`${r.date}T00:00`)));
	const groups = $derived([
		{ id: 'pending', rows: rows.filter((r) => r.status === 'pending') },
		{ id: 'confirmed', rows: rows.filter((r) => r.status === 'confirmed') },
		{ id: 'closed', rows: rows.filter((r) => r.status === 'declined' || r.status === 'done') }
	]);
</script>

<svelte:head><title>{t('requests.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('requests.title')} note={t('requests.note')} />
<LoadState {loaded} {message} what={t('requests.title')} onretry={load} />
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}

{#if loaded && !message && groups.every((g) => g.rows.length === 0)}
	<EmptyState title={t('requests.emptyTitle')} text={t('requests.emptyText')} />
{:else if loaded && !message}
	{#each groups as g (g.id)}
		<Section title={t(`requests.group.${g.id}`)}>
			{#if g.rows.length === 0}
				<p class="muted">{t('requests.none')}</p>
			{:else}
				<ul class="list">
					{#each g.rows as r (r.id)}
						<li class="item">
							<div class="body">
								<strong>{r.service} · {when(r)}</strong>
								<span>{r.guest}{r.room ? ' · ' + t('requests.room', { room: r.room }) : ''} · {r.code}</span>
								<span class="muted">{t(r.people === 1 ? 'requests.people.one' : 'requests.people.many', { n: r.people })} · {price(r)}</span>
								{#if r.note}<span class="muted">{r.note}</span>{/if}
								{#if r.reason}<span class="muted">{r.reason}</span>{/if}
							</div>
							<div class="row">
								{#if r.status === 'pending'}
									{#if !r.date}<Field label={t('requests.pickup')} type="time" bind:value={pickup[r.id]} />{/if}
									<Button disabled={busy} onclick={() => act(r, 'accept', { time: pickup[r.id] ?? '' })}>{t('requests.accept')}</Button>
									{#if r.date}<Button variant="secondary" onclick={() => ask(r, 'move')}>{t('requests.move')}</Button>{/if}
									<Button variant="quiet" onclick={() => ask(r, 'decline')}>{t('requests.decline')}</Button>
								{:else if r.status === 'confirmed'}
									{#if r.date}<Button variant="secondary" onclick={() => ask(r, 'move')}>{t('requests.move')}</Button>{/if}
									<Button disabled={busy} onclick={() => act(r, 'done')}>{t('requests.done')}</Button>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</Section>
	{/each}
{/if}

{#if mode && target}
	<SidePanel title={t(mode === 'decline' ? 'requests.decline' : 'requests.move')} open onclose={() => (mode = '')}>
		<form
			id="decision"
			class="stack"
			onsubmit={(e) => {
				e.preventDefault();
				if (target) act(target, mode as 'decline' | 'move', mode === 'decline' ? { reason } : { date, time });
			}}
		>
			{#if mode === 'decline'}
				<Field label={t('requests.reason')} bind:value={reason} />
				<p class="muted">{t('requests.reasonNote')}</p>
			{:else}
				<Field label={t('requests.date')} type="date" bind:value={date} />
				<Field label={t('requests.time')} type="time" bind:value={time} />
			{/if}
		</form>
		{#snippet actions()}<Button type="submit" form="decision" disabled={busy || (mode === 'decline' ? !reason.trim() : !date || !time)}>{t('requests.send')}</Button>{/snippet}
	</SidePanel>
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
	}
	.item {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-border);
	}
	.body {
		display: flex;
		flex-direction: column;
		flex: 1;
		min-inline-size: calc(var(--space-8) * 7);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--gap-related);
	}
	@media (width < 640px) {
		.row {
			flex-direction: column;
			align-items: stretch;
		}
	}

	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
