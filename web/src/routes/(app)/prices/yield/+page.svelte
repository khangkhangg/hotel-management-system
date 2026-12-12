<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { daysOf, maskOf, signed } from '#lib/pricing/promoYield.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Rule = { id: string; kind: string; roomTypeId: string | null; from: string; to: string; value: number; percent: number; active: boolean; weekdays: number };
	type Result = { nights: number; moved: number; soldDirect: number; empty: number; net: number };
	type Suggestion = { kind: string; ruleId: string | null; rule: Rule; from: Result; to: Result; effect: number };
	type Board = { rules: (Rule & { result: Result })[]; suggestions: Suggestion[] };
	type RoomType = { id: string; name: string };
	type Parity = { date: string; roomType: string; direct: number; channel: number; status: string };

	const kinds = ['auto_close', 'sell_limit', 'availability_cap', 'rate_adjust', 'min_stay'];
	const days7 = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];
	const money = (n: number) => formatMoney(n, session.currency);
	const sign = (n: number) => signed(n, money);

	let board = $state<Board>({ rules: [], suggestions: [] });
	let parity = $state<Parity[]>([]);
	let roomTypes = $state<RoomType[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let query = $state('');

	let panel = $state(false);
	let editing = $state<Rule | null>(null);
	let removing = $state<Rule | null>(null);
	let kind = $state('auto_close');
	let roomTypeId = $state('');
	let value = $state('2');
	let percent = $state('10');
	let from = $state('');
	let to = $state('');
	let days = $state<boolean[]>(daysOf(0));
	let active = $state(true);
	let errors = $state<Record<string, string>>({});
	let result = $state<Result | null>(null);
	let compare = $state<Suggestion | null>(null);
	let label = $state('');

	async function load() {
		try {
			message = '';
			[board, roomTypes, parity] = await Promise.all([
				api.get<Board>('/api/yield-rules/board'),
				api.get<RoomType[]>('/api/room-types'),
				api.get<Parity[]>('/api/channel/parity').catch(() => [])
			]);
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
			toasts.show(done, undo ? { undo: { label: t('common.undo'), run: undo } } : {});
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const draft = (): Omit<Rule, 'id'> => ({
		kind, roomTypeId: roomTypeId || null, from, to, value: Number(value), percent: kind === 'rate_adjust' ? Number(percent) : 0, active, weekdays: maskOf(days)
	});
	const strip = ({ id, kind, roomTypeId, from, to, value, percent, active, weekdays }: Rule): Rule => ({ id, kind, roomTypeId, from, to, value, percent, active, weekdays });

	function reset() {
		editing = null;
		compare = null;
		kind = 'auto_close';
		roomTypeId = from = to = label = '';
		value = '2';
		percent = '10';
		days = daysOf(0);
		active = true;
		errors = {};
		result = null;
	}

	function fill(r: Rule) {
		reset();
		editing = r;
		kind = r.kind;
		roomTypeId = r.roomTypeId ?? '';
		value = String(r.value);
		percent = String(r.percent);
		from = r.from;
		to = r.to;
		days = daysOf(r.weekdays);
		active = r.active;
	}

	const review = (r: Rule) => {
		fill(r);
		panel = true;
	};
	const add = () => {
		reset();
		panel = true;
	};
	// A suggestion opens the rule's panel with the better setting filled in; its primary button names the change.
	function suggest(s: Suggestion) {
		const base = s.ruleId ? board.rules.find((r) => r.id === s.ruleId) : null;
		if (base) fill(base);
		else reset();
		kind = s.rule.kind;
		value = String(s.rule.value);
		days = daysOf(s.rule.weekdays);
		compare = s;
		label = s.kind === 'close_earlier' ? t('yield.b.changeTo', { n: s.rule.value }) : t('yield.b.turnOn');
		panel = true;
	}

	// What the rule as typed would have done over the last 90 days, worked out by the server.
	$effect(() => {
		const d = panel && Number(value) >= 1 ? draft() : null;
		if (!d) {
			result = null;
			return;
		}
		const timer = setTimeout(() => {
			api.post<Result>('/api/yield-rules/backtest', d).then((r) => (result = r)).catch(() => (result = null));
		}, 250);
		return () => clearTimeout(timer);
	});

	function check(): boolean {
		const n = Number(value);
		errors = {
			...(Number.isInteger(n) && n >= (kind === 'min_stay' ? 2 : kind === 'auto_close' ? 1 : 0) ? {} : { value: t('yield.b.badValue') }),
			...(kind !== 'rate_adjust' || (Number.isInteger(Number(percent)) && Number(percent) !== 0 && Math.abs(Number(percent)) <= 100) ? {} : { percent: t('yield.b.badPercent') }),
			...(from && to && from > to ? { to: t('yield.b.badDates') } : {})
		};
		return Object.keys(errors).length === 0;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!check()) return;
		const before = editing ? strip(editing) : null;
		const known = new Set(board.rules.map((r) => r.id));
		await run(
			async () => {
				if (editing) await api.put(`/api/yield-rules/${editing.id}`, draft());
				else await api.post('/api/yield-rules', draft());
				panel = false;
				reset();
			},
			t(before ? 'yield.changed' : 'yield.added'),
			() => {
				if (before) return run(() => api.put(`/api/yield-rules/${before.id}`, before).then(() => undefined), t('yield.changed'));
				const made = board.rules.find((r) => !known.has(r.id));
				if (made) run(() => api.delete(`/api/yield-rules/${made.id}`), t('yield.removed'));
			}
		);
	}

	const remove = (r: Rule) => run(async () => { await api.delete(`/api/yield-rules/${r.id}`); removing = null; }, t('yield.removed'));

	const daysText = (m: number) => (m === 0 ? '' : days7.filter((_, i) => m & (1 << i)).map((d) => t(`promo.b.day.${d}`)).join(', '));
	const describe = (r: Rule) => t(r.value === 1 && r.kind !== 'min_stay' ? `yield.d.${r.kind}.one` : `yield.d.${r.kind}`, { value: r.value, percent: r.percent });
	const where = (r: Rule) => [r.roomTypeId ? (roomTypes.find((x) => x.id === r.roomTypeId)?.name ?? '') : t('yield.allRooms'), daysText(r.weekdays), r.from || r.to ? t('yield.window', { from: r.from ? formatDay(r.from) : '...', to: r.to ? formatDay(r.to) : '...' }) : ''].filter(Boolean).join(', ');
	const resultText = (r: Rule & { result: Result }) => (r.kind === 'min_stay' ? t('yield.b.coversStays', { n: r.result.nights }) : t('yield.b.closedNights', { n: r.result.nights }));
	const movedText = (x: Result) => t('yield.b.moved', { moved: x.moved, direct: x.soldDirect, empty: x.empty });

	const shown = $derived(board.rules.filter((r) => `${describe(r)} ${where(r)}`.toLocaleLowerCase('en').includes(query.trim().toLocaleLowerCase('en'))));
	const marked = $derived(editing?.id ?? '');

	const suggestionColumns = [
		{ id: 'name', label: t('yield.b.col.suggestion'), value: (s: Suggestion) => t(`yield.b.s.${s.kind}`, { n: s.rule.value, days: daysText(s.rule.weekdays) }), priority: 'main' as const },
		{ id: 'why', label: t('yield.b.col.why'), value: (s: Suggestion) => (s.kind === 'close_earlier' ? t('yield.b.why.close_earlier', { n: s.rule.value, now: money(s.from.net), then: money(s.to.net) }) : t('yield.b.why.min_stay', { n: s.to.nights })), priority: 'detail' as const },
		{ id: 'effect', label: t('yield.col.effect'), value: (s: Suggestion) => t('yield.b.more', { amount: sign(s.effect) }), priority: 'status' as const, align: 'end' as const },
		{ id: 'action', label: t('yield.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const columns = [
		{ id: 'rule', label: t('yield.kind'), value: describe, priority: 'main' as const },
		{ id: 'status', label: t('yield.col.status'), value: (r: Rule) => (r.active ? t('yield.on') : t('yield.off')), priority: 'status' as const },
		{ id: 'result', label: t('yield.col.result'), value: resultText, priority: 'extra' as const },
		{ id: 'effect', label: t('yield.col.effect'), value: (r: Rule & { result: Result }) => sign(r.result.net), priority: 'detail' as const, align: 'end' as const },
		{ id: 'actions', label: t('yield.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const parityColumns = [
		{ id: 'night', label: t('yield.col.night'), value: (p: Parity) => `${p.date} · ${p.roomType}`, priority: 'main' as const },
		{ id: 'direct', label: t('yield.col.direct'), value: (p: Parity) => money(p.direct), priority: 'detail' as const, align: 'end' as const },
		{ id: 'channel', label: t('yield.col.channel'), value: (p: Parity) => money(p.channel), priority: 'detail' as const, align: 'end' as const },
		{ id: 'status', label: t('yield.col.status'), value: (p: Parity) => t(`yield.parity.${p.status}`), priority: 'status' as const }
	];
</script>

<svelte:head><title>{t('yield.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('yield.title')} note={t('yield.b.note')}>
	{#snippet primary()}<Button icon="plus" onclick={add}>{t('yield.new')}</Button>{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('yield.title')} onretry={load} />

{#if loaded}
	{#if board.suggestions.length}
		<Section title={t('yield.b.suggested', { n: board.suggestions.length })}>
			<DataTable label={t('yield.b.suggestedList')} rows={board.suggestions} columns={suggestionColumns} rowKey={(s) => s.kind + (s.ruleId ?? '')}>
				{#snippet cell(s, column)}
					{#if column.id === 'action'}
						<Button variant="secondary" disabled={busy} onclick={() => suggest(s)}>{t('yield.b.review')}<span class="visually-hidden"> {column.value(s) || s.kind}</span></Button>
					{:else if column.id === 'name'}
						<strong>{column.value(s)}</strong>
					{:else}
						{column.value(s)}
					{/if}
				{/snippet}
			</DataTable>
		</Section>
	{/if}

	<Section title={t('yield.b.inForce', { n: board.rules.length })}>
		{#if board.rules.length >= 10}<SearchBox label={t('yield.b.search')} bind:value={query} />{/if}
		<DataTable label={t('yield.rules')} rows={shown} {columns} rowKey={(r) => r.id} {marked}>
			{#snippet cell(r, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={r.active ? 'success' : 'neutral'}>{column.value(r)}</StatusBadge>
				{:else if column.id === 'actions'}
					<Button variant="secondary" disabled={busy} onclick={() => review(r)}>{t('yield.b.review')}<span class="visually-hidden"> {describe(r)}</span></Button>
				{:else if column.id === 'rule'}
					<strong>{column.value(r)}</strong><span class="sub">{where(r)}</span>
				{:else if column.id === 'effect'}
					<span class="phone-label">{column.label}</span><span class:neg={r.result.net < 0}>{column.value(r)}</span>{#if r.kind !== 'min_stay' && r.result.moved}<span class="sub">{movedText(r.result)}</span>{/if}
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('yield.emptyTitle')} text={t('yield.none')} action={emptyAction} />{/snippet}
		</DataTable>
	</Section>

	{#if parity.length}
	<Section title={t('yield.parity')}>
		<p class="muted">{t('yield.parityNote')}</p>
		<DataTable flush label={t('yield.parity')} rows={parity.slice(0, 30)} columns={parityColumns} rowKey={(p) => p.date + p.roomType}>
			{#snippet cell(p, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={p.status === 'channel_higher' ? 'neutral' : 'warning'}>{column.value(p)}</StatusBadge>
				{:else}
					{column.value(p)}
				{/if}
			{/snippet}
		</DataTable>
	</Section>
	{:else}
		<p class="muted">{t('yield.parityNone')} <a href="/setup/channels">{t('yield.parityGo')}</a></p>
	{/if}
{/if}

{#snippet emptyAction()}<Button variant="secondary" icon="plus" onclick={add}>{t('yield.b.newRule')}</Button>{/snippet}

{#if removing}
	{@const target = removing}
	<Dialog title={t('yield.removeTitle')} open={true} onclose={() => (removing = null)}>
		<p>{t('yield.removeBody', { rule: describe(target) })}</p>
		{#snippet actions()}
			<Button variant="secondary" disabled={busy} onclick={() => remove(target)}>{t('yield.removeConfirm')}</Button>
			<Button onclick={() => (removing = null)}>{t('yield.keep')}</Button>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={editing ? t('yield.b.panelTitle', { name: describe(editing) }) : t('yield.new')} bind:open={panel} dirty={false} onclose={reset}>
	<form id="yield-form" onsubmit={save}>
		<PanelSection title={t('yield.kindSection')}>
			<Select label={t('yield.kind')} options={kinds.map((k) => ({ id: k, label: t(`yield.kind.${k}`) }))} bind:value={kind} />
			<p class="muted">{t(`yield.help.${kind}`)}</p>
			<FormGrid>
				<Select label={t('yield.roomType')} options={[{ id: '', label: t('yield.allRooms') }, ...roomTypes.map((r) => ({ id: r.id, label: r.name }))]} bind:value={roomTypeId} />
				<Field label={t(`yield.value.${kind}`)} inputmode="numeric" bind:value error={errors.value} />
				{#if kind === 'rate_adjust'}<Field label={t('yield.percent')} inputmode="numeric" unit="%" bind:value={percent} error={errors.percent} />{/if}
			</FormGrid>
		</PanelSection>
		<PanelSection title={t('yield.col.when')}>
			<FormGrid>
				<Field label={t('yield.from')} type="date" bind:value={from} />
				<Field label={t('yield.to')} type="date" bind:value={to} error={errors.to} />
			</FormGrid>
			<div class="days" role="group" aria-label={t('promo.b.days')}>
				{#each days7 as d, i (d)}<Checkbox label={t(`promo.b.day.${d}`)} bind:checked={days[i]} />{/each}
			</div>
		</PanelSection>
		<PanelSection title={t('yield.col.status')}>
			<Switch label={t('yield.col.status')} checked={active} on={t('yield.b.on')} off={t('yield.b.offWord')} onchange={(v) => (active = v)} />
		</PanelSection>
		{#if editing}
			<PanelSection title={t('yield.b.last90Title')}>
				{@const r = board.rules.find((x) => x.id === editing?.id)}
				{#if r}
					<p class="line">{kind === 'min_stay' ? t('yield.b.coversStays', { n: r.result.nights }) : t('yield.b.resultLine', { n: r.result.nights, moved: r.result.moved, direct: r.result.soldDirect, empty: r.result.empty })}</p>
					<p class="line">{t('yield.b.netLine', { net: sign(r.result.net) })}</p>
				{/if}
				{#if compare && compare.kind === 'close_earlier'}
					<dl class="preview">
						<dt>{t('yield.b.setting', { n: editing.value })}</dt><dd>{sign(compare.from.net)}</dd>
						<dt>{t('yield.b.setting', { n: compare.rule.value })}</dt><dd>{sign(compare.to.net)}</dd>
					</dl>
				{/if}
			</PanelSection>
		{/if}
		<PanelSection title={t('yield.b.effectTitle')}>
			{#if result && kind === 'min_stay'}
				<p class="line">{t('yield.b.upside', { amount: sign(result.net) })}</p>
				<p class="hint">{t('yield.b.downside')}</p>
			{:else if result && result.nights === 0}
				<p class="hint">{t('yield.b.noHistory')}</p>
			{:else if result}
				<p class="line">{t('yield.b.resultLine', { n: result.nights, moved: result.moved, direct: result.soldDirect, empty: result.empty })}</p>
				<p class="line">{t('yield.b.netLine', { net: sign(result.net) })}</p>
			{:else}
				<p class="hint">{t('yield.b.effectHint')}</p>
			{/if}
		</PanelSection>
		{#if editing}
			<Button variant="quiet" disabled={busy} onclick={() => { const r = editing; if (r) { panel = false; removing = r; } }}>{t('yield.remove')}</Button>
		{/if}
	</form>
	{#snippet actions()}
		<Button type="submit" form="yield-form" disabled={busy}>{label || (editing ? t('yield.b.saveRule') : t('yield.add'))}</Button>
	{/snippet}
</SidePanel>

<style>
	#yield-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	p {
		margin: 0;
	}
	.muted,
	.hint {
		color: var(--color-text-muted);
	}
	.hint {
		font: var(--font-caption);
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
	.sub {
		display: block;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.neg {
		color: var(--color-status-danger-fg);
	}
	.days {
		display: grid;
		grid-template-columns: repeat(4, max-content);
		gap: var(--gap-related) var(--gap-group);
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
</style>
