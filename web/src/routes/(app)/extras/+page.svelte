<script lang="ts">
	import { sourceName } from '#lib/booking/stayText.ts';
	import { api, errorText } from '#lib/api.ts';
	import { amountExample, formatMoney, currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t, locale } from '#lib/i18n.ts';
	import type { Dish, Offer, OfferPlan, Package } from '#lib/meals/dishes.ts';
	import OfferEditor from '#lib/meals/OfferEditor.svelte';
	import PackageEditor from '#lib/meals/PackageEditor.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Price = { channelId: string; channelName: string; price: number | null; sold: boolean };
	type Extra = { id: string; name: string; kind: string; unit: string; price: number; active: boolean; needsArranging?: boolean; mealSlot?: string; mealDishId?: string | null; cost?: number; costSet?: boolean; marginPct?: number; prices: Price[] };
	type Channel = { id: string; name: string; commissionBp: number };
	type Item = { extraId: string; quantity: number };
	type Pkg = { id: string; name: string; channelId: string | null; channelName: string; nights: number; roomPrice: number; guestPrice: number; active: boolean; items: Item[]; effect?: { commission: number; cost: number; kept: number; without: number } };
	type Source = { source: string; stays: number; staysWithExtras: number; ratePct: number };
	type Overview = {
		from: string; to: string; revenue: number; kept: number | null; keptPct: number | null; sharePct: number; lastYearRevenue: number;
		extras: { id: string; sold: number; revenue: number; marginPct: number }[]; sources: Source[];
		suggestions: { extraName: string; source: string; ratePct: number; bestSource: string; bestRatePct: number }[];
	};

	const kinds = ['service', 'tour', 'product'];
	const units = ['each', 'per_night', 'per_person', 'per_person_night', 'per_month'];
	const pageSize = 25;
	const currency = $derived(session.currency);
	const manager = $derived(session.role === 'owner' || session.role === 'manager');

	let extras = $state<Extra[]>([]);
	let packages = $state<Pkg[]>([]);
	let channels = $state<Channel[]>([]);
	let ov = $state<Overview | null>(null);
	let loaded = $state(false);
	let message = $state('');
	let q = $state('');
	let page = $state(0);

	// Packages with dishes, and the full page editor that sells them.
	let tab = $state('extras');
	let mealPackages = $state<Package[]>([]);
	let dishes = $state<Dish[]>([]);
	let editor = $state<{ pkg: Package | null } | null>(null);
	function closeEditor(reload: boolean) {
		editor = null;
		if (reload) load();
	}

	let offers = $state<Offer[]>([]);
	let offerPlans = $state<OfferPlan[]>([]);
	let offerEditor = $state<{ offer: Offer | null } | null>(null);
	function closeOffer(reload: boolean) {
		offerEditor = null;
		if (reload) load();
	}

	async function load() {
		const offerList = api.get<{ offers: Offer[]; plans: OfferPlan[] }>('/api/meals/offers');
		try {
			message = '';
			[extras, packages, mealPackages] = await Promise.all([api.get<Extra[]>('/api/extras?all=1'), api.get<Pkg[]>('/api/extras/packages'), api.get<Package[]>('/api/meals/packages')]);
			({ offers, plans: offerPlans } = await offerList);
			if (manager) {
				let menu;
				[ov, channels, menu] = await Promise.all([api.get<Overview>('/api/extras/overview'), api.get<Channel[]>('/api/sales-channels'), api.get<{ dishes: Dish[] }>('/api/meals/dishes')]);
				dishes = menu.dishes ?? [];
			}
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	const short = (n: number) => formatMoney(n, currency);
	const day = (iso: string) => new Date(iso + 'T00:00:00Z').toLocaleDateString(locale, { day: 'numeric', month: 'short', timeZone: 'UTC' });

	const summary = $derived.by(() => {
		if (!ov?.revenue) return ''; // nothing sold: a row of zeros says nothing
		const diff = ov.revenue - ov.lastYearRevenue;
		const base = { from: day(ov.from), to: day(ov.to), revenue: short(ov.revenue), share: ov.sharePct, kept: short(ov.kept ?? 0), keptPct: ov.keptPct ?? 0, currency };
		const unknown = ov.kept === null ? 'Unknown' : ''; // picks the wording that gives no kept figure
		if (!ov.lastYearRevenue) return t(`extras.sumNoLast${unknown}`, base);
		const pct = Math.round((Math.abs(diff) * 100) / ov.lastYearRevenue);
		const change = diff === 0 ? t('extras.same') : t(diff > 0 ? 'extras.up' : 'extras.down', { amount: short(Math.abs(diff)), pct });
		return t(`extras.sum${unknown}`, { ...base, change });
	});
	const focus = $derived(ov?.suggestions[0] ?? null);

	const sold = $derived(new Map((ov?.extras ?? []).map((x) => [x.id, x])));
	const shown = $derived(extras.filter((x) => x.name.toLowerCase().includes(q.trim().toLowerCase())));
	const rows = $derived(shown.slice(page * pageSize, (page + 1) * pageSize));

	function others(x: Extra): string {
		return x.prices
			.map((p) => (p.sold ? (p.price === null ? '' : `${p.channelName} ${short(p.price)}`) : t('extras.notOn', { name: p.channelName })))
			.filter(Boolean)
			.join(', ');
	}

	type Col = { id: string; label: string; value: (x: Extra) => string; priority: 'main' | 'status' | 'detail' | 'extra'; align?: 'end'; hideLabel?: boolean };
	const columns = $derived<Col[]>([
		{ id: 'name', label: t('extras.col.extra'), value: (x) => x.name, priority: 'main' },
		{ id: 'price', label: t('extras.col.base'), value: (x) => short(x.price), priority: 'status', align: 'end' },
		{ id: 'other', label: t('extras.col.other'), value: (x) => others(x) || (x.active ? '' : t('extras.off')), priority: 'detail' },
		...(manager
			? ([
					{ id: 'cost', label: t('extras.col.cost'), value: (x) => (x.cost || x.costSet ? short(x.cost ?? 0) : t('extras.costNotSet')), priority: 'extra', align: 'end' },
					{ id: 'margin', label: t('extras.col.margin'), value: (x) => (x.cost || x.costSet ? `${x.marginPct ?? 0}%` : ''), priority: 'extra', align: 'end' },
					{ id: 'sold', label: t('extras.col.sold'), value: (x) => String(sold.get(x.id)?.sold ?? 0), priority: 'extra', align: 'end' },
					{ id: 'revenue', label: t('extras.col.revenue'), value: (x) => short(sold.get(x.id)?.revenue ?? 0), priority: 'extra', align: 'end' },
					{ id: 'actions', label: t('extras.col.actions'), value: () => '', priority: 'detail', align: 'end', hideLabel: true }
				] as Col[])
			: [])
	]);

	// The extra panel: one for adding, the same one for editing.
	let panel = $state(false);
	let editing = $state<Extra | null>(null);
	let name = $state('');
	let kind = $state('service');
	let arranged = $state(false);
	let mealSlot = $state('');
	let mealDish = $state('');
	const mealSlots = ['breakfast', 'lunch', 'dinner'];
	let unit = $state('each');
	let price = $state('');
	let cost = $state('');
	let rowsBy = $state<Record<string, { price: string; notSold: boolean }>>({});
	let saving = $state(false);

	function openExtra(x: Extra | null) {
		editing = x;
		message = '';
		name = x?.name ?? '';
		kind = x?.kind ?? 'service';
		arranged = x?.needsArranging ?? false;
		mealSlot = x?.mealSlot ?? '';
		mealDish = x?.mealDishId ?? '';
		unit = x?.unit ?? 'each';
		price = x ? groupedAmount(x.price, currency) : '';
		cost = x?.cost || x?.costSet ? groupedAmount(x.cost ?? 0, currency) : '';
		rowsBy = Object.fromEntries(channels.map((c) => {
			const p = x?.prices.find((r) => r.channelId === c.id);
			return [c.id, { price: p?.price ? groupedAmount(p.price, currency) : '', notSold: p ? !p.sold : false }];
		}));
		panel = true;
	}

	const cents = $derived(parseMoney(price, currency));
	// parseMoney reads only amounts above zero, and a cost of 0 is a real cost
	const costCents = $derived(/^\s*(0+([.,]0*)?)?\s*$/.test(cost) ? 0 : parseMoney(cost, currency));
	const costSet = $derived(cost.trim() !== '');
	const marginPct = $derived(cents && costSet && costCents !== null ? Math.round(((cents - costCents) * 100) / cents) : null);
	const hiddenFrom = $derived(channels.filter((c) => rowsBy[c.id]?.notSold).map((c) => c.name));
	const canSave = $derived(!saving && (!mealSlot || !!mealDish) && cents !== null && costCents !== null && (editing !== null || name.trim() !== ''));

	// zero and negatives are numbers, so only other text is told how to write one
	const badPrice = (text: string) => (/^\s*(-[\d.,\s]*|0+([.,]0*)?)\s*$/.test(text) ? t('extras.badPrice') : t('panel.badAmount', { example: amountExample(currency) }));

	async function saveExtra(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		if (cents === null || costCents === null) {
			message = t('extras.badPrice');
			return;
		}
		const channelPrices = channels.map((c) => {
			const r = rowsBy[c.id] ?? { price: '', notSold: false };
			return { channelId: c.id, price: r.price.trim() === '' ? null : parseMoney(r.price, currency), sold: !r.notSold };
		});
		const bad = channelPrices.find((c) => c.price === null && rowsBy[c.channelId]?.price.trim());
		if (bad) {
			message = badPrice(rowsBy[bad.channelId].price);
			return;
		}
		saving = true;
		try {
			if (editing) await api.patch(`/api/extras/${editing.id}`, { price: cents, cost: costCents, costSet, channelPrices, needsArranging: arranged, mealSlot, mealDishId: mealSlot ? mealDish : '' });
			else await api.post('/api/extras', { name: name.trim(), kind, unit, price: cents, cost: costCents, costSet, channelPrices, needsArranging: arranged, mealSlot, mealDishId: mealSlot ? mealDish : null });
			panel = false;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	async function toggle(x: { id: string; active: boolean }) {
		message = '';
		try {
			await api.patch(`/api/extras/${x.id}`, { active: !x.active });
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	// The package panel.
	let pkgPanel = $state(false);
	let pkg = $state<Pkg | null>(null);
	let pName = $state('');
	let pChannel = $state('');
	let pNights = $state('2');
	let pRoom = $state('');
	let pGuest = $state('');
	let pItems = $state<Record<string, { on: boolean; qty: string }>>({});

	function openPackage(p: Pkg | null) {
		pkg = p;
		message = '';
		pName = p?.name ?? '';
		pChannel = p?.channelId ?? '';
		pNights = String(p?.nights ?? 2);
		pRoom = p ? groupedAmount(p.roomPrice, currency) : '';
		pGuest = p ? groupedAmount(p.guestPrice, currency) : '';
		pItems = Object.fromEntries(extras.filter((x) => x.active).map((x) => {
			const it = p?.items.find((i) => i.extraId === x.id);
			return [x.id, { on: !!it, qty: String(it?.quantity ?? 1) }];
		}));
		pkgPanel = true;
	}
	const roomCents = $derived(parseMoney(pRoom, currency));
	const guestCents = $derived(parseMoney(pGuest, currency));
	const chosen = $derived(extras.filter((x) => pItems[x.id]?.on).map((x) => ({ x, qty: Math.max(1, Math.floor(Number(pItems[x.id].qty)) || 1) })));
	const pCost = $derived(chosen.reduce((s, c) => s + (c.x.cost ?? 0) * c.qty, 0));
	const pBp = $derived(channels.find((c) => c.id === pChannel)?.commissionBp ?? 0);
	const pCommission = $derived(guestCents ? Math.round((guestCents * pBp) / 10000) : 0);
	const pValid = $derived(pName.trim() !== '' && guestCents !== null && roomCents !== null && guestCents >= roomCents && chosen.length > 0 && Number(pNights) >= 1);

	async function savePackage(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		if (!pValid) {
			message = t('extras.packageBad');
			return;
		}
		saving = true;
		const body = { name: pName.trim(), channelId: pChannel || null, nights: Number(pNights), roomPrice: roomCents, guestPrice: guestCents, items: chosen.map((c) => ({ extraId: c.x.id, quantity: c.qty })) };
		try {
			if (pkg) await api.patch(`/api/extras/packages/${pkg.id}`, body);
			else await api.post('/api/extras/packages', body);
			pkgPanel = false;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	type PCol = { id: string; label: string; value: (p: Pkg) => string; priority: 'main' | 'status' | 'detail' | 'extra'; align?: 'end'; hideLabel?: boolean };
	const pcols = $derived<PCol[]>([
		{ id: 'name', label: t('extras.col.package'), value: (p) => p.name, priority: 'main' },
		{ id: 'guest', label: t('extras.col.guestSees'), value: (p) => short(p.guestPrice), priority: 'status', align: 'end' },
		{ id: 'keep', label: t('extras.col.keep'), value: (p) => (p.effect ? short(p.effect.kept) : ''), priority: 'detail', align: 'end' },
		{ id: 'without', label: t('extras.col.without'), value: (p) => (p.effect ? t('extras.withoutLine') + ' ' + short(p.effect.without) : ''), priority: 'extra', align: 'end' },
		{ id: 'open', label: t('extras.open'), value: () => '', priority: 'detail', align: 'end', hideLabel: true }
	]);

	type MCol = { id: string; label: string; value: (p: Package) => string; priority: 'main' | 'status' | 'detail' | 'extra'; align?: 'end'; hideLabel?: boolean };
	const mcols = $derived<MCol[]>([
		{ id: 'name', label: t('extras.col.package'), value: (p) => p.name, priority: 'main' },
		{ id: 'category', label: t('meals.package.category'), value: (p) => t(`meals.category.${p.category}`) + (p.active ? '' : `, ${t('extras.off')}`), priority: 'detail' },
		{ id: 'price', label: t('meals.package.price'), value: (p) => t(`meals.priceLine.${p.priceModel}`, { price: short(p.price) }), priority: 'status', align: 'end' },
		...(manager
			? ([
					{ id: 'cost', label: t('extras.col.cost'), value: (p) => (p.cost === undefined ? t('meals.dish.noPrice') : short(p.cost)), priority: 'extra', align: 'end' },
					{ id: 'margin', label: t('extras.col.margin'), value: (p) => (p.marginPct === undefined ? '' : `${p.marginPct}%`), priority: 'extra', align: 'end' },
					{ id: 'actions', label: t('extras.col.actions'), value: () => '', priority: 'detail', align: 'end', hideLabel: true }
				] as MCol[])
			: [])
	]);

	type OCol = { id: string; label: string; value: (o: Offer) => string; priority: 'main' | 'status' | 'detail' | 'extra'; align?: 'end' };
	const planNames = (o: Offer) => {
		const mine = offerPlans.filter((p) => o.ratePlanIds.includes(p.id));
		return `${[...new Set(mine.map((p) => p.name))].join(', ')} · ${mine.map((p) => p.roomType).join(', ')}`;
	};
	const ocols = $derived<OCol[]>([
		{ id: 'name', label: t('meals.offer.col.name'), value: (o) => o.name, priority: 'main' },
		{ id: 'plan', label: t('meals.offer.col.plan'), value: (o) => planNames(o) + (o.onSale ? '' : `, ${t('extras.off')}`), priority: 'detail' },
		{ id: 'added', label: t('meals.offer.col.added'), value: (o) => t(`meals.offer.priceLine.${o.priceModel}`, { price: short(o.addedPrice) }), priority: 'status', align: 'end' },
		...(manager ? ([{ id: 'margin', label: t('meals.offer.col.margin'), value: (o) => (o.margin === undefined ? t('meals.dish.noPrice') : `${o.marginPct}% ${short(o.margin)}`), priority: 'extra', align: 'end' }] as OCol[]) : [])
	]);
</script>

<svelte:head><title>{t('extras.title')} · {t('app.name')}</title></svelte:head>

{#if offerEditor}
<OfferEditor offer={offerEditor.offer} plans={offerPlans} packages={mealPackages} onclose={() => closeOffer(false)} onsaved={() => closeOffer(true)} />
{:else if editor}
<PackageEditor pkg={editor.pkg} {dishes} onclose={() => closeEditor(false)} onsaved={() => closeEditor(true)} />
{:else}
<PageHeader title={t('extras.title')} note={summary || t('extras.note')}>
	{#snippet primary()}{#if manager && tab === 'extras'}<Button icon="plus" disabled={!loaded} onclick={() => openExtra(null)}>{t('extras.add')}</Button>{/if}{/snippet}
</PageHeader>

<Segmented options={[{ id: 'extras', label: t('meals.package.tab') }, { id: 'offers', label: t('extras.tab.offers') }, { id: 'sellers', label: t('extras.tab.sellers') }]} bind:value={tab} />

<LoadState {loaded} {message} what={t('extras.title')} onretry={load} />

{#if loaded && tab === 'offers'}
<div class="flat">
	<Section title={t('meals.offer.listTitle', { n: offers.length })}>
		{#snippet actions()}{#if manager}<Button variant="secondary" icon="plus" onclick={() => (offerEditor = { offer: null })}>{t('meals.offer.new')}</Button>{/if}{/snippet}
		{#snippet children()}
			<DataTable flush label={t('extras.tab.offers')} rows={offers} columns={ocols} rowKey={(o) => o.id} onopen={manager ? (o) => (offerEditor = { offer: o }) : undefined}>
				{#snippet empty()}<EmptyState title={t('extras.offers.empty')} text={t('extras.offers.emptyText')} />{/snippet}
			</DataTable>
			{#if manager && offers.length}<p>{t('meals.offer.marginNote')}</p>{/if}
		{/snippet}
	</Section>
</div>
{:else if loaded && tab === 'extras'}

	{#if focus}
		<div class="focus" role="status">
			<p>{t('extras.focus', { low: sourceName(focus.source), lowPct: focus.ratePct, best: sourceName(focus.bestSource), bestPct: focus.bestRatePct })}</p>
		</div>
	{/if}

<div class="flat">
	<Section title={t('extras.listTitle', { n: shown.length })}>
		{#snippet actions()}<SearchBox landmark={t('extras.search')} label={t('extras.search')} bind:value={q} onsearch={() => (page = 0)} />{/snippet}
		{#snippet children()}
			<DataTable flush label={t('extras.title')} {rows} {columns} rowKey={(x) => x.id} onopen={manager ? openExtra : undefined}>
				{#snippet cell(x, column)}
					{#if column.id === 'actions'}
						<MoreMenu label={t('extras.col.actions')} items={[{ label: x.active ? t('extras.switchOff') : t('extras.switchOn'), onclick: () => toggle(x) }]} />
					{:else}
						{column.value(x)}
					{/if}
				{/snippet}
				{#snippet empty()}
					{#if q.trim()}
						<EmptyState title={t('extras.noMatch', { q })} text="">
							{#snippet action()}<Button onclick={() => (q = '')}>{t('extras.noMatchAction')}</Button>{/snippet}
						</EmptyState>
					{:else}
						<EmptyState title={t('extras.empty')} text={t('extras.emptyText') + ' ' + t('extras.emptyHint')}>
							{#snippet action()}{#if manager}<Button variant="secondary" onclick={() => openExtra(null)}>{t('extras.emptyAction')}</Button>{/if}{/snippet}
						</EmptyState>
					{/if}
				{/snippet}
			</DataTable>
			{#if shown.length > pageSize}
				<nav class="pager" aria-label={t('extras.title')}>
					<span>{t('extras.range', { from: page * pageSize + 1, to: Math.min((page + 1) * pageSize, shown.length), n: shown.length })}</span>
					<Button variant="secondary" disabled={page === 0} onclick={() => page--}>{t('extras.prev')}</Button>
					<Button variant="secondary" disabled={(page + 1) * pageSize >= shown.length} onclick={() => page++}>{t('extras.next')}</Button>
				</nav>
			{/if}
		{/snippet}
	</Section>
</div>
<div class="flat">
	<Section title={t('meals.package.listTitle', { n: mealPackages.length })}>
		{#snippet actions()}{#if manager}<Button variant="secondary" icon="plus" onclick={() => (editor = { pkg: null })}>{t('meals.package.new')}</Button>{/if}{/snippet}
		{#snippet children()}
			<DataTable flush label={t('meals.package.list')} rows={mealPackages} columns={mcols} rowKey={(p) => p.id} onopen={manager ? (p) => (editor = { pkg: p }) : undefined}>
				{#snippet cell(p, column)}
					{#if column.id === 'actions'}
						<MoreMenu label={t('extras.col.actions')} items={[{ label: p.active ? t('extras.switchOff') : t('extras.switchOn'), onclick: () => toggle(p) }]} />
					{:else}
						{column.value(p)}
					{/if}
				{/snippet}
				{#snippet empty()}<EmptyState title={t('meals.package.empty')} text={t('meals.package.emptyText')} />{/snippet}
			</DataTable>
		{/snippet}
	</Section>
</div>

{:else if loaded}
	{#if packages.length || manager}
		<Section title={t('extras.packagesTitle', { n: packages.length })}>
			{#snippet actions()}{#if manager}<Button variant="secondary" icon="plus" onclick={() => openPackage(null)}>{t('extras.packageNew')}</Button>{/if}{/snippet}
			{#snippet children()}
				{#if packages.length}
					<DataTable flush label={t('extras.packagesTitle', { n: packages.length })} rows={packages} columns={pcols} rowKey={(p) => p.id} onopen={manager ? openPackage : undefined}>
						{#snippet cell(p, column)}
							{#if column.id === 'open'}
								{#if manager}<Button variant="quiet" onclick={() => openPackage(p)}>{t('extras.open')}</Button>{/if}
							{:else}
								{column.value(p)}
							{/if}
						{/snippet}
					</DataTable>
				{/if}
			{/snippet}
		</Section>
	{:else}
		<EmptyState title={t('extras.sellers.empty')} text="" />
	{/if}
{/if}
{/if}

<SidePanel title={editing ? t('extras.editTitle', { name: editing.name }) : t('extras.addTitle')} bind:open={panel} dirty={name.trim() !== '' || price.trim() !== ''}>
	{#if panel}<form id="extra-form" class="stack" onsubmit={saveExtra}>
		{#if !editing}
			<Field label={t('extras.name')} bind:value={name} maxlength={100} />
			<Select label={t('extras.kind')} options={kinds.map((k) => ({ id: k, label: t(`extras.kind.${k}`) }))} bind:value={kind} />
			<Select label={t('extras.unit')} options={units.map((u) => ({ id: u, label: t(`extras.unit.${u}`) }))} bind:value={unit} />
		{/if}
		<Field label={t('extras.price')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={price} error={price.trim() && cents === null ? badPrice(price) : undefined} />
		<Field label={t('extras.cost')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={cost} error={costCents === null ? (/^\s*-/.test(cost) ? t('extras.badCost') : badPrice(cost)) : undefined} />
		<Checkbox label={t('extras.arranged')} bind:checked={arranged} describedby="arranged-hint" />
			<small id="arranged-hint" class="muted">{t('extras.arrangedHint')}</small>
			{#if dishes.length}
				<Select label={t('extras.mealSlot')} options={[{ id: '', label: t('extras.mealSlotNone') }, ...mealSlots.map((k) => ({ id: k, label: t(`meals.slot.${k}`) }))]} bind:value={mealSlot} />
				{#if mealSlot}<Select label={t('extras.mealDish')} options={dishes.map((d) => ({ id: d.id, label: d.name }))} bind:value={mealDish} />{/if}
			{/if}
			{#if marginPct !== null}<p class="muted">{t('extras.margin', { pct: marginPct })}</p>{:else if cents}<p class="muted">{t('extras.marginNone')}</p>{/if}
		{#if channels.length}
			<h3>{t('extras.sectionSellers')}</h3>
			<p class="muted">{t('extras.sellersNote')}</p>
			{#each channels as c (c.id)}
				<div class="seller">
					<Field label={c.name} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} placeholder={cents ? price : undefined} bind:value={rowsBy[c.id].price} />
					<Checkbox label={t('extras.notSoldHere')} bind:checked={rowsBy[c.id].notSold} />
				</div>
			{/each}
		{/if}
		<h3>{t('extras.effect')}</h3>
		<p class="muted">{t('extras.effectFolio')}{#if hiddenFrom.length} {t('extras.effectHidden', { names: hiddenFrom.join(', ') })}{/if}</p>
		{#if message}<p class="error" role="alert">{message}</p>{/if}
	</form>{/if}
	{#snippet actions()}
		{#if !editing && (!name.trim() || !price.trim())}<small>{t('extras.hint')}</small>{:else if !editing && mealSlot && !mealDish}<small>{t('meals.package.chooseDish')}</small>{/if}
		<Button variant="quiet" onclick={() => (panel = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="extra-form" disabled={!canSave}>{editing ? t('extras.save', { name: editing.name }) : t('extras.add')}</Button>
	{/snippet}
</SidePanel>

<SidePanel wide title={pkg ? pkg.name : t('extras.packageNew')} bind:open={pkgPanel} dirty={pName.trim() !== ''}>
	{#if pkgPanel}<form id="package-form" class="stack" onsubmit={savePackage}>
		<Field label={t('extras.packageName')} bind:value={pName} />
		<Select label={t('extras.packageSeller')} options={[{ id: '', label: t('extras.packageNone') }, ...channels.map((c) => ({ id: c.id, label: c.name }))]} bind:value={pChannel} />
		<div class="two">
			<Field label={t('extras.nights')} inputmode="numeric" bind:value={pNights} />
			<Field label={t('extras.roomPrice')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={pRoom} />
		</div>
		<h3>{t('extras.included')}</h3>
		{#each extras.filter((x) => x.active) as x (x.id)}
			<div class="seller">
				<Checkbox label={x.name} bind:checked={pItems[x.id].on} />
				{#if pItems[x.id].on}<Field label={t('extras.qty', { name: x.name })} inputmode="numeric" bind:value={pItems[x.id].qty} />{/if}
			</div>
		{/each}
		<Field label={t('extras.guestPrice')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={pGuest} />
		<h3>{t('extras.effect')}</h3>
		<dl class="facts">
			<dt>{t('extras.commission', { pct: pBp / 100 })}</dt><dd>{short(pCommission)}</dd>
			<dt>{t('extras.costs')}</dt><dd>{short(pCost)}</dd>
			<dt>{t('extras.keepLine')}</dt><dd>{guestCents ? short(guestCents - pCommission - pCost) : ''}</dd>
			{#if pkg?.effect}<dt>{t('extras.withoutLine')}</dt><dd>{short(pkg.effect.without)}</dd>{/if}
		</dl>
		{#if message}<p class="error" role="alert">{message}</p>{/if}
	</form>{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (pkgPanel = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="package-form" disabled={saving || !pValid}>{t('extras.packageSave')}</Button>
	{/snippet}
</SidePanel>

<style>
	h3,
	p,
	dl,
	dd {
		margin: 0;
	}
	h3 {
		font: var(--font-heading);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.error {
		color: var(--color-status-danger-fg);
	}
	.focus {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface-muted);
	}
	.pager {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--gap-related);
		padding-block-start: var(--space-2);
		color: var(--color-text-muted);
	}
	.seller {
		display: grid;
		grid-template-columns: 1fr;
		gap: var(--gap-tight);
	}
	.two {
		display: grid;
		gap: var(--gap-related);
	}
	@media (min-width: 640px) {
		.two {
			grid-template-columns: 1fr 1fr;
		}
	}
	.facts {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-tight) var(--gap-related);
	}
	dd {
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	/* a list or empty state inside a card draws no second box */
	/* rows start on the same line as the card heading */
	.flat :global(tbody tr) { padding-inline: 0; }
	/* only the outer edges, so two columns never touch */
	.flat :global(th:first-child), .flat :global(td:first-child) { padding-inline-start: 0; }
	.flat :global(th:last-child), .flat :global(td:last-child) { padding-inline-end: 0; }
	.flat :global(.empty .empty) {
		padding: 0;
		border: 0;
	}
</style>
