<script lang="ts">
	import { formatDay } from '#lib/booking/dates.ts';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Section from '#lib/ui/Section.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Suggestion = { date: string; ratePlanId: string; ratePlanName: string; roomType: string; current: number; price: number; occupancy: number; competitor: number | null; reasons: string[] };
	type Limit = { roomTypeId: string; floor: number | null; ceiling: number | null };
	type RoomType = { id: string; name: string };
	type Competitor = { id: string; date: string; name: string; price: number };

	const currency = $derived(session.currency);
	const iso = (d: Date) => d.toISOString().slice(0, 10);
	const today = iso(new Date());
	const later = iso(new Date(Date.now() + 30 * 86400000));

	let suggestions = $state<Suggestion[]>([]);
	let picked = $state<Record<string, boolean>>({});
	const chosen = $derived(Object.values(picked).filter(Boolean).length);
	let roomTypes = $state<RoomType[]>([]);
	let limits = $state<Record<string, { floor: string; ceiling: string }>>({});
	let competitors = $state<Competitor[]>([]);
	let cDate = $state('');
	let cName = $state('');
	let cPrice = $state('');
	let message = $state('');
	let busy = $state(false);
	let loaded = $state(false);

	const key = (s: Suggestion) => `${s.ratePlanId}|${s.date}`;

	// Nights next to each other that get the same change are one line, so a quiet month reads as a few lines and not sixty.
	type Group = { key: string; roomType: string; from: string; to: string; nights: Suggestion[]; current: number; price: number; reasons: string[] };
	const nextDay = (d: string) => new Date(Date.parse(`${d}T00:00:00Z`) + 86400000).toISOString().slice(0, 10);
	const groupOf = (list: Suggestion[]): Group[] => {
		const out: Group[] = [];
		const sorted = [...list].sort((a, b) => (a.ratePlanId === b.ratePlanId ? a.date.localeCompare(b.date) : a.ratePlanId.localeCompare(b.ratePlanId)));
		for (const s of sorted) {
			const last = out[out.length - 1];
			const same = last && last.nights[0].ratePlanId === s.ratePlanId && last.current === s.current && last.price === s.price && last.reasons.join() === s.reasons.join() && nextDay(last.to) === s.date;
			if (same) {
				last.to = s.date;
				last.nights.push(s);
			} else out.push({ key: key(s), roomType: s.roomType, from: s.date, to: s.date, nights: [s], current: s.current, price: s.price, reasons: s.reasons });
		}
		return out.sort((a, b) => a.from.localeCompare(b.from) || a.roomType.localeCompare(b.roomType));
	};
	const groups = $derived(groupOf(suggestions));
	const major = (n: number | null) => (n === null ? '' : String(n / (['VND', 'JPY', 'KRW', 'CLP', 'IDR'].includes(currency) ? 1 : 100)));

	async function load() {
		try {
			const [s, r, l, c] = await Promise.all([
				api.get<Suggestion[]>('/api/price-suggestions?days=30'),
				api.get<RoomType[]>('/api/room-types'),
				api.get<Limit[]>('/api/price-limits'),
				api.get<Competitor[]>(`/api/competitor-rates?from=${today}&to=${later}`)
			]);
			suggestions = s;
			picked = Object.fromEntries(groupOf(s).map((g) => [g.key, true])); // every line starts checked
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

	const columns = [
		{ id: 'nights', label: t('pricing.colNights'), value: (g: Group) => g.roomType, priority: 'main' as const },
		{ id: 'price', label: t('pricing.colPrice'), value: (g: Group) => `${formatMoney(g.current, currency)} → ${formatMoney(g.price, currency)}`, priority: 'status' as const, align: 'end' as const },
		{ id: 'why', label: t('pricing.colWhy'), value: (g: Group) => g.reasons.join(' '), priority: 'detail' as const }
	];
	const apply = () =>
		run(
			() => api.post('/api/price-suggestions/apply', { changes: groups.filter((g) => picked[g.key]).flatMap((g) => g.nights.map((s) => ({ ratePlanId: s.ratePlanId, date: s.date, price: s.price }))) }),
			t('pricing.applied')
		);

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
	{#snippet primary()}{#if loaded && suggestions.length}<Button disabled={busy || !chosen} onclick={apply}>{t('pricing.apply')}{chosen ? ` (${chosen})` : ''}</Button>{/if}{/snippet}
</PageHeader>
{#if message}<p class="notice danger" role="alert">{message}</p>{/if}

{#if loaded}
	<Section title={t('pricing.suggestions')}>
		{#if suggestions.length === 0}
			<p class="muted">{t('pricing.noSuggestions')}</p>
		{:else}
			<DataTable flush label={t('pricing.suggestions')} rows={groups} {columns} rowKey={(g) => g.key}>
				{#snippet cell(g, column)}
					{#if column.id === 'nights'}
						<Checkbox label={g.from === g.to ? `${formatDay(g.from)} · ${g.roomType}` : t('pricing.range', { from: formatDay(g.from), to: formatDay(g.to), roomType: g.roomType, count: g.nights.length })} bind:checked={picked[g.key]} />
					{:else if column.id === 'price'}
						<strong>{column.value(g)}</strong>
					{:else}
						<ul class="reasons">
							{#each g.reasons as r (r)}<li>{r}</li>{/each}
						</ul>
					{/if}
				{/snippet}
			</DataTable>
			<p class="muted">{t('pricing.applyNote')}</p>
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
	.muted {
		color: var(--color-text-muted);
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
