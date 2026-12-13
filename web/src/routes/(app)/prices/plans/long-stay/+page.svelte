<script lang="ts">
	import { page } from '$app/state';
	import { beforeNavigate, goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { amountExample, currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import type { RatePlan, RoomType } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Terms = { model: string; monthlyRent: number; deposit: number; depositMonths: number; cleaningFee: number; cleanEveryDays: number; cleanVisitPrice: number; dueDays: number; includes: string; monthlyExtras?: Line[] | null };
	type Line = { name: string; price: number; optional: boolean };
	type Rules = { minNights: number; maxNights: number; noticeDays: number; graceDays: number; lateFeeFlat: number; lateFeePercent: number; freeCancelDays: number; lateCancelCost: string };
	type Plan = Terms & { ratePlanId: string; roomTypeId: string; name: string; currency: string; defaults: Record<string, Terms>; rules: Rules };

	const id = page.url.searchParams.get('plan') ?? 'new';

	let plan = $state<Plan | null>(null);
	let types = $state<RoomType[]>([]);
	let nightlyPlans = $state<RatePlan[]>([]);
	let nightly = $state<number | null>(null);
	let message = $state('');
	let problem = $state('');
	let busy = $state(false);

	// Money and numbers stay as typed until Save.
	let form = $state({ name: '', roomType: '', model: 'all_in', rent: '', depositKind: 'amount', deposit: '', months: '', cleaningFee: '', cleaning: 'every', everyDays: '', visit: '', dueDays: '', includes: '', lines: [] as { name: string; price: string; optional: boolean }[] });
	let saved = '';
	const dirty = () => plan !== null && JSON.stringify(form) !== saved;

	const amount = (v: number) => (v ? groupedAmount(v, plan!.currency) : '0');
	const termsFields = (x: Terms) => ({
		depositKind: x.depositMonths ? 'months' : 'amount',
		deposit: amount(x.deposit),
		months: String(x.depositMonths || 1),
		cleaningFee: amount(x.cleaningFee),
		cleaning: x.cleanEveryDays ? 'every' : 'request',
		everyDays: String(x.cleanEveryDays || 7),
		visit: amount(x.cleanVisitPrice),
		dueDays: String(x.dueDays)
	});

	async function load() {
		message = '';
		try {
			const [p, rt, plans] = await Promise.all([api.get<Plan>(`/api/long-stay-plans/${id}`), api.get<RoomType[]>('/api/room-types'), api.get<RatePlan[]>('/api/rate-plans')]);
			plan = p;
			types = rt;
			nightlyPlans = plans.filter((x) => !x.monthlyRent);
			const isNew = !p.ratePlanId;
			form = {
				name: isNew ? (page.url.searchParams.get('name') ?? '') : p.name,
				roomType: isNew ? (page.url.searchParams.get('type') ?? rt[0]?.id ?? '') : p.roomTypeId,
				model: isNew ? 'all_in' : p.model,
				rent: isNew ? '' : groupedAmount(p.monthlyRent, p.currency),
				includes: isNew ? '' : p.includes,
				...termsFields(isNew ? p.defaults.all_in : p),
				lines: (p.monthlyExtras ?? []).map((l) => ({ ...l, price: amount(l.price) }))
			};
			saved = JSON.stringify(form);
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => void load());

	// Tonight's nightly price of the same room type, to compare the rent against.
	$effect(() => {
		const other = nightlyPlans.find((x) => x.roomTypeId === form.roomType);
		nightly = null;
		if (!other) return;
		let current = true;
		api.get<{ price: number }[]>(`/api/rates?ratePlanId=${other.id}&from=${session.today}&to=${addDays(session.today, 1)}`)
			.then((rates) => current && (nightly = rates[0]?.price ?? null))
			.catch(() => {});
		return () => (current = false);
	});

	function pickModel(model: string) {
		// A new plan that still has its pack terms moves to the other model's pack terms.
		const before = termsFields(plan!.defaults[form.model]);
		const untouched = Object.entries(before).every(([k, v]) => form[k as keyof typeof before] === v);
		form.model = model;
		if (!plan!.ratePlanId && untouched) Object.assign(form, termsFields(plan!.defaults[model]));
	}

	const money = (text: string) => (/^0?([.,]0+)?$/.test(text.trim()) ? 0 : parseMoney(text, plan!.currency));
	const whole = (text: string, max: number) => (/^\d+$/.test(text.trim()) && Number(text) <= max ? Number(text) : null);
	const terms = $derived.by(() => {
		if (!plan) return null;
		return {
			monthlyRent: money(form.rent),
			deposit: form.depositKind === 'amount' ? money(form.deposit) : 0,
			depositMonths: form.depositKind === 'months' ? whole(form.months, 12) : 0,
			cleaningFee: money(form.cleaningFee),
			cleanEveryDays: form.cleaning === 'every' ? whole(form.everyDays, 90) : 0,
			cleanVisitPrice: form.cleaning === 'request' ? money(form.visit) : 0,
			dueDays: whole(form.dueDays, 28),
			monthlyExtras: form.lines.every((l) => l.name.trim() && money(l.price))
				? form.lines.map((l) => ({ name: l.name.trim(), price: money(l.price)!, optional: l.optional }))
				: null
		};
	});
	const why = $derived(
		!form.name.trim() ? 'name' : !form.roomType ? 'roomType' : !terms || (terms.monthlyRent ?? 0) < 900 ? 'rent' : !terms.monthlyExtras ? 'lines' : Object.values(terms).includes(null) ? 'numbers' : ''
	);

	// A term differs from the pack when its saved value would.
	const changed = (...keys: (keyof Terms)[]) => keys.some((k) => terms![k as keyof typeof terms] !== plan!.defaults[form.model][k]);
	const price = (v: number) => formatMoney(v, plan!.currency);
	const def = $derived(plan?.defaults[form.model]);
	const plural = new Intl.PluralRules('en');
	const months = (n: number) => t(`longStayPlan.month.${plural.select(n)}`, { n });

	const card = $derived.by(() => {
		if (!plan || !terms?.monthlyRent) return null;
		const rent = terms.monthlyRent;
		const values = { rent: price(rent), cleaning: price(terms.cleaningFee ?? 0), month: price((nightly ?? 0) * 30), night: price(nightly ?? 0) };
		let line: string;
		if (form.model === 'all_in') {
			line = t(terms.cleaningFee ? 'longStayPlan.card.allInCleaning' : 'longStayPlan.card.allIn', values);
			const less = nightly ? Math.round((1 - rent / (nightly * 30)) * 100) : 0;
			if (nightly) line += t('longStayPlan.card.against', values);
			if (less > 0) line += t('longStayPlan.card.less', { percent: less });
		} else {
			line = t('longStayPlan.card.itemized', values) + (nightly ? t('longStayPlan.card.against', values) : '');
		}
		const deposit = terms.depositMonths ? terms.depositMonths * rent : (terms.deposit ?? 0);
		const required = form.model === 'mini_apartment' ? (terms.monthlyExtras ?? []).filter((l) => !l.optional).reduce((sum, l) => sum + l.price, 0) : 0;
		return { line, extras: required ? t('longStayPlan.card.extras', { amount: price(rent + required) }) : '', deposit: deposit ? t('longStayPlan.card.deposit', { amount: price(deposit) }) : '' };
	});

	const rulesLine = $derived.by(() => {
		if (!plan) return '';
		const r = plan.rules;
		const fee = r.lateFeeFlat ? t('longStayPlan.feeIs', { amount: price(r.lateFeeFlat) }) : r.lateFeePercent ? t('longStayPlan.feeIs', { amount: `${r.lateFeePercent}%` }) : t('longStayPlan.noFee');
		return t('longStayPlan.rules', { min: r.minNights, max: r.maxNights, notice: r.noticeDays, grace: r.graceDays, fee, free: r.freeCancelDays, cost: t(`longStayPlan.cost.${r.lateCancelCost}`) });
	});
	const canSetRules = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (why) return;
		busy = true;
		problem = '';
		try {
			await api.put(`/api/long-stay-plans/${id}`, { roomTypeId: form.roomType, name: form.name.trim(), model: form.model, ...terms, includes: form.model === 'all_in' ? form.includes : '' });
			saved = JSON.stringify(form);
			await goto('/prices/plans');
			toasts.show(t('longStay.saved'));
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
		}
	}

	// Leaving with changes asks first.
	let leaving = $state('');
	let asking = $state(false);
	beforeNavigate((navigation) => {
		if (!dirty() || asking) return;
		navigation.cancel();
		if (!navigation.willUnload) {
			leaving = navigation.to?.url.pathname ?? '/prices/plans';
			asking = true;
		}
	});

	const title = $derived(plan?.ratePlanId ? plan.name : t('longStayPlan.new'));
</script>

<svelte:head><title>{title} · {t('app.name')}</title></svelte:head>

<PageHeader {title} note={t('longStayPlan.note')} />

<LoadState loaded={plan !== null} {message} what={t('longStayPlan.what')} onretry={load} />

{#snippet pack(isChanged: boolean, value: string)}
	<p class="pack">
		{#if isChanged}<StatusBadge tone="info">{t('longStayPlan.changed')}</StatusBadge>{/if}
		<span>{t('longStayPlan.packDefault', { value })}</span>
	</p>
{/snippet}

{#if plan && def}
	<div class="editor">
		<form id="long-plan-form" class="stack" onsubmit={save}>
			<Section title={t('longStayPlan.plan')}>
				<FormGrid>
					<Field label={t('rate-plans.name')} bind:value={form.name} />
					{#if plan.ratePlanId}
						<p class="fixed">{t('booking.roomType')}<strong>{types.find((x) => x.id === form.roomType)?.name}</strong></p>
					{:else}
						<Select label={t('booking.roomType')} options={types.map((x) => ({ id: x.id, label: x.name }))} bind:value={form.roomType} />
					{/if}
				</FormGrid>
				<Segmented options={['all_in', 'mini_apartment'].map((m) => ({ id: m, label: t(`longStayPlan.model.${m}`) }))} value={form.model} onchange={pickModel} />
			</Section>

			<Section title={t('longStayPlan.rent')}>
				<FormGrid>
					<Field label={t('longStayPlan.monthlyRent', { currency: plan.currency })} inputmode="decimal" bind:value={form.rent} unit={currencySymbol(plan.currency)} format={(v) => liveAmount(v, plan!.currency)} error={form.rent.trim() && money(form.rent) === null ? t('panel.badAmount', { example: amountExample(plan.currency) }) : undefined} />
				</FormGrid>
				{#if form.model === 'all_in'}
					<Field label={t('longStayPlan.includes')} placeholder={t('longStayPlan.includesExample')} bind:value={form.includes} />
				{/if}
			</Section>

			<Section title={t('longStayPlan.money')}>
				<div class="choices">
					<div class="term">
						<Segmented options={['amount', 'months'].map((k) => ({ id: k, label: t(`longStayPlan.deposit.${k}`) }))} bind:value={form.depositKind} label={t('longStayPlan.depositHow')} />
						{#if form.depositKind === 'amount'}
							<Field label={t('longStayPlan.depositAmount', { currency: plan.currency })} inputmode="decimal" bind:value={form.deposit} unit={currencySymbol(plan.currency)} format={(v) => liveAmount(v, plan!.currency)} />
						{:else}
							<Field label={t('longStayPlan.depositMonths')} inputmode="numeric" bind:value={form.months} />
						{/if}
						{@render pack(changed('deposit', 'depositMonths'), def.depositMonths ? months(def.depositMonths) : price(def.deposit))}
					</div>
					<div class="term">
						<Field label={t('longStayPlan.cleaningFee', { currency: plan.currency })} inputmode="decimal" bind:value={form.cleaningFee} unit={currencySymbol(plan.currency)} format={(v) => liveAmount(v, plan!.currency)} />
						{@render pack(changed('cleaningFee'), price(def.cleaningFee))}
					</div>
					<div class="term">
						<Segmented options={['every', 'request'].map((k) => ({ id: k, label: t(`longStayPlan.cleaning.${k}`) }))} bind:value={form.cleaning} label={t('longStayPlan.cleaningHow')} />
						{#if form.cleaning === 'every'}
							<Field label={t('longStayPlan.everyDays')} inputmode="numeric" bind:value={form.everyDays} />
						{:else}
							<Field label={t('longStayPlan.visit', { currency: plan.currency })} inputmode="decimal" bind:value={form.visit} unit={currencySymbol(plan.currency)} format={(v) => liveAmount(v, plan!.currency)} />
						{/if}
						{@render pack(changed('cleanEveryDays', 'cleanVisitPrice'), def.cleanEveryDays ? t('longStayPlan.everyN', { n: def.cleanEveryDays }) : t('longStayPlan.perVisit', { amount: price(def.cleanVisitPrice) }))}
					</div>
				</div>
			</Section>

			{#if form.model === 'mini_apartment' || form.lines.length}
			<Section title={t('longStayPlan.lines')}>
				{#if form.model === 'all_in'}<p class="pack">{t('longStayPlan.linesUnused')}</p>{/if}
				{#each form.lines as line, i (line)}
					<FormGrid>
						<Field label={t('longStayPlan.line.name', { n: i + 1 })} bind:value={line.name} />
						<Field label={t('longStayPlan.line.price', { n: i + 1, currency: plan.currency })} inputmode="decimal" bind:value={line.price} unit={currencySymbol(plan.currency)} format={(v) => liveAmount(v, plan!.currency)} />
						<Checkbox label={t('longStayPlan.line.optional', { n: i + 1 })} bind:checked={line.optional} />
						<div><Button variant="quiet" onclick={() => form.lines.splice(i, 1)}>{t('longStayPlan.line.remove', { n: i + 1 })}</Button></div>
					</FormGrid>
				{/each}
				{#if form.model === 'mini_apartment'}
					<div><Button variant="secondary" icon="plus" disabled={form.lines.length >= 20} onclick={() => form.lines.push({ name: '', price: '', optional: false })}>{t('longStayPlan.line.add')}</Button></div>
				{/if}
			</Section>
			{/if}

			<Section title={t('longStayPlan.terms')} note={t('longStayPlan.billing')}>
				<FormGrid>
					<div class="term">
						<Field label={t('longStayPlan.dueDays')} inputmode="numeric" bind:value={form.dueDays} />
						{@render pack(changed('dueDays'), String(def.dueDays))}
					</div>
				</FormGrid>
				<p class="pack">{rulesLine}</p>
				{#if canSetRules}<div><Button variant="quiet" href="/setup/long-stay">{t('longStayPlan.editRules')}</Button></div>{/if}
			</Section>
		</form>

		<aside>
			<Card label={t('longStayPlan.card.title')}>
				<h2>{t('longStayPlan.card.title')}</h2>
				{#if card}
					<p>{card.line}</p>
					{#if card.extras}<p>{card.extras}</p>{/if}
					{#if card.deposit}<p class="pack">{card.deposit}</p>{/if}
				{:else}
					<p class="pack">{t('longStayPlan.card.empty')}</p>
				{/if}
			</Card>
		</aside>

		<footer>
			{#if problem}<p class="problem" role="alert">{problem}</p>{:else if why}<p class="pack">{t(`longStayPlan.why.${why}`)}</p>{/if}
			<Button variant="quiet" href="/prices/plans">{t('common.cancel')}</Button>
			<Button type="submit" form="long-plan-form" disabled={why !== '' || busy}>{t('longStayPlan.save')}</Button>
		</footer>
	</div>
{/if}

<Dialog title={t('longStayPlan.leaveTitle')} bind:open={asking}>
	<p>{t('longStayPlan.leave')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (asking = false)}>{t('longStayPlan.keep')}</Button>
		<Button
			onclick={() => {
				saved = JSON.stringify(form);
				asking = false;
				void goto(leaving);
			}}>{t('longStayPlan.discard')}</Button>
	{/snippet}
</Dialog>

<style>
	.editor {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--gap-group);
	}
	/* Wider than a plain field column, so the two-choice controls stay on one line. */
	.choices {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, calc(var(--field-min) * 1.5)), 1fr));
		gap: var(--gap-group);
	}
	.stack,
	.term {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.stack {
		gap: var(--gap-group);
	}
	.term {
		align-self: start;
		gap: var(--gap-tight);
	}
	.pack,
	.fixed {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.pack {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-tight);
	}
	.fixed {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	.fixed strong {
		color: var(--color-text);
		font: var(--font-body);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--gap-related);
	}
	footer p {
		margin: 0;
		margin-inline-end: auto;
	}
	.problem {
		color: var(--color-status-danger-fg);
		font: var(--font-body);
	}
	@media (min-width: 1024px) {
		.editor {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		}
		aside {
			grid-column: 2;
			grid-row: 1;
			position: sticky;
			inset-block-start: var(--space-4);
			align-self: start;
		}
		footer {
			grid-column: 1;
		}
	}
</style>
