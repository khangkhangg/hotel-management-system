<script lang="ts">
	import { formatDay } from '#lib/booking/dates.ts';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Section from '#lib/ui/Section.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Limit = { roomTypeId: string; floor: number | null; ceiling: number | null };
	type RoomType = { id: string; name: string };
	type Competitor = { id: string; date: string; name: string; price: number };

	const currency = $derived(session.currency);
	const iso = (d: Date) => d.toISOString().slice(0, 10);
	const today = session.today;
	const later = iso(new Date(Date.parse(today) + 30 * 86400000));

	let roomTypes = $state<RoomType[]>([]);
	let limits = $state<Record<string, { floor: string; ceiling: string }>>({});
	let competitors = $state<Competitor[]>([]);
	let cDate = $state(today);
	let cName = $state('');
	let cPrice = $state('');
	let message = $state('');
	let limitErr = $state<Record<string, string>>({});
	let busy = $state(false);
	let loaded = $state(false);

	const major = (n: number | null) => (n == null ? '' : String(n / (['VND', 'JPY', 'KRW', 'CLP', 'IDR'].includes(currency) ? 1 : 100)));

	async function load() {
		try {
			message = '';
			const [r, l, c] = await Promise.all([
				api.get<RoomType[]>('/api/room-types'),
				api.get<Limit[]>('/api/price-limits'),
				api.get<Competitor[]>(`/api/competitor-rates?from=${today}&to=${later}`)
			]);
			roomTypes = r;
			limits = Object.fromEntries(r.map((rt) => [rt.id, { floor: major(l.find((x) => x.roomTypeId === rt.id)?.floor ?? null), ceiling: major(l.find((x) => x.roomTypeId === rt.id)?.ceiling ?? null) }]));
			competitors = c;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		void load();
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

	const saveLimit = (rt: RoomType) => {
		const l = limits[rt.id];
		const floor = l.floor.trim() ? parseMoney(l.floor, currency) : null;
		const ceiling = l.ceiling.trim() ? parseMoney(l.ceiling, currency) : null;
		limitErr = {};
		if (floor !== null && ceiling !== null && floor >= ceiling) {
			limitErr = { [rt.id]: t('pricing.floorAboveCeiling') };
			return;
		}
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

<svelte:head><title>{t('pe.limitsTitle')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('pe.limitsTitle')} note={t('pe.limitsNote')}>
	{#snippet primary()}<Button href="/prices/suggestions" variant="secondary">{t('pe.backToSuggestions')}</Button>{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('pe.limitsTitle')} onretry={load} />

{#if loaded}
	<Section title={t('pricing.limits')} note={t('pricing.limitsNote', { currency })}>
		{#each roomTypes as rt (rt.id)}
			<div class="limit">
				<strong>{rt.name}</strong>
				<FormGrid>
					<Field label={t('pricing.floor')} inputmode="decimal" bind:value={limits[rt.id].floor} />
					<Field label={t('pricing.ceiling')} inputmode="decimal" bind:value={limits[rt.id].ceiling} error={limitErr[rt.id]} />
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
