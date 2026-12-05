<script lang="ts">
	import { onDestroy, untrack } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import type { Dish, Package } from '#lib/meals/dishes.ts';
	import { session } from '#lib/session.svelte.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Switch from '#lib/ui/Switch.svelte';

	type Props = { pkg: Package | null; dishes: Dish[]; onclose: () => void; onsaved: () => void };
	let { pkg, dishes, onclose, onsaved }: Props = $props();

	// The editor edits a copy, so a reload of the list behind it changes nothing typed here.
	const start = untrack(() => pkg);
	const currency = $derived(session.currency);
	const money = (n: number) => formatMoney(n, currency);
	const text = (n: number | null | undefined) => (n === null || n === undefined ? '' : String(n));

	let name = $state(start?.name ?? '');
	let category = $state(start?.category ?? 'breakfast');
	let priceModel = $state(start?.priceModel ?? 'order');
	let price = $state(start?.price ? groupedAmount(start.price, untrack(() => session.currency)) : '');
	let active = $state(start?.active ?? true);
	let mealSlot = $state(start?.mealSlot ?? 'breakfast');
	let cutoff = $state(text(start?.cutoffHours));
	let notice = $state(text(start?.noticeHours));
	let description = $state(start?.description ?? '');
	let staffOwner = $state(start?.staffOwner ?? '');
	let setupNote = $state(start?.setupNote ?? '');
	let needsApproval = $state(start?.needsApproval ?? false);
	let dailyLimit = $state(text(start?.dailyLimit));
	const occasion = $derived(category === 'birthday' || category === 'anniversary');
	let staff = $state<{ id: string; name: string; role: string }[]>([]);
	// The reminder and Done are on the desk's Today, so only desk roles are offered.
	api.get<typeof staff>('/api/colleagues?q=').then(
		(list) => (staff = (list ?? []).filter((c) => ['owner', 'manager', 'front_desk'].includes(c.role))),
		(e) => (message = errorText(e))
	);
	let day = $state(start?.parts[0]?.day ?? 'chosen');

	// A slot is one part, or a "pick 1 of" with several choices of which one is the default.
	type Option = { dishId: string | null; name: string; cost: string; quantity: string; vat: string };
	type Slot = { key: number; pick: boolean; chosen: number; share: string; options: Option[] };
	let nextKey = 0;
	function fromParts(): Slot[] {
		const slots: Slot[] = [];
		const groups = new Map<number, Slot>();
		for (const p of start?.parts ?? []) {
			const option = {
				dishId: p.dishId, name: p.name, quantity: String(p.quantity), vat: text(p.vatPercent),
				cost: p.dishId || p.cost === undefined ? '' : groupedAmount(p.cost, session.currency)
			};
			let slot = p.choice ? groups.get(p.choice) : undefined;
			if (!slot) {
				slot = { key: nextKey++, pick: p.choice > 0, chosen: 0, share: String(p.priceShare), options: [] };
				slots.push(slot);
				groups.set(p.choice, slot);
			}
			if (p.isDefault) {
				slot.chosen = slot.options.length;
				slot.share = String(p.priceShare);
			}
			slot.options.push(option);
		}
		return slots;
	}
	let slots = $state(untrack(fromParts));

	const option = (dishId: string | null): Option => ({ dishId, name: dishes.find((d) => d.id === dishId)?.name ?? '', cost: '', quantity: '1', vat: '' });
	function add(pick: boolean, dishId?: string | null) {
		slots.push({ key: nextKey++, pick, chosen: 0, share: '', options: dishId === undefined ? [] : [option(dishId)] });
	}
	// The add selects go back to their placeholder after each choice.
	let adding = $state('');
	function addDish(id: string) {
		if (id) add(false, id);
		adding = '';
	}
	function addChoice(slot: Slot, id: string) {
		if (id) slot.options.push(option(id));
		adding = '';
	}
	const dishOptions = (placeholder: string) => [
		{ id: '', label: placeholder },
		...dishes.filter((d) => d.inUse).map((d) => ({ id: d.id, label: d.cost === undefined ? d.name : t('meals.package.dishEach', { name: d.name, cost: money(d.cost) }) }))
	];

	const unitCost = (o: Option) => (o.dishId ? dishes.find((d) => d.id === o.dishId)?.cost : (parseMoney(o.cost, currency) ?? undefined));
	// The cost is unknown, not lower, while a dish has no price.
	const cost = $derived.by(() => {
		let sum = 0;
		for (const slot of slots) {
			const o = slot.options[slot.chosen];
			if (!o) continue;
			const each = unitCost(o);
			if (each === undefined) return null;
			sum += each * (Number(o.quantity) || 0);
		}
		return sum;
	});
	const cents = $derived(priceModel === 'included' ? 0 : parseMoney(price, currency));
	// One part takes the whole price, so its share is not asked for.
	const shareOf = (slot: Slot) => (slots.length === 1 ? 100 : Number(slot.share) || 0);
	const shares = $derived(slots.reduce((sum, slot) => sum + shareOf(slot), 0));

	let rooms = $state<{ id: string; number: string }[]>([]);
	let types = $state<{ id: string; name: string }[]>([]);
	let scope = $state(start?.roomIds.length ? 'rooms' : start?.roomTypeIds.length ? 'types' : 'all');
	let roomIds = $state([...(start?.roomIds ?? [])]);
	let typeIds = $state([...(start?.roomTypeIds ?? [])]);
	const toggle = (list: string[], id: string, on: boolean) => (on ? [...list, id] : list.filter((x) => x !== id));
	let message = $state('');
	Promise.all([api.get<{ id: string; name: string }[]>('/api/room-types'), api.get<{ id: string; number: string }[]>('/api/rooms')]).then(
		([a, b]) => ((types = a), (rooms = b)),
		(e) => (message = errorText(e))
	);

	let photo = $state<File | null>(null);
	let photoUrl = $state('');
	if (start?.hasPhoto) {
		api.get<Blob>(`/api/meals/packages/${start.id}/photo`).then(
			(blob) => (photoUrl = URL.createObjectURL(blob)),
			(e) => (message = errorText(e))
		);
	}
	onDestroy(() => photoUrl && URL.revokeObjectURL(photoUrl));

	let saving = $state(false);
	// A new package keeps its id after the first save, so a failed photo does not add it twice.
	let id = start?.id ?? '';
	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		const number = (s: string) => (s.trim() === '' ? null : Number(s));
		const items = slots.flatMap((s) => s.options).filter((o) => !o.dishId);
		if (cents === null || items.some((o) => parseMoney(o.cost, currency) === null)) {
			message = t('meals.package.badAmount');
			return;
		}
		const parts = slots.flatMap((slot, i) =>
			slot.options.map((o, at) => ({
				dishId: o.dishId,
				name: o.dishId ? '' : o.name,
				...(o.dishId ? {} : { cost: parseMoney(o.cost, currency) }),
				quantity: Number(o.quantity),
				day,
				choice: slot.pick ? i + 1 : 0,
				isDefault: slot.pick && at === slot.chosen,
				priceShare: shareOf(slot),
				vatPercent: number(o.vat)
			}))
		);
		const body = {
			name, category, priceModel, price: cents, active, mealSlot, cutoffHours: number(cutoff), noticeHours: number(notice), staffOwner: staffOwner || null, setupNote, needsApproval, dailyLimit: number(dailyLimit), description, parts,
			roomTypeIds: scope === 'types' ? $state.snapshot(typeIds) : [],
			roomIds: scope === 'rooms' ? $state.snapshot(roomIds) : []
		};
		saving = true;
		try {
			let sent: { id?: string; waiting?: boolean } | undefined;
			if (id) sent = await api.put(`/api/meals/packages/${id}`, body);
			else id = (sent = await api.post<{ id: string; waiting?: boolean }>('/api/meals/packages', body)).id!;
			if (sent?.waiting) toasts.show(t('meals.package.sentToOwner'));
			if (photo) await api.post(`/api/meals/packages/${id}/photo`, photo);
			onsaved();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	const choices = (prefix: string, ids: string[]) => ids.map((x) => ({ id: x, label: t(`${prefix}.${x || 'none'}`) }));
</script>

<nav class="crumb" aria-label={t('meals.package.tab')}>
	<Button variant="quiet" onclick={onclose}>{t('meals.package.tab')}</Button>
	<span aria-hidden="true">/</span>
	<h1>{start?.name ?? t('meals.package.new')}</h1>
</nav>

<form id="package" class="stack" onsubmit={save}>
	<Section title={t('meals.package.what')}>
		{#snippet children()}
			<div class="grid">
				<Field label={t('meals.package.name')} bind:value={name} />
				<Select label={t('meals.package.category')} options={choices('meals.category', ['breakfast', 'in_room', 'dining', 'lunch', 'birthday', 'anniversary', 'other'])} bind:value={category} />
				<Select label={t('meals.package.priceModel')} options={choices('meals.priceModel', ['order', 'person_night', 'stay', 'included'])} bind:value={priceModel} />
				{#if priceModel !== 'included'}<Field label={t('meals.package.price')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={price} />{/if}
				<Field label={t('meals.package.description')} bind:value={description} />
				<label class="photo">{t('meals.dish.photo')}<input type="file" accept="image/png,image/jpeg,image/webp" onchange={(e) => (photo = e.currentTarget.files?.[0] ?? null)} /></label>
			</div>
			{#if photoUrl}<img src={photoUrl} alt={name} />{/if}
			<Switch label={t('meals.package.onSale')} checked={active} on={t('meals.package.onSale')} off={t('meals.package.offSale')} onchange={(v) => (active = v)} />
		{/snippet}
	</Section>

	<Section title={t('meals.package.parts')}>
		{#snippet children()}
			{#each slots as slot, i (slot.key)}
				<fieldset class="slot">
					<legend>{t(slot.pick ? 'meals.package.pickPart' : 'meals.package.part', { n: i + 1 })}</legend>
					{#each slot.options as o, at (o)}
						<div class="option">
							{#if o.dishId}
								<b>{o.name}</b>
							{:else}
								<Field label={t('meals.package.itemName')} bind:value={o.name} />
								<Field label={t('meals.package.itemCost')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={o.cost} />
							{/if}
							<Field label={t('meals.package.quantity')} inputmode="numeric" bind:value={o.quantity} />
							<Field label={t('meals.package.vat')} inputmode="numeric" placeholder={t('meals.package.hotelRate')} bind:value={o.vat} />
							{#if slot.pick}
								<label class="default"><input type="radio" name={`default-${slot.key}`} checked={slot.chosen === at} onchange={() => (slot.chosen = at)} />{t('meals.package.default', { name: o.name })}</label>
								<Button variant="quiet" icon="close" iconOnly onclick={() => { slot.options.splice(at, 1); slot.chosen = 0; }}>{t('meals.dish.remove', { name: o.name })}</Button>
							{/if}
						</div>
					{/each}
					{#if slot.pick}
						<Select label={t('meals.package.addChoice')} options={dishOptions(t('meals.package.chooseDish'))} bind:value={adding} onchange={(v) => addChoice(slot, v)} />
					{/if}
					<div class="foot">
						{#if slots.length > 1}<Field label={t('meals.package.share')} inputmode="numeric" bind:value={slot.share} />{/if}
						<Button variant="quiet" onclick={() => slots.splice(i, 1)}>{t('meals.dish.remove', { name: (!slot.pick && slot.options[0]?.name) || t('meals.package.part', { n: i + 1 }) })}</Button>
					</div>
				</fieldset>
			{/each}
			<div class="adds">
				<Select label={t('meals.package.addDish')} options={dishOptions(t('meals.package.chooseDish'))} bind:value={adding} onchange={addDish} />
				<Button variant="secondary" icon="plus" onclick={() => add(false, null)}>{t('meals.package.addItem')}</Button>
				<Button variant="secondary" icon="plus" onclick={() => add(true)}>{t('meals.package.addPick')}</Button>
			</div>
			{#if slots.length}<p>{t('meals.package.shareTotal', { n: shares })}</p>{/if}
			<p class="muted">{t('meals.package.tax')}</p>
		{/snippet}
	</Section>

	<Section title={t('meals.package.when')}>
		{#snippet children()}
			<div class="grid">
				<Select label={t('meals.package.day')} options={choices('meals.packageDay', ['arrival', 'every', 'chosen'])} bind:value={day} />
				<Select label={t('meals.package.mealTime')} options={[{ id: '', label: t('meals.package.anyTime') }, ...['breakfast', 'lunch', 'dinner'].map((x) => ({ id: x, label: t(`meals.slot.${x}`) }))]} bind:value={mealSlot} />
				<Field label={t('meals.package.cutoff')} inputmode="numeric" placeholder={t('meals.package.mealCutoff')} bind:value={cutoff} />
				<Field label={t('meals.package.notice')} inputmode="numeric" bind:value={notice} />
				{#if priceModel !== 'included'}
					<Field label={t('meals.package.dailyLimit')} inputmode="numeric" bind:value={dailyLimit} />
					<Checkbox label={t('meals.package.needsApproval')} bind:checked={needsApproval} />
				{/if}
				{#if occasion}
					<Select label={t('meals.package.staffOwner')} options={[{ id: '', label: t('meals.package.noStaffOwner') }, ...staff.map((c) => ({ id: c.id, label: c.name }))]} bind:value={staffOwner} />
					<Field label={t('meals.package.setupNote')} bind:value={setupNote} />
				{/if}
			</div>
		{/snippet}
	</Section>

	<Section title={t('meals.package.rooms')}>
		{#snippet children()}
			<Segmented options={choices('meals.scope', ['all', 'types', 'rooms'])} bind:value={scope} />
			<div class="checks">
				{#if scope === 'types'}
					{#each types as x (x.id)}<Checkbox label={x.name} bind:checked={() => typeIds.includes(x.id), (on) => (typeIds = toggle(typeIds, x.id, on))} />{/each}
				{:else if scope === 'rooms'}
					{#each rooms as x (x.id)}<Checkbox label={x.number} bind:checked={() => roomIds.includes(x.id), (on) => (roomIds = toggle(roomIds, x.id, on))} />{/each}
				{/if}
			</div>
		{/snippet}
	</Section>
</form>

{#if message}<p class="error" role="alert">{message}</p>{/if}
<footer>
	<span class="sums">
		{#if cost !== null}
			<span>{t('meals.package.cost', { cost: money(cost) })}</span>
			{#if cents}<span>{t('extras.margin', { pct: Math.floor(((cents - cost) * 100) / cents) })}</span>{/if}
		{:else}
			<span>{t('meals.dish.noPrice')}</span>
		{/if}
	</span>
	<Button variant="quiet" onclick={onclose}>{t('common.cancel')}</Button>
	<Button type="submit" form="package" disabled={saving || !name.trim() || !slots.length}>{t('meals.package.save')}</Button>
</footer>

<style>
	.crumb,
	.adds,
	.foot,
	.option,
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
	img {
		inline-size: var(--field-min);
		border-radius: var(--radius-card);
	}
	.slot {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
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
	.option b {
		flex: 0 1 var(--field-min);
		align-self: center;
		overflow-wrap: anywhere;
	}
	.default {
		display: flex;
		align-items: center;
		gap: var(--gap-tight);
		min-block-size: var(--control-height);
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
