<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Rule = { kind: string; approver: string; weekLimit: number | null; monthLimit: number | null; weekPortions: number | null; monthPortions: number | null; percent: number | null };
	type Budget = {
		period: string; amount: number | null; answerHours: number; ownerStandIn: string; managerStandIn: string; rules: Rule[];
		spent: { from: string; to: string; total: number; purchases: number };
		people: { id: string; name: string; role: string }[];
	};
	type Kitchen = { kitchenNames: string[]; kitchenSeesCost: boolean };

	const isOwner = $derived(session.effectiveRole === 'owner');
	const currency = $derived(session.currency);
	const money = (n: number) => formatMoney(n, currency);

	let budget = $state<Budget | null>(null);
	let kitchen = $state<Kitchen>({ kitchenNames: [], kitchenSeesCost: true });
	let message = $state('');
	let problem = $state('');
	let busy = $state(false);

	let draft = $state({ period: 'month', amount: '', hours: '', ownerStandIn: '', managerStandIn: '', names: '', seesCost: true });

	async function load() {
		message = '';
		try {
			const [b, s] = await Promise.all([api.get<Budget>('/api/meals/budget'), api.get<{ values: Kitchen }>('/api/meals/settings')]);
			budget = b;
			kitchen = s.values;
			draft = { period: b.period, amount: b.amount === null ? '' : groupedAmount(b.amount, currency), hours: String(b.answerHours), ownerStandIn: b.ownerStandIn,
				managerStandIn: b.managerStandIn, names: s.values.kitchenNames.join(', '), seesCost: s.values.kitchenSeesCost };
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => void load());

	async function send(calls: () => Promise<unknown>) {
		busy = true;
		problem = '';
		try {
			await calls();
			toasts.show(t('food.saved'));
			ruleOpen = false;
			await load();
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
		}
	}

	// undefined is a value that cannot be used, and an empty field is null
	const amountOf = (text: string) => (text.trim() === '' ? null : (parseMoney(text, currency) ?? undefined));
	const countOf = (text: string) => (text.trim() === '' ? null : /^\d+$/.test(text.trim()) ? Number(text) : undefined);

	const hours = $derived(countOf(draft.hours));
	const valid = $derived(amountOf(draft.amount) !== undefined && !!hours && hours <= 720);
	function save(event: SubmitEvent) {
		event.preventDefault();
		void send(async () => {
			await api.put('/api/meals/budget', { period: draft.period, amount: amountOf(draft.amount), answerHours: hours, ownerStandIn: draft.ownerStandIn, managerStandIn: draft.managerStandIn });
			await api.put('/api/meals/settings', { kitchenNames: draft.names.split(',').map((n) => n.trim()).filter(Boolean), kitchenSeesCost: draft.seesCost });
		});
	}

	// What 1 rule limits, by its kind: money, portions as well, or a percent.
	const hasMoney = (kind: string) => ['within_budget', 'large_order', 'discount'].includes(kind);
	const hasPercent = (kind: string) => kind === 'dish_cost' || kind === 'margin';
	function limit(r: Rule, span: 'week' | 'month') {
		if (r.kind === 'over_budget') return t('food.anyAmount');
		if (hasPercent(r.kind)) return span === 'week' ? t(`food.percent.${r.kind}`, { n: r.percent! }) : '';
		const portions = span === 'week' ? r.weekPortions : r.monthPortions;
		const amount = span === 'week' ? r.weekLimit : r.monthLimit;
		const parts = [portions === null ? '' : t('food.portions', { n: portions }), amount === null ? '' : money(amount)].filter(Boolean);
		return parts.join(` ${t('food.or')} `) || t('food.off');
	}
	const standIn = (r: Rule) => budget!.people.find((p) => p.id === (r.approver === 'owner' ? budget!.ownerStandIn : budget!.managerStandIn))?.name ?? t('food.nobody');
	const people = $derived([{ id: '', label: t('food.nobody') }, ...(budget?.people ?? []).map((p) => ({ id: p.id, label: p.name }))]);
	const name = (id: string) => people.find((p) => p.id === id)!.label;

	let ruleOpen = $state(false);
	let editing = $state<Rule | null>(null);
	let form = $state({ approver: '', weekLimit: '', monthLimit: '', weekPortions: '', monthPortions: '', percent: '' });
	let before = $state('');
	function open(r: Rule) {
		const amount = (n: number | null) => (n === null ? '' : groupedAmount(n, currency));
		editing = r;
		form = { approver: r.approver, weekLimit: amount(r.weekLimit), monthLimit: amount(r.monthLimit), weekPortions: String(r.weekPortions ?? ''),
			monthPortions: String(r.monthPortions ?? ''), percent: String(r.percent ?? '') };
		before = JSON.stringify(form);
		problem = '';
		ruleOpen = true;
	}
	const changed = $derived({
		kind: editing?.kind, approver: form.approver, weekLimit: amountOf(form.weekLimit), monthLimit: amountOf(form.monthLimit),
		weekPortions: countOf(form.weekPortions), monthPortions: countOf(form.monthPortions), percent: countOf(form.percent)
	});
	const ruleValid = $derived(
		!Object.values(changed).includes(undefined) && !(editing && hasPercent(editing.kind) && (changed.percent === null || changed.percent! > 100))
	);
	function saveRule(event: SubmitEvent) {
		event.preventDefault();
		void send(() => api.put('/api/meals/budget', { period: budget!.period, rules: [changed] }));
	}

	const options = (ids: string[], prefix: string) => ids.map((id) => ({ id, label: t(`${prefix}.${id}`) }));
</script>

<svelte:head><title>{t('food.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('food.title')} note={t('food.note')} />

<LoadState loaded={budget !== null} {message} what={t('food.title')} onretry={load} />

{#if budget}
	{#if !isOwner}<p class="muted">{t('food.ownerOnly')}</p>{/if}
	{#if problem && !ruleOpen}<p class="notice danger" role="alert">{problem}</p>{/if}

	<Section title={t('food.budget')}>
		{#if budget.amount === null}
			<p>{t('food.noBudget')}</p>
		{:else}
			<p>
				{t('food.spent', { from: formatDay(budget.spent.from), to: formatDay(budget.spent.to), total: money(budget.spent.total), amount: money(budget.amount),
					left: budget.amount >= budget.spent.total ? t('food.left', { amount: money(budget.amount - budget.spent.total) }) : t('food.over', { amount: money(budget.spent.total - budget.amount) }),
					n: budget.spent.purchases })}
			</p>
		{/if}
		{#if isOwner}
			<FormGrid>
				<Field label={t('food.amount', { currency })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={draft.amount} error={amountOf(draft.amount) === undefined ? t('food.bad') : undefined} />
				<div class="lines" role="group" aria-label={t('food.period')}>
					<span>{t('food.period')}</span>
					<Segmented options={options(['week', 'month'], 'food.periods')} bind:value={draft.period} />
				</div>
			</FormGrid>
		{:else}
			<p>{t('food.period')}: {t(`food.periods.${budget.period}`)}</p>
		{/if}
	</Section>

	<Section title={t('food.rules')} note={t('food.rulesNote')}>
		<div class="rules"><DataTable
			label={t('food.rules')}
			rows={budget.rules}
			rowKey={(r) => r.kind}
			onopen={isOwner ? open : undefined}
			columns={[
				{ id: 'rule', label: t('food.rule'), value: (r: Rule) => t(`food.kind.${r.kind}`), priority: 'main' },
				{ id: 'week', label: t('food.week'), value: (r: Rule) => limit(r, 'week') },
				{ id: 'month', label: t('food.month'), value: (r: Rule) => limit(r, 'month') },
				{ id: 'approver', label: t('food.approver'), value: (r: Rule) => t(`food.role.${r.approver}`) },
				{ id: 'standIn', label: t('food.standIn'), value: standIn }
			]}
		>
			{#snippet cell(r, column)}
				{#if column.value(r)}{#if column.id !== 'rule' && !(column.id === 'week' && hasPercent(r.kind))}<span class="small-only">{column.label}:</span>{/if} {column.value(r)}{/if}
			{/snippet}
		</DataTable></div>
	</Section>

	<form class="stack" onsubmit={save}>
		<Section title={t('food.waiting')}>
			{#if isOwner}
				<FormGrid>
					<Field label={t('food.hours')} inputmode="numeric" unit={t('unit.hours')} bind:value={draft.hours} error={!hours || hours > 720 ? t('food.bad') : undefined} />
					<Select label={t('food.ownerStandIn')} options={people} bind:value={draft.ownerStandIn} />
					<Select label={t('food.managerStandIn')} options={people} bind:value={draft.managerStandIn} />
				</FormGrid>
			{:else}
				<p>{t('food.hours')}: {budget.answerHours}</p>
				<p>{t('food.ownerStandIn')}: {name(budget.ownerStandIn)}</p>
				<p>{t('food.managerStandIn')}: {name(budget.managerStandIn)}</p>
			{/if}
		</Section>

		<Section title={t('food.kitchen')}>
			{#if isOwner}
				<FormGrid>
					<Field label={t('meals.times.kitchenNames')} bind:value={draft.names} />
					<div class="lines">
						<span>{t('food.seesCost')}</span>
						<Switch label={t('food.seesCost')} checked={draft.seesCost} on={t('food.yes')} off={t('food.no')} onchange={(on) => (draft.seesCost = on)} />
					</div>
				</FormGrid>
			{:else}
				<p>{t('meals.times.kitchenNames')}: {kitchen.kitchenNames.join(', ')}</p>
				<p>{t('food.seesCost')}: {kitchen.kitchenSeesCost ? t('food.yes') : t('food.no')}</p>
			{/if}
		</Section>

		{#if isOwner}<div><Button type="submit" disabled={busy || !valid}>{t('food.save')}</Button></div>{/if}
	</form>
{/if}

<SidePanel title={editing ? t(`food.kind.${editing.kind}`) : ''} bind:open={ruleOpen} dirty={ruleOpen && JSON.stringify(form) !== before}>
	{#if editing}
		<form id="rule-form" class="stack" onsubmit={saveRule}>
			{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
			<p class="muted">{t(`food.help.${editing.kind}`)}</p>
			<Select label={t('food.who')} options={options(['owner', 'manager'], 'food.role')} bind:value={form.approver} />
			{#if editing.kind === 'large_order'}
				<Field label={t('food.weekPortions')} inputmode="numeric" bind:value={form.weekPortions} />
				<Field label={t('food.monthPortions')} inputmode="numeric" bind:value={form.monthPortions} />
			{/if}
			{#if hasMoney(editing.kind)}
				<Field label={t('food.weekAmount', { currency })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={form.weekLimit} />
				<Field label={t('food.monthAmount', { currency })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={form.monthLimit} />
				<p class="muted">{t('food.emptyOff')}</p>
			{/if}
			{#if hasPercent(editing.kind)}
				<Field label={t(`food.percentLabel.${editing.kind}`)} inputmode="numeric" unit={t('unit.percent')} bind:value={form.percent} />
			{/if}
			{#if !ruleValid}<p class="notice danger" role="alert">{t('food.bad')}</p>{/if}
		</form>
	{/if}
	{#snippet actions()}<Button type="submit" form="rule-form" disabled={busy || !ruleValid}>{t('food.saveRule')}</Button>{/snippet}
</SidePanel>

<style>
	.stack,
	.lines {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.lines {
		gap: var(--gap-tight);
		align-items: flex-start;
		font: var(--font-label);
	}
	/* The rule name opens the rule, so it needs a full touch target. */
	.rules :global(button.open) {
		min-block-size: var(--control-height);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	.small-only {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	@media (width < 640px) {
		.small-only {
			position: static;
			inline-size: auto;
			block-size: auto;
			overflow: visible;
			clip-path: none;
		}
	}
</style>
