<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { daysOf, maskOf, signed, statusTone } from '#lib/pricing/promoYield.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import HoverCard from '#lib/ui/HoverCard.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Code = {
		id: string; code: string; kind: string; value: number; minNights: number; arriveFrom: string; arriveTo: string;
		maxUses: number | null; used: number; active: boolean; audience: string; channelId: string | null; weekdays: number;
		startsOn: string; expiresOn: string; monthlyCap: number | null; returnOnCancel: boolean; status: string;
		extraNights?: number; gain?: number;
	};
	type Preview = { discountGiven: number; extraLow: number; extraLikely: number; extraHigh: number; gain: number; worstCase: number; guests: number; quietShare: number };
	type Suggestion = { kind: string; code: string; codeId: string | null; used: number; extraNights: number; gain: number; draft: Code | null; preview: Preview | null };
	type Board = { codes: Code[]; suggestions: Suggestion[]; pastGuests: number };
	type Seller = { id: string; name: string };

	const currency = $derived(session.currency);
	const money = (n: number) => formatMoney(n, currency);
	const sign = (n: number) => signed(n, money);

	let board = $state<Board>({ codes: [], suggestions: [], pastGuests: 0 });
	let sellers = $state<Seller[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let query = $state('');
	let status = $state('all');

	let panel = $state(false);
	let editing = $state<Code | null>(null);
	let pausing = $state<Code | null>(null); // the panel in its pause form
	let errors = $state<Record<string, string>>({});
	let name = $state('');
	let kind = $state('percent');
	let value = $state('10');
	let arriveFrom = $state('');
	let arriveTo = $state('');
	let days = $state<boolean[]>(daysOf(0));
	let audience = $state('anyone');
	let channelId = $state('');
	let monthlyCap = $state('');
	let maxUses = $state('');
	let startsOn = $state('');
	let expiresOn = $state('');
	let active = $state(true);
	let keep = $state(false); // keep the use when a booking is cancelled
	let preview = $state<Preview | null>(null);
	let sending = $state<Code | null>(null);
	let removing = $state<Code | null>(null);

	async function load() {
		try {
			message = '';
			[board, sellers] = await Promise.all([api.get<Board>('/api/promo-codes/board'), api.get<Seller[]>('/api/sales-channels').catch(() => [])]);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string, undo?: () => void) {
		message = '';
		busy = true;
		try {
			await f();
			await load();
			toasts.show(done, undo ? { undo: { label: t('promo.b.sendTo', { n: board.pastGuests }), run: undo } } : {});
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const days7 = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];
	const dirty = $derived(name.trim() !== (editing?.code ?? '') || value !== (editing ? String(editing.value) : '10') || arriveFrom !== (editing?.arriveFrom ?? ''));

	function reset() {
		editing = pausing = null;
		name = arriveFrom = arriveTo = monthlyCap = maxUses = startsOn = expiresOn = channelId = '';
		kind = 'percent';
		value = '10';
		days = daysOf(0);
		audience = 'anyone';
		keep = false;
		active = true;
		errors = {};
		preview = null;
	}

	function fill(c: Code) {
		reset();
		editing = c;
		name = c.code;
		kind = c.kind;
		value = c.kind === 'percent' ? String(c.value) : groupedAmount(c.value, currency);
		arriveFrom = c.arriveFrom;
		arriveTo = c.arriveTo;
		days = daysOf(c.weekdays);
		audience = c.audience;
		channelId = c.channelId ?? '';
		monthlyCap = c.monthlyCap?.toString() ?? '';
		maxUses = c.maxUses?.toString() ?? '';
		startsOn = c.startsOn;
		expiresOn = c.expiresOn;
		keep = !c.returnOnCancel;
		active = c.active;
	}

	const open = (c: Code | null) => {
		if (c) fill(c);
		else reset();
		panel = true;
	};

	const review = (s: Suggestion) => {
		if (s.kind === 'pause') {
			const c = board.codes.find((x) => x.id === s.codeId);
			if (c) {
				fill(c);
				pausing = c;
				panel = true;
			}
		} else if (s.draft) {
			reset();
			name = s.draft.code;
			kind = s.draft.kind;
			value = String(s.draft.value);
			arriveFrom = s.draft.arriveFrom;
			arriveTo = s.draft.arriveTo;
			days = daysOf(s.draft.weekdays);
			panel = true;
		}
	};

	const amount = () => (kind === 'percent' ? Number(value) : parseMoney(value, currency));
	const body = (on = active) => ({
		code: name.trim(), kind, value: amount(), minNights: editing?.minNights ?? 1, arriveFrom, arriveTo, maxUses: maxUses === '' ? null : Number(maxUses),
		active: on, audience, channelId: audience === 'seller' ? channelId || null : null, weekdays: maskOf(days), startsOn, expiresOn,
		monthlyCap: monthlyCap === '' ? null : Number(monthlyCap), returnOnCancel: !keep
	});

	// The effect of the code as typed, worked out by the server so the page and the saved code never differ.
	$effect(() => {
		const b = panel && !pausing && /^[A-Za-z0-9_-]{3,20}$/.test(name.trim()) && amount() ? body() : null;
		if (!b || (b.audience === 'seller' && !b.channelId)) {
			preview = null;
			return;
		}
		const timer = setTimeout(() => {
			api.post<Preview>('/api/promo-codes/preview', b).then((p) => (preview = p)).catch(() => (preview = null));
		}, 250);
		return () => clearTimeout(timer);
	});

	function check(): boolean {
		errors = {
			...(/^[A-Za-z0-9_-]{3,20}$/.test(name.trim()) ? {} : { name: t('promo.b.badCode') }),
			...(amount() && (kind === 'amount' || Number(value) <= 100) ? {} : { value: t(kind === 'percent' && Number(value) > 100 ? 'promo.badPercent' : 'promo.badValue') }),
			...(audience === 'seller' && !channelId ? { seller: t('promo.b.needSeller') } : {}),
			...(expiresOn && startsOn && expiresOn < startsOn ? { expiresOn: t('promo.b.badDates') } : {})
		};
		return Object.keys(errors).length === 0;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (pausing) {
			const c = pausing;
			return run(async () => {
				await api.put(`/api/promo-codes/${c.id}`, { ...body(false) });
				panel = false;
				reset();
			}, t('promo.b.paused', { name: c.code }), undefined);
		}
		if (!check()) return;
		const wasNew = !editing;
		const code = name.trim().toLocaleUpperCase('en');
		const guests = board.pastGuests;
		await run(async () => {
			if (editing) await api.put(`/api/promo-codes/${editing.id}`, body());
			else await api.post('/api/promo-codes', body());
			panel = false;
			reset();
		}, wasNew ? t('promo.b.created', { name: code }) : t('promo.changed'), wasNew && guests > 0 ? () => (sending = board.codes.find((c) => c.code === code) ?? null) : undefined);
	}

	async function send(c: Code) {
		const n = board.pastGuests;
		sending = null;
		await run(async () => {
			await api.post(`/api/promo-codes/${c.id}/send`, {});
		}, t('promo.b.sent', { n }));
	}

	const remove = (c: Code) => run(async () => { await api.delete(`/api/promo-codes/${c.id}`); removing = null; }, t('promo.removed'));
	const copy = (c: Code) => navigator.clipboard?.writeText(c.code).then(() => toasts.show(t('promo.b.copied', { name: c.code })));

	const worth = (c: Code) => (c.kind === 'percent' ? t('promo.percentOff', { value: c.value }) : t('promo.amountOff', { value: formatMoney(c.value, currency) }));
	const sellerName = (id: string | null) => sellers.find((s) => s.id === id)?.name ?? '';
	const who = (c: Code) => (c.audience === 'seller' ? sellerName(c.channelId) : c.audience === 'past_guests' ? t('promo.b.pastGuests') : t('promo.b.anyone'));
	const ends = (c: Code) => (c.expiresOn ? formatDay(c.expiresOn) : '–');

	const shown = $derived(
		board.codes
			.filter((c) => c.code.toLocaleLowerCase('en').includes(query.trim().toLocaleLowerCase('en')) && (status === 'all' || (status === 'ended' ? c.status === 'ended' : c.status === 'active')))
			.toSorted((a, b) => (b.gain ?? 0) - (a.gain ?? 0))
	);
	// Extra nights and gain are a guess until a code has sold; with no history they are hidden, not shown as fact.
	const hasActuals = $derived(board.codes.some((c) => c.used > 0));
	const filtered = $derived(board.codes.length >= 10);

	const suggestionColumns = [
		{ id: 'name', label: t('promo.b.col.suggestion'), value: (s: Suggestion) => (s.kind === 'pause' ? t('promo.b.pause', { name: s.code }) : t('promo.b.start', { name: s.code })), priority: 'main' as const },
		{ id: 'why', label: t('promo.b.col.why'), value: (s: Suggestion) => why(s), priority: 'detail' as const },
		{ id: 'gain', label: t('promo.b.col.gain'), value: (s: Suggestion) => (s.kind === 'pause' ? sign(s.gain) : hasActuals ? t('promo.b.estimateRange', { low: sign(s.preview?.worstCase ?? 0), high: sign(s.preview?.gain ?? 0) }) : t('promo.b.noEstimate')), priority: 'status' as const, align: 'end' as const },
		{ id: 'action', label: t('promo.b.col.action'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	function why(s: Suggestion): string {
		if (s.kind === 'pause') return t('promo.b.whyPause', { used: s.used, extra: s.extraNights });
		const p = s.preview;
		return p ? t(hasActuals ? 'promo.b.whyStart' : 'promo.b.whyStartNoEst', { share: p.quietShare, likely: p.extraLikely, low: p.extraLow, high: p.extraHigh }) : '';
	}

	const columns = [
		{ id: 'code', label: t('promo.code'), value: (c: Code) => c.code, priority: 'main' as const },
		{ id: 'status', label: t('promo.col.status'), value: (c: Code) => t(`promo.b.status.${c.status}`), priority: 'status' as const },
		{ id: 'used', label: t('promo.col.used'), value: (c: Code) => String(c.used), priority: 'extra' as const, align: 'end' as const },
		{ id: 'extra', label: t('promo.b.col.extra'), value: (c: Code) => String(c.extraNights ?? 0), priority: 'extra' as const, align: 'end' as const },
		{ id: 'gain', label: t('promo.b.col.gain'), value: (c: Code) => sign(c.gain ?? 0), priority: 'detail' as const, align: 'end' as const },
		{ id: 'ends', label: t('promo.b.col.ends'), value: ends, priority: 'extra' as const, align: 'end' as const },
		{ id: 'actions', label: t('promo.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const loses = (c: Code) => (c.gain ?? 0) < 0 && c.used >= 10;
	const marked = $derived(editing?.id ?? '');
</script>

<svelte:head><title>{t('promo.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('promo.title')} note={t('promo.b.note')}>
	{#snippet primary()}<Button icon="plus" onclick={() => open(null)}>{t('promo.new')}</Button>{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('promo.title')} onretry={load} />

{#if loaded}
	{#if board.suggestions.length}
		<Section title={t('promo.b.suggested', { n: board.suggestions.length })} note={t('promo.b.suggestedNote')}>
			<DataTable label={t('promo.b.suggestedList')} rows={board.suggestions} columns={suggestionColumns} rowKey={(s) => s.kind + s.code}>
				{#snippet cell(s, column)}
					{#if column.id === 'action'}
						<Button variant="secondary" disabled={busy} onclick={() => review(s)}>{t('promo.b.review')}<span class="visually-hidden"> {s.code}</span></Button>
					{:else if column.id === 'name'}
						<strong>{#each column.value(s).split(s.code) as part, i}{#if i}<span class="code">{s.code}</span>{/if}{part}{/each}</strong>
					{:else}
						{column.value(s)}
					{/if}
				{/snippet}
			</DataTable>
		</Section>
	{/if}

	<Section title={t('promo.b.yours', { n: board.codes.length })} note={t('promo.b.extraNote')}>
		{#if filtered}
			<div class="filters">
				<SearchBox label={t('promo.search')} bind:value={query} />
				<Segmented options={[{ id: 'all', label: t('promo.b.all') }, { id: 'active', label: t('promo.b.status.active') }, { id: 'ended', label: t('promo.b.status.ended') }]} value={status} onchange={(id) => (status = id)} />
			</div>
		{/if}
		<div id="codes"><DataTable label={t('promo.codes')} rows={shown} {columns} rowKey={(c) => c.id} {marked}>
			{#snippet cell(c, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={loses(c) ? 'danger' : statusTone(c.status)}>{loses(c) ? t('promo.b.losing') : column.value(c)}</StatusBadge>
				{:else if column.id === 'actions'}
					<Button variant="secondary" disabled={busy} onclick={() => open(c)}>{t('promo.b.edit')}<span class="visually-hidden"> {c.code}</span></Button>
				{:else if column.id === 'code'}
					<strong>{c.code}</strong><span class="sub">{worth(c)}, {who(c)}</span>{#if (c.gain ?? 0) < 0 && !loses(c)}<span class="sub neg">{t('promo.b.belowZero', { used: c.used })}</span>{/if}
				{:else}
					{#if column.id === 'gain'}<span class="phone-label">{column.label}</span>{/if}<span class:neg={column.id === 'gain' && (c.gain ?? 0) < 0}>{column.value(c)}</span>
				{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('promo.emptyTitle')} text={t('promo.none')} action={emptyAction} />{/snippet}
		</DataTable></div>
	</Section>
{/if}

{#snippet emptyAction()}<Button variant="secondary" icon="plus" onclick={() => open(null)}>{t('promo.new')}</Button>{/snippet}

{#if removing}
	{@const target = removing}
	<Dialog title={t('promo.removeTitle', { code: target.code })} open={true} onclose={() => (removing = null)}>
		<p>{t('promo.removeBody')}</p>
		{#snippet actions()}
			<Button variant="secondary" disabled={busy} onclick={() => remove(target)}>{t('promo.removeConfirm')}</Button>
			<Button onclick={() => (removing = null)}>{t('promo.keep')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if sending}
	{@const target = sending}
	<Dialog title={t('promo.b.sendTitle', { name: target.code, n: board.pastGuests })} open={true} onclose={() => (sending = null)}>
		<p>{t('promo.b.sendBody')}</p>
		{#snippet actions()}
			<Button disabled={busy} onclick={() => send(target)}>{t('promo.b.sendTo', { n: board.pastGuests })}</Button>
			<Button variant="secondary" onclick={() => (sending = null)}>{t('promo.b.notNow')}</Button>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={pausing ? t('promo.b.pause', { name: pausing.code }) : editing ? t('promo.b.editTitle', { name: editing.code }) : t('promo.new')} bind:open={panel} {dirty} onclose={reset}>
	<form id="promo-form" onsubmit={save}>
		{#if pausing}
			<PanelSection title={t('promo.b.effectTitle')}>
				<p class="hint">{t('promo.b.pauseEffect', { name: pausing.code })}</p>
				<dl class="preview">
					<dt>{t('promo.col.used')}</dt><dd>{pausing.used}</dd>
					<dt>{t('promo.b.col.extra')}</dt><dd>{pausing.extraNights ?? 0}</dd>
					<dt>{t('promo.b.col.gain')}</dt><dd>{sign(pausing.gain ?? 0)}</dd>
				</dl>
			</PanelSection>
		{:else}
			<PanelSection title={t('promo.sectionCode')}>
				<Field label={t('promo.code')} placeholder="SPRING10" bind:value={name} error={errors.name} />
			</PanelSection>
			<PanelSection title={t('promo.b.discount')}>
				<Segmented options={[{ id: 'percent', label: t('promo.kind.percent') }, { id: 'amount', label: t('promo.kind.amount') }]} value={kind} onchange={(id) => (kind = id)} />
				<FormGrid><Field label={kind === 'percent' ? t('promo.valuePercent') : t('promo.valueAmount', { currency })} inputmode="decimal" bind:value unit={kind === 'percent' ? '%' : currencySymbol(currency)} format={kind === 'percent' ? undefined : (v) => liveAmount(v, currency)} error={errors.value} /></FormGrid>
			</PanelSection>
			<PanelSection title={t('promo.b.when')}>
				<FormGrid>
					<Field label={t('promo.arriveFrom')} type="date" bind:value={arriveFrom} />
					<Field label={t('promo.arriveTo')} type="date" bind:value={arriveTo} />
				</FormGrid>
				<div class="days" role="group" aria-label={t('promo.b.days')}>
					{#each days7 as d, i (d)}<Checkbox label={t(`promo.b.day.${d}`)} bind:checked={days[i]} />{/each}
				</div>
			</PanelSection>
			<PanelSection title={t('promo.b.who')}>
				<Choice label={t('promo.b.who')} options={[{ id: 'anyone', label: t('promo.b.anyone') }, { id: 'past_guests', label: t('promo.b.pastGuestsN', { n: board.pastGuests }) }, { id: 'seller', label: t('promo.b.oneSeller') }]} value={audience} onchange={(id) => (audience = id)} />
				{#if audience === 'seller'}
					<Select label={t('promo.b.seller')} options={[{ id: '', label: t('promo.b.chooseSeller') }, ...sellers.map((s) => ({ id: s.id, label: s.name }))]} bind:value={channelId} />
					{#if errors.seller}<p class="err" role="alert">{errors.seller}</p>{/if}
				{/if}
			</PanelSection>
			<PanelSection title={t('promo.sectionLimit')}>
				<FormGrid>
					<Field label={t('promo.b.monthlyCap')} inputmode="numeric" bind:value={monthlyCap} />
					<Field label={t('promo.maxUses')} inputmode="numeric" bind:value={maxUses} />
					<Field label={t('promo.b.startsOn')} type="date" bind:value={startsOn} />
					<Field label={t('promo.b.expiresOn')} type="date" bind:value={expiresOn} error={errors.expiresOn} />
				</FormGrid>
				<Checkbox label={t('promo.b.keepOnCancel')} bind:checked={keep} />
			</PanelSection>
			{#if editing}
				<PanelSection title={t('promo.col.status')}>
					<Switch label={t('promo.col.status')} checked={active} on={t('promo.b.status.active')} off={t('promo.b.status.paused')} onchange={(v) => (active = v)} />
					<div class="row">
						<Button variant="quiet" onclick={() => copy(editing!)}>{t('promo.b.copy')}</Button>
						<Button variant="quiet" onclick={() => { const c = editing; if (c) { panel = false; removing = c; } }}>{t('promo.remove')}</Button>
					</div>
				</PanelSection>
			{/if}
			<PanelSection title={t('promo.b.effectTitle')}>
				{#if preview && !hasActuals}
					<p class="hint">{t('promo.b.noEstimateHint')}</p>
				{:else if preview}
					<HoverCard title={t('promo.b.estimate')} note={t('promo.b.assume')} lines={[{ label: t('promo.b.assumeTakeUp'), value: `${preview.extraLow}-${preview.extraHigh}` }]}>
						{#snippet trigger(a)}<span class="hint" {...a} tabindex="0">{t('promo.b.estimate')}</span>{/snippet}
					</HoverCard>
					<dl class="preview">
						<dt>{t('promo.b.given')}</dt><dd>{money(preview.discountGiven)}</dd>
						<dt>{t('promo.b.col.extra')}</dt><dd>{t('promo.b.extraRange', { likely: preview.extraLikely, low: preview.extraLow, high: preview.extraHigh })}</dd>
						<dt>{t('promo.b.col.gain')}</dt><dd>{sign(preview.gain)}</dd>
						<dt>{t('promo.b.worst')}</dt><dd>{sign(preview.worstCase)}</dd>
					</dl>
					<p class="hint">{t('promo.b.worstNote')}</p>
				{:else}
					<p class="hint">{t('promo.b.effectHint')}</p>
				{/if}
			</PanelSection>
			<p class="hint">{t('promo.b.footHint')}</p>
		{/if}
	</form>
	{#snippet actions()}
		<Button type="submit" form="promo-form" disabled={busy}>{pausing ? t('promo.b.pause', { name: pausing.code }) : editing ? t('common.save') : t('promo.b.create')}</Button>
	{/snippet}
</SidePanel>

<style>
	#promo-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		align-items: center;
		margin-block-end: var(--gap-related);
	}
	.code {
		white-space: nowrap;
	}
	.sub {
		display: block;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.neg {
		color: var(--color-status-danger-fg);
	}
	/* Below 640px a detail value stacks under the code without a column heading, so the figure names itself. */
	.phone-label {
		display: none;
	}
	@media (width < 640px) {
		.phone-label {
			display: inline;
			margin-inline-end: var(--gap-tight);
			color: var(--color-text-muted);
		}
	}
	.row {
		display: flex;
		gap: var(--gap-related);
	}
	.days {
		display: grid;
		grid-template-columns: repeat(4, max-content);
		gap: var(--gap-related) var(--gap-group);
	}
	.hint,
	.err {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.err {
		color: var(--color-status-danger-fg);
	}
	.preview {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-tight);
		margin: 0;
	}
	.preview dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	/* on a phone the gain shares its line with Edit */
	@media (width < 640px) {
		#codes :global(tbody tr) {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		#codes :global(td[data-priority='main']) {
			grid-area: 1 / 1 / 2 / -1;
		}
		#codes :global(td[data-priority='status']) {
			grid-area: 2 / 1 / 3 / -1;
		}
		#codes :global(td:has(.phone-label)) {
			grid-area: 3 / 1;
		}
		#codes :global(td[data-action]) {
			grid-area: 3 / 2;
			padding: 0;
		}
	}
</style>
