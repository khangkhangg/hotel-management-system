<script lang="ts">
	import { formatDay } from '#lib/booking/dates.ts';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, parseMoney } from '#lib/booking/money.ts';
	import { groupRuns, plainMoney, signedMoney, suggestionEffect, type Suggestion } from '#lib/prices/grid.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Limit = { roomTypeId: string; floor: number | null; ceiling: number | null };
	type RoomType = { id: string; name: string };
	type Competitor = { id: string; date: string; name: string; price: number };

	const currency = $derived(session.currency);
	const iso = (d: Date) => d.toISOString().slice(0, 10);
	const today = iso(new Date());
	const later = iso(new Date(Date.now() + 30 * 86400000));

	let suggestions = $state<Suggestion[]>([]);
	let checked = $state<Record<string, boolean>>({});
	let roomTypes = $state<RoomType[]>([]);
	let limits = $state<Record<string, { floor: string; ceiling: string }>>({});
	let competitors = $state<Competitor[]>([]);
	let cDate = $state('');
	let cName = $state('');
	let cPrice = $state('');
	let message = $state('');
	let busy = $state(false);
	let loaded = $state(false);

	const groups = $derived(groupRuns(suggestions));
	const picked = $derived(groups.filter((g) => checked[g.key]));
	const pickedNights = $derived(picked.flatMap((g) => g.nights));

	const major = (n: number | null) => (n == null ? '' : String(n / (['VND', 'JPY', 'KRW', 'CLP', 'IDR'].includes(currency) ? 1 : 100)));

	async function load() {
		try {
			message = '';
			const [s, r, l, c] = await Promise.all([
				api.get<Suggestion[]>('/api/price-suggestions?days=30'),
				api.get<RoomType[]>('/api/room-types'),
				api.get<Limit[]>('/api/price-limits'),
				api.get<Competitor[]>(`/api/competitor-rates?from=${today}&to=${later}`)
			]);
			suggestions = s;
			checked = Object.fromEntries(groupRuns(s).map((g) => [g.key, true])); // every line starts checked
			roomTypes = r;
			limits = Object.fromEntries(r.map((rt) => [rt.id, { floor: major(l.find((x) => x.roomTypeId === rt.id)?.floor ?? null), ceiling: major(l.find((x) => x.roomTypeId === rt.id)?.ceiling ?? null) }]));
			competitors = c;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string) {
		message = '';
		busy = true;
		try {
			await f();
			await load();
			toasts.show(done);
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function apply() {
		message = '';
		busy = true;
		try {
			await api.post('/api/price-suggestions/apply', { changes: pickedNights.map((s) => ({ ratePlanId: s.ratePlanId, date: s.date, price: s.price })) });
			toasts.show(t('suggest.applied', { nights: t(pickedNights.length === 1 ? 'priceGrid.nights.one' : 'priceGrid.nights.many', { n: pickedNights.length }) }));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const columns = [
		{ id: 'nights', label: t('suggest.colNights'), value: (g: (typeof groups)[number]) => g.roomType, priority: 'main' as const },
		{ id: 'price', label: t('suggest.colPrice'), value: (g: (typeof groups)[number]) => t('suggest.change', { now: plainMoney(g.current, currency), next: plainMoney(g.price, currency) }), priority: 'status' as const, align: 'end' as const },
		{ id: 'why', label: t('suggest.colWhy'), value: (g: (typeof groups)[number]) => g.reasons.join(' '), priority: 'detail' as const }
	];

	const saveLimit = (rt: RoomType) => {
		const l = limits[rt.id];
		const floor = l.floor.trim() ? parseMoney(l.floor, currency) : null;
		const ceiling = l.ceiling.trim() ? parseMoney(l.ceiling, currency) : null;
		if ((l.floor.trim() && !floor) || (l.ceiling.trim() && !ceiling)) {
			message = t('pricing.badAmount');
			return;
		}
		return run(() => api.put('/api/price-limits', { roomTypeId: rt.id, floor, ceiling }), t('pricing.limitSaved', { name: rt.name }));
	};

	const addCompetitor = (event: SubmitEvent) => {
		event.preventDefault();
		const price = parseMoney(cPrice, currency);
		if (!price) {
			message = t('pricing.badAmount');
			return;
		}
		return run(async () => {
			await api.post('/api/competitor-rates', { rates: [{ date: cDate, name: cName, price }] });
			cPrice = '';
		}, t('pricing.competitorSaved'));
	};

	const removeCompetitor = (c: Competitor) => run(() => api.delete(`/api/competitor-rates/${c.id}`), t('pricing.competitorRemoved'));
</script>

<svelte:head><title>{t('pricing.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('pricing.title')} note={t('pricing.note')}>
	{#snippet primary()}
		{#if loaded && suggestions.length}<Button icon="check" disabled={busy || picked.length === 0} onclick={apply}>{t('suggest.apply', { n: picked.length })}</Button>{/if}
	{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('pricing.title')} onretry={load} />

{#if loaded}
	<Section title={t('pricing.suggestions')} note={t('suggest.guard')}>
		{#if groups.length === 0}
			<EmptyState title={t('suggest.emptyTitle')} text={t('suggest.none')}>
				{#snippet action()}<Button href="/prices/rates" variant="secondary">{t('suggest.emptyAction')}</Button>{/snippet}
			</EmptyState>
		{:else}
			<p class="effect" role="status">
				{picked.length === 0
					? t('suggest.effectNone')
					: t('suggest.effect', { checked: picked.length, total: groups.length, delta: suggestionEffect(pickedNights) === 0 ? t('priceGrid.effect.zero') : signedMoney(suggestionEffect(pickedNights), currency) })}
			</p>
			<div class="bar">
				<Button variant="quiet" onclick={() => (checked = Object.fromEntries(groups.map((g) => [g.key, true])))}>{t('suggest.checkAll')}</Button>
				<Button variant="quiet" onclick={() => (checked = {})}>{t('suggest.checkNone')}</Button>
			</div>
			<DataTable flush label={t('suggest.title')} rows={groups} {columns} rowKey={(g) => g.key}>
				{#snippet cell(g, column)}
					{#if column.id === 'nights'}
						<Checkbox
							label={g.nights.length === 1
								? t('suggest.rangeOne', { from: formatDay(g.from), roomType: g.roomType })
								: t('suggest.range', { from: formatDay(g.from), to: formatDay(g.to), roomType: g.roomType, count: g.nights.length })}
							bind:checked={checked[g.key]}
						/>
					{:else if column.id === 'why'}
						<ul class="reasons">
							{#each g.reasons as r (r)}<li>{r}</li>{/each}
						</ul>
						{#if g.held}
							<StatusBadge tone="warning">
								{t(g.held === 'max' ? 'suggest.heldMax' : 'suggest.heldMin', { limit: plainMoney(g.held === 'max' ? (g.nights[0].ceiling ?? g.price) : (g.nights[0].floor ?? g.price), currency) })}
							</StatusBadge>
						{/if}
					{:else}
						<strong>{column.value(g)}</strong>
					{/if}
				{/snippet}
			</DataTable>
		{/if}
	</Section>

	<Section title={t('pricing.limits')} note={t('pricing.limitsNote', { currency })}>
		{#each roomTypes as rt (rt.id)}
			<div class="limit">
				<strong>{rt.name}</strong>
				<FormGrid>
					<Field label={t('pricing.floor')} inputmode="decimal" bind:value={limits[rt.id].floor} />
					<Field label={t('pricing.ceiling')} inputmode="decimal" bind:value={limits[rt.id].ceiling} />
				</FormGrid>
				<div><Button variant="secondary" disabled={busy} onclick={() => saveLimit(rt)}>{t('common.save')}</Button></div>
			</div>
		{/each}
	</Section>

	<Section title={t('pricing.competitors')} note={t('pricing.competitorsNote')}>
		<form onsubmit={addCompetitor}>
			<FormGrid>
				<Field label={t('pricing.cDate')} type="date" bind:value={cDate} />
				<Field label={t('pricing.cName')} bind:value={cName} />
				<Field label={t('pricing.cPrice', { currency })} inputmode="decimal" bind:value={cPrice} />
			</FormGrid>
			<div class="row"><Button type="submit" disabled={busy}>{t('pricing.addCompetitor')}</Button></div>
		</form>
		{#if competitors.length}
			<ul class="rows">
				{#each competitors as c (c.id)}
					<li>
						<span>{c.date} · {c.name} · {formatMoney(c.price, currency)}</span>
						<Button variant="quiet" disabled={busy} onclick={() => removeCompetitor(c)}>{t('yield.remove')}</Button>
					</li>
				{/each}
			</ul>
		{/if}
	</Section>
{/if}

<style>
	p {
		margin: 0;
	}
	.effect {
		font: var(--font-body-strong);
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-md);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.reasons {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.limit {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.row {
		padding-block-start: var(--gap-related);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.rows li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-body);
	}
</style>
