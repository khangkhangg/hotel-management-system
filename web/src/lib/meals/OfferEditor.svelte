<script lang="ts">
	import { onDestroy, untrack } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import type { Offer, OfferPlan, Package } from '#lib/meals/dishes.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Props = { offer: Offer | null; plans: OfferPlan[]; packages: Package[]; onclose: () => void; onsaved: () => void };
	let { offer, plans, packages, onclose, onsaved }: Props = $props();

	// The editor edits a copy, so a reload of the list behind it changes nothing typed here.
	const start = untrack(() => offer);
	const money = (n: number) => formatMoney(n, session.currency);
	const names = untrack(() => [...new Set(plans.map((p) => p.name))]);
	// shortcut: an offer saved through the API with plans of 2 names shows the first one, until the screen needs mixed plans
	const first = untrack(() => plans.find((p) => start?.ratePlanIds.includes(p.id)));

	let name = $state(start?.name ?? '');
	let planName = $state(first?.name ?? names[0] ?? '');
	let off = $state<string[]>(untrack(() => (start ? plans.filter((p) => p.name === planName && !start.ratePlanIds.includes(p.id)).map((p) => p.roomTypeId) : [])));
	let priceModel = $state(start?.priceModel ?? 'person_night');
	let price = $state(start ? groupedAmount(start.addedPrice, untrack(() => session.currency)) : '');
	let saleFrom = $state(start?.saleFrom ?? '');
	let saleTo = $state(start?.saleTo ?? '');
	let minNights = $state(String(start?.minNights ?? 1));
	let onSale = $state(start?.onSale ?? true);
	let description = $state(start?.description ?? '');
	let items = $state(start?.items.map((i) => ({ ...i })) ?? []);
	let adding = $state('');

	const ofPlan = $derived(plans.filter((p) => p.name === planName));
	const chosen = $derived(ofPlan.filter((p) => !off.includes(p.roomTypeId)));
	const packageName = (id: string) => packages.find((p) => p.id === id)?.name ?? '';
	function addPackage(id: string) {
		if (id) items.push({ packageId: id, day: priceModel === 'person_night' ? 'every' : 'arrival', time: '' });
		adding = '';
	}

	const nights = $derived(priceModel === 'stay' ? Number(minNights) || 1 : 1);
	const added = $derived((parseMoney(price, session.currency) ?? 0) * nights);
	// The cost is unknown, not lower, while a package has a dish with no price.
	const cost = $derived.by(() => {
		let sum = 0;
		for (const item of items) {
			const each = packages.find((p) => p.id === item.packageId)?.cost;
			if (each === undefined) return null;
			sum += each * (item.day === 'every' ? nights : 1);
		}
		return sum;
	});
	const example = $derived(chosen.find((p) => p.price !== null));
	const cancellation = $derived.by(() => {
		const p = chosen[0];
		if (!p) return '';
		if (p.penalty === 'none') return t('meals.offer.cancelFree', { plan: p.name });
		return t('meals.offer.cancel', { plan: p.name, days: p.freeCancelDays ?? 0, charge: t(`meals.offer.charge.${p.penalty}`) });
	});

	// a manager's price under the floor waits for the owner. The server decides; this only says so before Save
	let floor = $state<number | null>(null);
	if (session.effectiveRole === 'manager') {
		api.get<{ rules: { kind: string; percent: number | null }[] }>('/api/meals/budget').then(
			(b) => (floor = b.rules.find((r) => r.kind === 'margin')?.percent ?? null),
			() => {}
		);
	}
	const below = $derived(floor !== null && cost !== null && added > 0 && onSale && (added - cost) * 100 < floor * added);

	let message = $state('');
	let photo = $state<File | null>(null);
	let photoUrl = $state('');
	if (start?.hasPhoto) {
		api.get<Blob>(`/api/meals/offers/${start.id}/photo`).then(
			(blob) => (photoUrl = URL.createObjectURL(blob)),
			(e) => (message = errorText(e))
		);
	}
	onDestroy(() => photoUrl && URL.revokeObjectURL(photoUrl));

	let saving = $state(false);
	// A new offer keeps its id after the first save, so a failed photo does not add it twice.
	let id = start?.id ?? '';
	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		const cents = parseMoney(price, session.currency);
		if (cents === null) {
			message = t('meals.package.badAmount');
			return;
		}
		const body = {
			name, ratePlanIds: chosen.map((p) => p.id), addedPrice: cents, priceModel, saleFrom, saleTo, minNights: Number(minNights), onSale, description,
			items: $state.snapshot(items)
		};
		saving = true;
		try {
			let sent: { id?: string; waiting?: boolean } | undefined;
			if (id) sent = await api.put(`/api/meals/offers/${id}`, body);
			else id = (sent = await api.post<{ id: string; waiting?: boolean }>('/api/meals/offers', body)).id!;
			if (sent?.waiting) toasts.show(t('meals.package.sentToOwner'));
			if (photo) await api.post(`/api/meals/offers/${id}/photo`, photo);
			onsaved();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<nav class="crumb" aria-label={t('extras.tab.offers')}>
	<Button variant="quiet" onclick={onclose}>{t('extras.tab.offers')}</Button>
	<span aria-hidden="true">/</span>
	<h1>{start?.name ?? t('meals.offer.new')}</h1>
</nav>

<form id="offer" class="stack" onsubmit={save}>
	<Section title={t('meals.offer.what')}>
		{#snippet children()}
			<div class="grid">
				<Field label={t('meals.package.name')} bind:value={name} />
				<Select label={t('meals.offer.plan')} options={names.map((n) => ({ id: n, label: n }))} bind:value={planName} onchange={() => (off = [])} />
				<Field label={t('meals.package.description')} bind:value={description} />
				<label class="photo">{t('meals.dish.photo')}<input type="file" accept="image/png,image/jpeg,image/webp" onchange={(e) => (photo = e.currentTarget.files?.[0] ?? null)} /></label>
			</div>
			<div class="checks">
				{#each ofPlan as p (p.id)}<Checkbox label={p.roomType} bind:checked={() => !off.includes(p.roomTypeId), (v) => (off = v ? off.filter((x) => x !== p.roomTypeId) : [...off, p.roomTypeId])} />{/each}
			</div>
		{/snippet}
	</Section>

	<Section title={t('meals.offer.packages')}>
		{#snippet children()}
			{#each items as item, i (item)}
				<fieldset class="item">
					<legend>{packageName(item.packageId)}</legend>
					<div class="grid">
						<Select label={t('meals.offer.howOften')} options={['every', 'arrival'].map((d) => ({ id: d, label: t(`meals.offer.day.${d}`) }))} bind:value={item.day} />
						<Field label={t('meals.offer.time')} type="time" bind:value={item.time} />
						<div class="remove"><Button variant="quiet" icon="close" onclick={() => items.splice(i, 1)}>{t('meals.dish.remove', { name: packageName(item.packageId) })}</Button></div>
					</div>
				</fieldset>
			{/each}
			<div class="grid">
				<Select label={t('meals.offer.addPackage')} options={[{ id: '', label: t('meals.offer.choosePackage') }, ...packages.map((p) => ({ id: p.id, label: p.name }))]} bind:value={adding} onchange={addPackage} />
			</div>
		{/snippet}
	</Section>

	<Section title={t('meals.offer.price')}>
		{#snippet children()}
			<Segmented options={['person_night', 'stay'].map((m) => ({ id: m, label: t(`meals.priceModel.${m}`) }))} bind:value={priceModel} />
			<div class="grid">
				<Field label={t('meals.offer.added')} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={price} />
				<Field label={t('meals.offer.saleFrom')} type="date" bind:value={saleFrom} />
				<Field label={t('meals.offer.saleTo')} type="date" bind:value={saleTo} />
				<Field label={t('meals.offer.minNights')} inputmode="numeric" bind:value={minNights} />
			</div>
			<Switch label={t('meals.package.onSale')} checked={onSale} on={t('meals.package.onSale')} off={t('meals.package.offSale')} onchange={(v) => (onSale = v)} />
			<p class="muted">{t('meals.offer.tax')}</p>
		{/snippet}
	</Section>

	{#if example?.price != null}
		<Section title={t('meals.offer.example')}>
			{#snippet children()}
				<p>{t(nights === 1 ? 'meals.offer.guestPays' : 'meals.offer.guestPaysNights', { n: nights, type: example.roomType, total: money(example.price! * nights + added) })}</p>
				{#if cost !== null}
					<p>{t('meals.offer.packageCost', { cost: money(cost) })}</p>
				{/if}
				<p class="muted">{cancellation}</p>
			{/snippet}
		</Section>
	{/if}
</form>

{#if below}<p class="error" role="status">{t('meals.offer.underFloor', { floor: floor! })}</p>{/if}
{#if message}<p class="error" role="alert">{message}</p>{/if}
<footer>
	<span class="sums">
		{#if cost === null}<span>{t('meals.dish.noPrice')}</span>
		{:else if added}<span>{t('meals.offer.margin', { amount: money(added - cost), pct: Math.floor(((added - cost) * 100) / added) })}</span>{/if}
	</span>
	<Button variant="quiet" onclick={onclose}>{t('common.cancel')}</Button>
	<Button type="submit" form="offer" disabled={saving || !name.trim() || !items.length || !chosen.length}>{t(below ? 'meals.offer.sendOwner' : 'meals.offer.save')}</Button>
</footer>

<style>
	.crumb,
	.checks,
	.sums,
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--gap-related);
	}
	.crumb {
		align-items: center;
	}
	h1 {
		margin: 0;
		font: var(--font-heading);
		overflow-wrap: anywhere;
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
		align-items: end;
	}
	.photo {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		font: var(--font-label);
	}
	.photo input {
		min-block-size: var(--control-height);
		max-inline-size: 100%;
	}
	.item {
		margin: 0;
		padding: var(--space-2) 0;
		border: 0;
		border-block-end: var(--border-width) solid var(--color-divider);
		min-inline-size: 0;
	}
	legend {
		padding: 0;
		font: var(--font-body-strong);
	}
	p {
		margin: 0;
	}
	.muted {
		color: var(--color-text-muted);
	}
	.error {
		color: var(--color-status-danger-fg);
	}
	footer {
		align-items: center;
		justify-content: flex-end;
	}
	.sums {
		margin-inline-end: auto;
	}
</style>
