<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t, locale } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SectionTitle from '#lib/ui/SectionTitle.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import MeterPrices from '#lib/longstay/MeterPrices.svelte';

	type Values = Record<string, any>;
	type Rules = { pack: string; currency: string; values: Values; defaults: Values; changed: string[] };
	type Tax = {
		id: string; country: string; region: string; taxName: string; threshold: number; unit: string; effect: string;
		agreement: boolean; refund: boolean; active: boolean; activeFrom: string | null; source: string; note: string; verified: boolean; seeded: boolean; changed: boolean;
	};

	const groups = [
		{ id: 'stay', keys: ['onlineBooking', 'minNights', 'maxNights', 'noticeDays', 'partPeriodPrice', 'billDaysBefore'] },
		{ id: 'cancel', keys: ['freeCancelDays', 'lateCancelCost', 'depositReturnDays', 'depositCovers', 'bankHoldDays', 'depositUseRoles', 'depositDamageRoles'] },
		{ id: 'late', keys: ['graceDays', 'lateFeeFlat', 'lateFeePercent', 'waiveRoles', 'readingRoles'] }
	];
	const choices: Record<string, string[]> = { onlineBooking: ['false', 'true'], partPeriodPrice: ['per_30'], lateCancelCost: ['first_month', 'whole_stay', 'nothing'] };
	const waiveChoices = ['owner', 'manager,owner', 'front_desk,manager,owner'];
	// Rules that are a set of roles, with the roles each may name.
	const staff = ['front_desk', 'manager', 'owner'];
	const roleSets: Record<string, string[]> = { readingRoles: ['housekeeping', 'manager', 'owner'], depositUseRoles: staff, depositDamageRoles: staff };
	const isOwner = $derived(session.effectiveRole === 'owner');

	let rules = $state<Rules | null>(null);
	let place = $state({ country: '', region: '' });
	let tax = $state<Tax[]>([]);
	let message = $state('');
	let problem = $state('');
	let busy = $state(false);

	async function load() {
		message = '';
		try {
			const [r, x] = await Promise.all([api.get<Rules>('/api/long-stay/rules'), api.get<{ country: string; region: string; rules: Tax[] }>('/api/long-stay/tax-rules')]);
			rules = r;
			place = { country: x.country, region: x.region };
			tax = x.rules;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => void load());

	async function send(call: () => Promise<unknown>, done: () => void) {
		busy = true;
		problem = '';
		try {
			await call();
			done();
			toasts.show(t('longStay.saved'));
			await load();
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
		}
	}

	const country = (code: string) => (/^[A-Z]{2}$/.test(code) ? (new Intl.DisplayNames([locale], { type: 'region' }).of(code) ?? code) : code);
	const roles = (list: string[]) => {
		const words = list.map((r) => t(`longStay.role.${r}`)).join(', ');
		return words.charAt(0).toLocaleUpperCase('en') + words.slice(1);
	};
	// The pack's English words are stored as they are and translated only on screen. The owner's own words stay as typed.
	const PACK_COVERS = 'Unpaid bills and damage';
	const covers = (v: string) => (v === PACK_COVERS ? t('longStay.depositCoversDefault') : v);
	function shown(key: string, v: Values): string {
		if (key === 'lateFeeFlat') return t('longStay.value.lateFeeFlat', { value: formatMoney(v[key], rules!.currency) });
		if (key === 'waiveRoles' || key in roleSets) return roles(v[key]);
		if (key in choices) return t(`longStay.choice.${v[key]}`);
		if (key === 'depositCovers') return covers(v[key]);
		return t(`longStay.value.${key}`, { value: v[key] });
	}

	// One group of rules in the side panel. Numbers and text stay strings until Save.
	let group = $state(groups[0]);
	let groupOpen = $state(false);
	let draft = $state<Record<string, string>>({});
	let ticked = $state<Record<string, Record<string, boolean>>>({});
	const ticks = (key: string, v: Values) => Object.fromEntries(roleSets[key].map((r) => [r, v[key].includes(r)]));
	let opened = $state('');
	const text = (key: string, v: Values) =>
		key === 'lateFeeFlat' ? groupedAmount(v[key], rules!.currency) : key === 'depositCovers' ? covers(v[key]) : Array.isArray(v[key]) ? v[key].join(',') : String(v[key]);
	function edit(g: (typeof groups)[number]) {
		group = g;
		draft = Object.fromEntries(g.keys.map((k) => [k, text(k, rules!.values)]));
		ticked = Object.fromEntries(Object.keys(roleSets).map((k) => [k, ticks(k, rules!.values)]));
		opened = JSON.stringify([draft, ticked]);
		problem = '';
		groupOpen = true;
	}
	function parsed(key: string): unknown {
		const raw = draft[key].trim();
		if (key === 'waiveRoles') return raw.split(',');
		if (key in roleSets) return roleSets[key].filter((r) => ticked[key][r]);
		if (key === 'lateFeeFlat') return /^0([.,]0+)?$/.test(raw) ? 0 : parseMoney(raw, rules!.currency);
		if (key === 'depositCovers' && raw === covers(PACK_COVERS)) return PACK_COVERS;
		if (key === 'onlineBooking') return raw === 'true';
		if (key in choices || key === 'depositCovers') return raw || null;
		return /^\d+$/.test(raw) ? Number(raw) : null;
	}
	const body = $derived(groupOpen ? Object.fromEntries(group.keys.map((k) => [k, parsed(k)])) : {});
	const valid = $derived(Object.values(body).every((v) => v !== null && !(Array.isArray(v) && v.length === 0)));
	function usePack(key: string) {
		draft[key] = text(key, rules!.defaults);
		if (key in roleSets) ticked[key] = ticks(key, rules!.defaults);
	}
	function saveGroup(event: SubmitEvent) {
		event.preventDefault();
		void send(() => api.put('/api/long-stay/rules', body), () => (groupOpen = false));
	}

	// Tax rules.
	const mine = (r: Tax) => r.country === place.country && (!r.region || !place.region || r.region.toLocaleLowerCase('en') === place.region.toLocaleLowerCase('en'));
	const yours = $derived(tax.filter(mine));
	const others = $derived(tax.filter((r) => !mine(r)));
	let showOthers = $state(false);
	const where = (r: Tax) => r.region || country(r.country);
	const after = (r: Tax) => `${r.threshold} ${t(`longStay.tax.${r.unit}`)}`;
	const put = (r: Tax, active: boolean) => api.put(`/api/long-stay/tax-rules/${r.id}`, { ...r, active });

	let asking = $state<Tax | null>(null);
	let askOpen = $state(false);
	const rival = $derived(
		asking && tax.find((o) => o.active && o.id !== asking!.id && o.country === asking!.country && o.region.toLocaleLowerCase('en') === asking!.region.toLocaleLowerCase('en') && o.taxName.toLocaleLowerCase('en') === asking!.taxName.toLocaleLowerCase('en'))
	);
	function flip(r: Tax, on: boolean) {
		problem = '';
		if (!on) return void send(() => put(r, false), () => {});
		asking = r;
		askOpen = true;
	}
	function turnOn() {
		const r = asking!;
		const other = rival;
		void send(async () => {
			if (other) await put(other, false);
			await put(r, true);
		}, () => (askOpen = false));
	}

	let ruleOpen = $state(false);
	let editing = $state<Tax | null>(null);
	let form = $state({ country: '', region: '', taxName: '', threshold: '', unit: 'nights', effect: 'exempt', agreement: 'no', refund: 'no' });
	let before = $state('');
	function openRule(r: Tax | null) {
		editing = r;
		form = r
			? { country: r.country, region: r.region, taxName: r.taxName, threshold: String(r.threshold), unit: r.unit, effect: r.effect, agreement: r.agreement ? 'yes' : 'no', refund: r.refund ? 'yes' : 'no' }
			: { country: place.country, region: place.region, taxName: '', threshold: '', unit: 'nights', effect: 'exempt', agreement: 'no', refund: 'no' };
		before = JSON.stringify(form);
		problem = '';
		ruleOpen = true;
	}
	const ruleValid = $derived(/^[A-Za-z]{2}$/.test(form.country.trim()) && form.taxName.trim() !== '' && /^[1-9]\d*$/.test(form.threshold.trim()));
	function saveRule(event: SubmitEvent) {
		event.preventDefault();
		const rule = { ...form, country: form.country.trim().toLocaleUpperCase('en'), threshold: Number(form.threshold), agreement: form.agreement === 'yes', refund: form.refund === 'yes', active: editing?.active ?? false };
		void send(() => (editing ? api.put(`/api/long-stay/tax-rules/${editing.id}`, rule) : api.post('/api/long-stay/tax-rules', rule)), () => (ruleOpen = false));
	}
	const useSeed = () => void send(() => api.put(`/api/long-stay/tax-rules/${editing!.id}`, { useSeed: true }), () => (ruleOpen = false));

	const options = (ids: string[], prefix: string) => ids.map((id) => ({ id, label: t(`${prefix}.${id}`) }));
	const unitOf: Record<string, string> = { minNights: 'unit.nights', maxNights: 'unit.nights', noticeDays: 'unit.days', billDaysBefore: 'unit.days', freeCancelDays: 'unit.days', depositReturnDays: 'unit.days', bankHoldDays: 'unit.days', graceDays: 'unit.days', lateFeePercent: 'unit.percent' };
</script>

<svelte:head><title>{t('longStay.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('longStay.title')} note={t('longStay.note')} />

<LoadState loaded={rules !== null} {message} what={t('longStay.title')} onretry={load} />
{#if problem && !groupOpen && !ruleOpen && !askOpen}<p class="notice danger" role="alert">{problem}</p>{/if}

{#if rules}
	<Section
		title={rules.pack === 'generic' ? t('longStay.packGeneric') : t('longStay.pack', { name: country(rules.pack) })}
		note={rules.pack === 'generic' ? t('longStay.packGenericNote') : t('longStay.packNote')}
	>
		{#snippet actions()}<Button href="/setup/rules" variant="secondary">{t('rules.title')}</Button>{/snippet}
		<p class="muted">{t('longStay.perPlan')}</p>
	</Section>

	{#each groups as g (g.id)}
		<Section title={t(`longStay.group.${g.id}`)}>
			{#snippet actions()}
				<Button variant="quiet" onclick={() => edit(g)}>{t('longStay.edit')} <span class="hidden">{t(`longStay.group.${g.id}`)}</span></Button>
			{/snippet}
			<DataTable
				label={t(`longStay.group.${g.id}`)}
				rows={g.keys}
				rowKey={(k) => k}
				columns={[
					{ id: 'rule', label: t('longStay.rule'), value: (k: string) => t(`longStay.field.${k}`), priority: 'main' },
					{ id: 'value', label: t('longStay.value'), value: (k: string) => shown(k, rules!.values) },
					{ id: 'pack', label: t('longStay.packDefault'), value: (k: string) => shown(k, rules!.defaults) }
				]}
			>
				{#snippet cell(k, column)}
					{#if column.id === 'pack'}
						{#if rules!.changed.includes(k)}<span class="pack"><span class="small-only">{t('longStay.packDefault')}:</span> {column.value(k)}</span>{:else}<span class="muted">{t('longStay.packSame')}</span>{/if}
						{#if rules!.changed.includes(k)}<StatusBadge tone="info">{t('longStay.changed')}</StatusBadge>{/if}
					{:else}
						<span>{column.value(k)}</span>
					{/if}
				{/snippet}
			</DataTable>
		</Section>
	{/each}

	<MeterPrices />

	<Section title={t('longStay.tax.title')} note={t('longStay.tax.unchecked')}>
		{#snippet actions()}<Button onclick={() => openRule(null)}>{t('longStay.tax.add')}</Button>{/snippet}
		<p class="muted">
			{place.country ? t('longStay.tax.yourPlaceIs', { place: [place.region, country(place.country)].filter(Boolean).join(', ') }) : t('longStay.tax.noPlace')}
		</p>
		{#if yours.length}
			<SectionTitle title={t('longStay.tax.yours')} level={3} />
			{@render taxTable(t('longStay.tax.yours'), yours)}
		{/if}
		{#if others.length}
			{#if yours.length}
				<div><Button variant="quiet" onclick={() => (showOthers = !showOthers)}>{t(showOthers ? 'longStay.tax.hideOthers' : 'longStay.tax.showOthers', { count: others.length })}</Button></div>
			{:else}
				<SectionTitle title={t('longStay.tax.others')} level={3} />
			{/if}
			{#if showOthers || !yours.length}{@render taxTable(t('longStay.tax.others'), others)}{/if}
		{/if}
	</Section>
{/if}

{#snippet taxTable(label: string, rows: Tax[])}
	<div class="tax">
	<DataTable
		{label}
		{rows}
		rowKey={(r) => r.id}
		onopen={openRule}
		columns={[
			{ id: 'place', label: t('longStay.tax.place'), value: where, priority: 'main' },
			{ id: 'tax', label: t('longStay.tax.name'), value: (r: Tax) => r.taxName },
			{ id: 'effect', label: t('longStay.tax.effect'), value: (r: Tax) => t(`longStay.tax.summary.${r.effect}`, { after: after(r) }) },
			{ id: 'switch', label: t('longStay.tax.switch'), value: (r: Tax) => (r.active ? t('longStay.tax.on') : t('longStay.tax.off')), priority: 'status' }
		]}
	>
		{#snippet cell(r, column)}
			{#if column.id === 'tax'}
				<span class="lines">
					<span>{r.taxName}</span>
					{#if r.seeded && !r.verified}<span><StatusBadge tone="warning">{t('longStay.tax.unverified')}</StatusBadge></span>{/if}
					{#if r.changed}<small>{t('longStay.tax.changedFromSeed')}</small>{/if}
				</span>
			{:else if column.id === 'effect'}
				<span class="lines">
					<span>{column.value(r)}</span>
					<small>{t(r.agreement ? 'longStay.tax.agreementWaives' : 'longStay.tax.agreementNone')}</small>
					<small>{t(r.refund ? 'longStay.tax.refundYes' : 'longStay.tax.refundNo')}</small>
					{#if r.region && r.country === place.country && !place.region}<small>{t('longStay.tax.setRegion')}</small>{/if}
				</span>
			{:else if column.id === 'switch'}
				<span class="lines">
					<Switch label={`${r.taxName}, ${where(r)}`} checked={r.active} on={t('longStay.tax.on')} off={t('longStay.tax.off')} disabled={busy} onchange={(on) => flip(r, on)} />
					{#if r.activeFrom}<small>{t('longStay.tax.since', { date: formatDay(r.activeFrom) })}</small>{/if}
				</span>
			{:else}
				{column.value(r)}
			{/if}
		{/snippet}
	</DataTable>
	</div>
{/snippet}

<SidePanel title={t(`longStay.group.${group.id}`)} bind:open={groupOpen} dirty={groupOpen && JSON.stringify([draft, ticked]) !== opened}>
	{#if groupOpen}
		<form id="group-form" class="stack" onsubmit={saveGroup}>
			{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
			{#each group.keys as k (k)}
				<div class="lines">
					{#if k === 'waiveRoles' && !isOwner}
						<span>{t(`longStay.field.${k}`)}: {shown(k, rules!.values)}</span>
						<small>{t('longStay.waiveOwnerOnly')}</small>
					{:else if k === 'waiveRoles'}
						<Select label={t(`longStay.field.${k}`)} options={waiveChoices.map((id) => ({ id, label: roles(id.split(',')) }))} bind:value={draft[k]} />
					{:else if k in roleSets}
						<fieldset>
							<legend>{t(`longStay.field.${k}`)}</legend>
							{#each roleSets[k] as r (r)}<Checkbox label={roles([r])} bind:checked={ticked[k][r]} />{/each}
						</fieldset>
						{#if k === 'readingRoles'}<small>{t('longStay.frontDeskSees')}</small>{/if}
					{:else if k in choices}
						<Select label={t(`longStay.field.${k}`)} options={options(choices[k], 'longStay.choice')} bind:value={draft[k]} />
					{:else}
						<Field
							label={k === 'lateFeeFlat' ? t('longStay.lateFeeIn', { currency: rules!.currency }) : t(`longStay.field.${k}`)}
							inputmode={k === 'depositCovers' ? 'text' : k === 'lateFeeFlat' ? 'decimal' : 'numeric'}
							unit={k === 'lateFeeFlat' ? currencySymbol(rules!.currency) : unitOf[k] ? t(unitOf[k]) : undefined}
							format={k === 'lateFeeFlat' ? (v) => liveAmount(v, rules!.currency) : undefined}
							bind:value={draft[k]}
							error={parsed(k) === null ? t('longStay.bad') : undefined}
						/>
					{/if}
					<small>{t('longStay.packDefault')}: {shown(k, rules!.defaults)}</small>
					{#if (k !== 'waiveRoles' || isOwner) && JSON.stringify(parsed(k)) !== JSON.stringify(rules!.defaults[k])}
						<div><Button variant="quiet" onclick={() => usePack(k)}>{t('longStay.usePack')}</Button></div>
					{/if}
				</div>
			{/each}
		</form>
	{/if}
	{#snippet actions()}<Button type="submit" form="group-form" disabled={busy || !valid}>{t(`longStay.save.${group.id}`)}</Button>{/snippet}
</SidePanel>

<SidePanel title={editing ? editing.taxName : t('longStay.tax.add')} bind:open={ruleOpen} dirty={ruleOpen && JSON.stringify(form) !== before}>
	<form id="tax-form" class="stack" onsubmit={saveRule}>
		{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
		<Field label={t('longStay.tax.country')} bind:value={form.country} />
		<Field label={t('rules.region')} bind:value={form.region} />
		<Field label={t('longStay.tax.name')} bind:value={form.taxName} />
		<Field label={t('longStay.tax.appliesTo')} inputmode="numeric" unit={t('unit.nights')} bind:value={form.threshold} />
		<Select label={t('longStay.tax.unit')} options={options(['nights', 'months'], 'longStay.tax')} bind:value={form.unit} />
		<div class="lines" role="group" aria-label={t('longStay.tax.effect')}>
			<span>{t('longStay.tax.effect')}</span>
			<Segmented options={options(['exempt', 'reduced', 'cap_nights'], 'longStay.tax.effects')} bind:value={form.effect} />
		</div>
		<div class="lines" role="group" aria-label={t('longStay.tax.agreement')}>
			<span>{t('longStay.tax.agreement')}</span>
			<Segmented options={options(['no', 'yes'], 'longStay.tax.agreementChoice')} bind:value={form.agreement} />
		</div>
		<div class="lines" role="group" aria-label={t('longStay.tax.refund')}>
			<span>{t('longStay.tax.refund')}</span>
			<Segmented options={options(['no', 'yes'], 'longStay.tax.refundChoice')} bind:value={form.refund} />
		</div>
		{#if editing?.seeded}
			<p class="muted">{t('longStay.tax.source', { source: editing.source })}</p>
			<p class="muted">{t('longStay.tax.checkNote', { note: editing.note })}</p>
		{/if}
		{#if editing?.changed}<div><Button variant="quiet" disabled={busy} onclick={useSeed}>{t('longStay.tax.useSeed')}</Button></div>{/if}
	</form>
	{#snippet actions()}<Button type="submit" form="tax-form" disabled={busy || !ruleValid}>{t('longStay.tax.save')}</Button>{/snippet}
</SidePanel>

<Dialog
	title={asking ? (rival ? t('longStay.tax.alreadyOn', { place: where(asking), tax: asking.taxName }) : t('longStay.tax.turnOnTitle', { tax: asking.taxName })) : ''}
	bind:open={askOpen}
>
	{#if asking}
		{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
		<p>{rival ? t('longStay.tax.replace') : t(`longStay.tax.consequence.${asking.effect}`, { tax: asking.taxName, after: after(asking), threshold: asking.threshold })}</p>
	{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (askOpen = false)}>{t('common.cancel')}</Button>
		<Button disabled={busy} onclick={turnOn}>{t(rival ? 'longStay.tax.turnOtherOff' : 'longStay.tax.turnOn')}</Button>
	{/snippet}
</Dialog>

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.lines {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: var(--gap-tight);
	}
	small,
	.muted {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.muted {
		margin: 0;
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		font: var(--font-label);
	}
	/* The place opens the rule, so it needs a full touch target. */
	.tax :global(button.open) {
		min-block-size: var(--control-height);
	}
	.pack {
		color: var(--color-text-muted);
	}
	.small-only,
	.hidden {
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
