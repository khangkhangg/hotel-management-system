<script lang="ts">
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { addDays, formatDay, rangeDays, daysBetween } from '#lib/booking/dates.ts';
	import { fullMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { allergenLabel, allergenText, type Dish, type Package, type Part } from '#lib/meals/dishes.ts';
	import { session } from '#lib/session.svelte.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DietFields from '#lib/meals/DietFields.svelte';
	import { dietAnswer, dietDraft, dietUnfinished, type Diet, type DietDraft } from '#lib/meals/diet.ts';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Props = { id: string; canAdd: boolean; roomId: string | null; roomTypeId: string; roomNumber: string; guests: number; currency: string; onchange?: () => void; names?: string[] };
	let { names = $bindable([]), id, canAdd, roomId, roomTypeId, roomNumber, guests, currency, onchange }: Props = $props();

	type Order = {
		date: string; slot: string; packageName: string; status: string; source: string; enteredBy: string; lateReason: string; amount: number;
		dishes: { name: string; portions: number }[]; orderIds: string[];
	};
	type Conflict = { person: number; date: string; slot: string; dishName: string; allergens: string[]; unrecorded: boolean };
	$effect(() => { names = [...new Set(meals?.orders.map((o) => o.packageName) ?? [])]; });
	let meals = $state<{ from: string; to: string; orders: Order[]; diet?: Diet[]; conflicts?: Conflict[]; allergens?: string[]; included?: string[] } | null>(null);
	let loadMessage = $state('');
	async function load() {
		loadMessage = '';
		try {
			meals = await api.get(`/api/reservations/${id}/meals`);
		} catch (e) {
			loadMessage = errorText(e);
		}
	}
	$effect(() => {
		void load();
	});

	const money = (n: number) => fullMoney(n, currency);
	const slotName = (slot: string) => t(`meals.slot.${slot}`);

	let adding = $state(false);
	let addForm = $state<HTMLFormElement>();
	// The form opens below the fold of a long booking panel, so it is brought into view.
	$effect(() => { if (adding) addForm?.scrollIntoView?.({ block: 'nearest' }); });
	let packages = $state<Package[]>([]);
	let dishes = $state<Dish[]>([]);
	let date = $state('');
	let slot = $state('breakfast');
	let packageId = $state('');
	let counts = $state<Record<string, string>>({});
	let many = $state('');
	let lateReason = $state('');
	let late = $state(false);
	let message = $state('');
	let saving = $state(false);
	let key = '';

	const dates = $derived(meals ? rangeDays(meals.from, daysBetween(meals.from, meals.to) + 1) : []);
	const offered = $derived(packages.filter((p) => p.active && (p.priceModel !== 'included' || meals?.included?.includes(p.id)) && (!p.mealSlot || p.mealSlot === slot)));
	const pkg = $derived(offered.find((p) => p.id === packageId));
	const choices = $derived(pkg?.parts.filter((p): p is Part & { dishId: string } => p.choice > 0 && p.dishId !== null) ?? []);
	const portions = $derived(
		choices.length ? choices.filter((p) => p.choice === choices[0].choice).reduce((sum, p) => sum + (Number(counts[p.dishId]) || 0), 0) : Number(many) || 0
	);
	const inStay = $derived(!!pkg && !!meals?.included?.includes(pkg.id));
	let free = $state(true);
	const asIncluded = $derived(inStay && (free || pkg?.priceModel === 'included'));
	const total = $derived((pkg?.price ?? 0) * portions);
	const allergens = (dishId: string) => {
		const dish = dishes.find((d) => d.id === dishId);
		return dish ? t('meals.order.allergens', { list: allergenText(dish) }) : '';
	};

	async function start() {
		message = '';
		const tomorrow = addDays(session.today, 1);
		date = [tomorrow, session.today].find((d) => dates.includes(d)) ?? dates[0] ?? '';
		packageId = lateReason = '';
		late = false;
		key = crypto.randomUUID();
		try {
			const [list, menu] = await Promise.all([
				api.get<Package[]>(`/api/meals/packages?${roomId ? `room=${roomId}` : `roomType=${roomTypeId}`}`),
				api.get<{ dishes: Dish[] }>('/api/meals/dishes')
			]);
			packages = list;
			dishes = menu.dishes;
			adding = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	function choose(chosen: string) {
		free = true;
		many = String(guests);
		const parts = offered.find((p) => p.id === chosen)?.parts.filter((p) => p.choice > 0) ?? [];
		counts = Object.fromEntries(parts.map((p) => [p.dishId, p.isDefault ? String(guests) : '0']));
	}

	const answer = (d: Diet) => (d.status === 'allergens' ? d.allergens.map(allergenLabel).join(', ') : t(`meals.diet.${d.status}`));
	const warning = (c: Conflict) =>
		t(c.unrecorded ? 'meals.diet.unrecorded' : 'meals.diet.contains', { n: c.person, dish: c.dishName, list: c.allergens.map(allergenLabel).join(', '), when: `${formatDay(c.date)}, ${slotName(c.slot)}` });

	// A cancelled meal can still be on the bill, as the late or no-show charge. Staff keep it or reverse it.
	let review = $state<Order | null>(null);
	let choice = $state('keep');
	let reason = $state('');
	let reviewMessage = $state('');

	function ask(order: Order) {
		review = order;
		choice = 'keep';
		reason = reviewMessage = '';
	}

	async function saveReview(event: SubmitEvent) {
		event.preventDefault();
		reviewMessage = '';
		saving = true;
		try {
			await api.post(`/api/reservations/${id}/meals/charge`, { orderIds: review?.orderIds, reverse: choice === 'reverse', reason });
			review = null;
			await load();
			onchange?.();
		} catch (e) {
			reviewMessage = errorText(e);
		} finally {
			saving = false;
		}
	}

	// A meal that is not served yet can be cancelled here: its folio line is voided. After the cut-off the server asks for a reason.
	let cancelling = $state<Order | null>(null);
	let cancelOpen = $state(false);
	let cancelLate = $state(false);
	let cancelReason = $state('');
	let cancelFailed = $state('');
	async function cancelMeal() {
		cancelFailed = '';
		saving = true;
		try {
			for (const o of cancelling!.orderIds) await api.post(`/api/meals/orders/${o}/cancel`, ...(cancelLate ? [{ reason: cancelReason }] : []));
			cancelOpen = false;
			await load();
			onchange?.();
		} catch (e) {
			cancelLate ||= e instanceof ApiError && e.code === 'late';
			cancelFailed = errorText(e);
		} finally {
			saving = false;
		}
	}

	// One line for the whole party when every guest gave the same answer.
	const dietSummary = (rows: Diet[]) =>
		rows.length > 1 && rows.every((d) => answer(d) === answer(rows[0]))
			? t('meals.diet.all', { n: rows.length, answer: answer(rows[0]) })
			: rows.map((d) => t('meals.diet.line', { n: d.person, answer: answer(d) })).join('; ');
	let draft = $state<DietDraft[] | null>(null);
	let dietMessage = $state('');

	function editDiet() {
		dietMessage = '';
		draft = (meals?.diet ?? []).map((d) => dietDraft(d, meals?.allergens ?? []));
	}

	async function saveDiet(event: SubmitEvent) {
		event.preventDefault();
		dietMessage = '';
		saving = true;
		// Only the answers that changed are sent, so the others keep who confirmed them.
		const people = (draft ?? [])
			.map(dietAnswer)
			.filter((p, i) => p.status !== meals?.diet?.[i].status || p.allergens.join() !== meals?.diet?.[i].allergens.join());
		try {
			await api.put(`/api/reservations/${id}/diet`, { people });
			draft = null;
			await load();
			onchange?.();
		} catch (e) {
			dietMessage = errorText(e);
		} finally {
			saving = false;
		}
	}

	// The desk is told as soon as the meal and date are chosen that ordering has closed, so the reason is asked for up front.
	$effect(() => {
		if (!adding || !packageId) return;
		const [d, sl, p] = [date, slot, packageId];
		api.get<{ late: boolean }>(`/api/reservations/${id}/meals/late?packageId=${p}&slot=${sl}&date=${d}`)
			.then((r) => { if (date === d && slot === sl && packageId === p) late = r.late; })
			.catch(() => {});
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		saving = true;
		try {
			const sent = await api.post<{ waiting?: boolean } | undefined>(`/api/reservations/${id}/meals`, {
				packageId, slot, dates: [date], portions, dishes: choices.map((p) => ({ dishId: p.dishId, portions: Number(counts[p.dishId]) || 0 })), lateReason, key, ...(asIncluded ? { included: true } : {})
			});
			if (sent?.waiting) toasts.show(t('meals.order.waits'));
			adding = false;
			await load();
			onchange?.();
		} catch (e) {
			late ||= e instanceof ApiError && e.code === 'late';
			message = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<PanelSection title={t('tabs.meals')}>
	{#snippet action()}{#if canAdd && !adding}<Button variant="secondary" icon="plus" onclick={start}>{t('meals.order.add')}</Button>{/if}{/snippet}
	<LoadState loaded={meals !== null} message={loadMessage} what={t('tabs.meals')} onretry={load} rows={1} />
	{#if meals}
		{#if !meals.orders.length}<p class="muted">{t('meals.order.none')}</p>{/if}
		<ul>
			{#each meals.orders as order, i (i)}
				<li>
					<span class="what">
						<b>{formatDay(order.date)}, {slotName(order.slot)}</b>
						<span>{order.dishes.map((d) => t(d.portions === 1 ? 'meals.order.portion1' : 'meals.order.portionN', { name: d.name, n: d.portions })).join('; ')}</span>
						{#if order.enteredBy}<small class="muted">{t('meals.order.by', { name: order.enteredBy })}</small>{/if}
						{#if order.lateReason}<small class="muted">{order.lateReason}</small>{/if}
					</span>
					<span class="end">
						<span class="amt">
							{#if order.lateReason}<StatusBadge tone="warning">{t('meals.order.late')}</StatusBadge>{/if}
							{#if order.status !== 'ordered'}<StatusBadge tone="neutral">{t(`meals.order.status.${order.status}`)}</StatusBadge>{/if}
							{#if order.amount}<strong>{money(order.amount)}</strong>{/if}
						</span>
						{#if order.status === 'ordered' && order.source !== 'offer' && order.orderIds?.length}<Button variant="secondary" onclick={() => { cancelling = order; cancelLate = false; cancelReason = cancelFailed = ''; cancelOpen = true; }}>{t('meals.order.cancelMeal')}</Button>{/if}
						{#if order.status === 'cancelled' && order.amount > 0}<Button variant="secondary" onclick={() => ask(order)}>{t('meals.charge.review')}</Button>{/if}
					</span>
				</li>
			{/each}
		</ul>
		{#if review}
			<form onsubmit={saveReview}>
				<h4>{t('meals.charge.title', { date: formatDay(review.date), slot: slotName(review.slot) })}</h4>
				<p>{review.dishes.map((d) => `${d.name} ${d.portions}`).join(', ')}. {t('meals.charge.is', { amount: money(review.amount) })}</p>
				<Segmented options={['keep', 'reverse'].map((c) => ({ id: c, label: t(`meals.charge.${c}`) }))} bind:value={choice} />
				{#if choice === 'reverse'}<Field label={t('meals.charge.reason')} bind:value={reason} />{/if}
				<p class="muted">{t('meals.charge.after', { amount: money(choice === 'keep' ? review.amount : 0) })}</p>
				{#if reviewMessage}<p class="error" role="alert">{reviewMessage}</p>{/if}
				<div class="actions">
					<Button variant="quiet" onclick={() => (review = null)}>{t('common.cancel')}</Button>
					<Button type="submit" disabled={saving || (choice === 'reverse' && !reason.trim())}>{t(`meals.charge.${choice}Save`, { amount: money(review.amount) })}</Button>
				</div>
			</form>
		{/if}
		{#if meals.diet?.length}
			<h4>{t('meals.diet.title')}</h4>
			{#each meals.conflicts ?? [] as c, i (i)}<p class="error">{warning(c)}</p>{/each}
			{#if draft}
				<form onsubmit={saveDiet}>
					<DietFields people={draft} allergens={meals.allergens ?? []} />
					{#if dietMessage}<p class="error" role="alert">{dietMessage}</p>{/if}
					<div class="actions">
						<Button variant="quiet" onclick={() => (draft = null)}>{t('common.cancel')}</Button>
						<Button type="submit" disabled={saving || dietUnfinished(draft)}>{t('meals.diet.save')}</Button>
					</div>
				</form>
			{:else}
				<p class="diet">
					<span>{dietSummary(meals.diet)}</span>
					{#if canAdd}<Button variant="secondary" onclick={editDiet}>{t('meals.diet.editShort')}<span class="visually-hidden"> {t('meals.diet.title')}</span></Button>{/if}
				</p>
			{/if}
		{/if}
		{#if adding}
			<form bind:this={addForm} onsubmit={save}>
				<Select label={t('meals.order.date')} options={dates.map((d) => ({ id: d, label: formatDay(d) }))} bind:value={date} />
				<Segmented options={['breakfast', 'lunch', 'dinner'].map((s) => ({ id: s, label: slotName(s) }))} bind:value={slot} onchange={() => (packageId = '')} />
				<Select label={t('meals.order.package')} options={[{ id: '', label: t('meals.offer.choosePackage') }, ...offered.map((p) => ({ id: p.id, label: `${p.name}, ${t(`meals.priceLine.${p.priceModel}`, { price: money(p.price) })}` }))]} bind:value={packageId} onchange={choose} />
				{#if !offered.length}<p class="muted">{t('meals.order.noPackage')}</p>{/if}
				{#if pkg}
					{#each choices as part (part.dishId)}
						<div>
							<Field label={part.name} inputmode="numeric" bind:value={counts[part.dishId]} />
							<small class="muted">{allergens(part.dishId)}</small>
						</div>
					{:else}
						<Field label={t('meals.order.many')} inputmode="numeric" bind:value={many} />
						{#each pkg.parts as part, i (i)}
							{#if part.dishId}<small class="muted">{part.name}. {allergens(part.dishId)}</small>{/if}
						{/each}
					{/each}
					{#if inStay && pkg.priceModel !== 'included'}<Checkbox label={t('meals.order.included')} bind:checked={free} />{/if}
					{#if !asIncluded}<p>{t('meals.order.adds', { amount: money(total), room: roomNumber })}</p>{/if}
				{/if}
				{#if late}<p class="notice">{t('meals.order.closed')}</p><Field label={t('meals.order.lateReason')} bind:value={lateReason} />{/if}
				{#if message}<p class="error" role="alert">{message}</p>{/if}
				<div class="actions">
					<Button variant="quiet" onclick={() => (adding = false)}>{t('common.cancel')}</Button>
					<Button type="submit" disabled={saving || !pkg || portions < 1 || (late && !lateReason.trim())}>{asIncluded ? t('meals.order.saveChoice') : t(portions === 1 ? 'meals.order.save1' : 'meals.order.save', { n: portions, amount: money(total) })}</Button>
				</div>
			</form>
		{:else}
			{#if message}<p class="error" role="alert">{message}</p>{/if}
			
		{/if}
	{/if}
</PanelSection>

{#if cancelOpen}
<Dialog title={t('meals.orders.cancel', { name: cancelling?.packageName ?? '' })} bind:open={cancelOpen}>
	<p>{t('meals.orders.cancelText')}</p>
	{#if cancelLate}<Field label={t('meals.orders.lateReason')} bind:value={cancelReason} />{/if}
	{#if cancelFailed}<p class="error" role="alert">{cancelFailed}</p>{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (cancelOpen = false)}>{t('meals.orders.keep')}</Button>
		<Button disabled={saving} onclick={cancelMeal}>{t('meals.orders.confirmCancel')}</Button>
	{/snippet}
</Dialog>
{/if}

<style>
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		justify-content: space-between;
		gap: var(--gap-related);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.what,
	form {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	form {
		gap: var(--gap-related);
	}
	.what {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		min-inline-size: 0;
	}
	.end {
		display: flex;
		flex: none;
		flex-direction: column;
		align-items: flex-end;
		gap: var(--gap-tight);
	}
	/* The quiet buttons line their text up with the price above, not their padding. */
	.end :global(.button.quiet),
	.diet :global(.button.quiet) {
		margin-inline-end: calc(-1 * var(--space-4));
	}
	.amt {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-body-strong);
		font-variant-numeric: tabular-nums;
	}
	.diet {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		align-content: flex-start;
		gap: var(--gap-related);
	}
	h4 {
		margin: var(--gap-group) 0 0;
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
</style>
