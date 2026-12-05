<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { shrinkPhoto } from '#lib/photo.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { amountUnit, toAmount, toQuantity, type Dish } from './dishes.ts';

	type Line = { key: string; name: string; unit: string; buy: number; unitCost?: number; cost?: number };
	type Props = { lines: Line[]; names: string[]; costShown: boolean; waits?: Record<string, number>; open?: boolean; onsaved: () => void };
	let { lines, names, costShown, waits = {}, open = $bindable(false), onsaved }: Props = $props();

	type Row = Line & { bought: boolean; amount: string; paid: string; usePrice: boolean };
	let rows = $state<Row[]>([]);
	let buyer = $state('');
	let reason = $state('');
	let photo = $state<File | null>(null);
	let dishes = $state<Dish[]>([]);
	let key = '';
	let saved = $state(''); // the purchase's id once it is recorded, while its photo is still to send
	let saving = $state(false);
	let failed = $state('');

	const money = (n: number) => formatMoney(n, session.currency);

	$effect.pre(() => {
		if (!open) return;
		rows = lines
			.filter((l) => l.buy > 0)
			.map((l) => {
				// while a list waits, a held line opens at what may be bought now, and unticked when that is nothing
				const now = l.key in waits ? waits[l.key] : l.buy;
				const cost = l.cost === undefined || now === l.buy ? l.cost : Math.round((l.cost * (now || l.buy)) / l.buy);
				return { ...l, bought: now > 0, amount: toAmount(now || l.buy, l.unit), paid: cost === undefined ? '' : groupedAmount(cost, session.currency), usePrice: false };
			});
		buyer = reason = saved = failed = '';
		photo = null;
		key = crypto.randomUUID();
		// the dishes only show what a new price would do, so recording goes on without them
		if (costShown) api.get<{ dishes: Dish[] }>('/api/meals/dishes').then((r) => (dishes = r.dishes), () => (dishes = []));
	});

	const typed = (r: Row) => ({ quantity: toQuantity(r.amount, r.unit), paid: parseMoney(r.paid, session.currency) });
	const chosen = $derived(rows.filter((r) => r.bought));
	const total = $derived(chosen.reduce((sum, r) => sum + (typed(r).paid ?? 0), 0));
	// buying more of a held line than may be bought now needs a reason, which goes to the owner
	const early = $derived(chosen.some((r) => r.key in waits && (typed(r).quantity ?? 0) > waits[r.key]));
	const ready = $derived(!!buyer && (!early || !!reason.trim()) && chosen.length > 0 && chosen.every((r) => typed(r).quantity > 0 && typed(r).paid !== null));
	const percent = (from: number, to: number) => Math.round((Math.abs(to - from) / from) * 100);

	/** The price per unit paid, when the money differs from the list's price for that amount. */
	function newPrice(r: Row): number | null {
		const { quantity, paid } = typed(r);
		if (!r.bought || !r.unitCost || !quantity || paid === null || paid === Math.round((quantity * r.unitCost) / 1000)) return null;
		return Math.round((paid * 1000) / quantity);
	}
	const different = $derived(rows.some((r) => newPrice(r) !== null));

	// Only ingredients have a price to change. Package items are keyed "item:name".
	const changes = $derived(
		rows.flatMap((r) => {
			const price = newPrice(r);
			if (price === null || r.key.startsWith('item:')) return [];
			const moved = dishes.flatMap((d) => {
				if (d.cost === undefined || !d.lines.some((l) => l.ingredientId === r.key)) return [];
				const to = Math.round(d.lines.reduce((sum, l) => sum + l.quantity * (l.ingredientId === r.key ? price : (l.unitCost ?? 0)), 0) / 1000);
				return to === d.cost ? [] : [{ name: d.name, from: d.cost, to }];
			});
			return [{ row: r, price, moved }];
		})
	);

	async function save() {
		saving = true;
		failed = '';
		try {
			if (!saved) {
				const res = await api.post<{ id: string }>('/api/meals/purchases', {
					key,
					buyer,
					reason: different || early ? reason : '',
					lines: chosen.map((r) => ({
						key: r.key,
						name: r.name,
						expectedQuantity: r.buy,
						...typed(r),
						usePrice: r.usePrice && newPrice(r) !== null
					}))
				});
				saved = res.id;
			}
			if (photo) await api.post(`/api/meals/purchases/${saved}/photo`, await shrinkPhoto(photo));
			open = false;
			onsaved();
		} catch (e) {
			failed = saved ? t('meals.record.photoFailed', { error: errorText(e) }) : errorText(e);
		} finally {
			saving = false;
		}
	}

	// closing after the purchase is saved still has to refresh the list
	function closed() {
		if (saved) onsaved();
	}
</script>

<SidePanel title={t('meals.record.title')} bind:open onclose={closed} dirty={!saved && (!!buyer || !!reason || !!photo)}>
	{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
	{#if !names.length}
		<p>{t('meals.record.noNames')}</p>
	{:else if !saved && rows.length}
		<h3>{t('meals.record.buyer')}</h3>
		<Segmented options={names.map((n) => ({ id: n, label: n }))} bind:value={buyer} />
		<h3>{t('meals.record.check')}</h3>
		{#each rows as r (r.key)}
			<fieldset>
				<Checkbox label={r.name} bind:checked={r.bought} />
				{#if r.cost !== undefined}
					<p>{t('meals.record.expected', { amount: `${toAmount(r.buy, r.unit)} ${amountUnit(r.unit)}`, cost: money(r.cost) })}</p>
				{/if}
				{#if r.bought}
					<div class="row">
						<Field label={t('meals.record.amount', { name: r.name, unit: amountUnit(r.unit) })} inputmode="decimal" bind:value={r.amount} />
						<Field label={t('meals.record.paid', { name: r.name })} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={r.paid} />
					</div>
				{/if}
			</fieldset>
		{/each}
		{#each changes as { row, price, moved } (row.key)}
			<div class="change">
				<p>
					<strong>{t(price > row.unitCost! ? 'meals.record.up' : 'meals.record.down', { name: row.name, price: money(price), unit: t(`meals.unit.${row.unit}`), percent: percent(row.unitCost!, price) })}</strong>
				</p>
				<p>{t('meals.record.listPrice', { price: money(row.unitCost!), unit: t(`meals.unit.${row.unit}`) })}</p>
				<Checkbox label={t('meals.record.usePrice', { name: row.name })} bind:checked={row.usePrice} />
				{#each moved as d (d.name)}
					<p>{t(d.to > d.from ? 'meals.record.dishUp' : 'meals.record.dishDown', { dish: d.name, from: money(d.from), to: money(d.to), percent: percent(d.from, d.to) })}</p>
				{/each}
			</div>
		{/each}
		<label class="photo">{t('meals.record.photo')}<input type="file" accept="image/png,image/jpeg,image/webp" capture="environment" onchange={(e) => (photo = e.currentTarget.files?.[0] ?? null)} /></label>
		{#if early || different}<Field label={t(early ? 'meals.record.whyEarly' : 'meals.record.why')} bind:value={reason} />{/if}
		<p class="total">{t('meals.record.total', { total: money(total) })}</p>
	{/if}
	{#snippet actions()}
		<!-- before the first opening there is nothing to total -->
		{#if rows.length}
			{#if !saved && !buyer}<span class="why">{t('meals.record.needBuyer')}</span>{/if}
		<Button variant="quiet" onclick={() => ((open = false), closed())}>{t(saved ? 'common.close' : 'common.cancel')}</Button>
			<Button disabled={saving || (!saved && !ready)} onclick={save}>
				{saved ? t('meals.record.photoAgain') : t('meals.record.save', { total: money(total) })}
			</Button>
		{/if}
	{/snippet}
</SidePanel>

<style>
	.why {
		color: var(--color-text-muted);
		margin-inline-end: auto;
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-title);
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
	}
	fieldset p {
		color: var(--color-text-muted);
	}
	.row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		align-items: end;
		gap: var(--gap-related);
	}
	.change {
		padding: var(--pad-card);
		border-radius: var(--radius-control);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	.photo {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		font: var(--font-label);
	}
	.photo input {
		min-block-size: var(--control-height);
	}
	.total {
		font: var(--font-title);
	}
	.failed {
		color: var(--color-status-danger-fg);
	}
</style>
