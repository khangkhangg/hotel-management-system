<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import { fullMoney } from '#lib/booking/money.ts';
	import { allergenLine, day, type Dish } from '#lib/guest/offers.ts';
	import Button from '#lib/ui/Button.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Lines = { name: string; portions: number }[];
	export type Meals = {
		on: boolean;
		currency: string;
		included: { date: string; slot: string; dishes: Lines }[];
		orders: { id: string; date: string; slot: string; name: string; dishes: Lines; amount: number; status: string; canCancel: boolean }[];
		menu: {
			packageId: string; name: string; description: string; price: number; perPerson: boolean; needsApproval: boolean; slot: string; from: string; to: string;
			dishes: Dish[]; choices: Dish[][]; items: string[]; days: { date: string; state: string }[];
		}[];
	};
	type Props = { token: string; data: Meals; locale: string; t: (key: string, params?: Record<string, string | number>) => string; onchange: () => void };
	let { token, data, locale, t, onchange }: Props = $props();

	const money = (n: number) => fullMoney(n, data.currency, locale);
	const list = (lines: Lines) => lines.map((d) => `${d.name} ${d.portions}`).join(t('guest.comma'));
	const meal = (slot: string) => t(`manage.meals.slot.${slot}`);

	let packageId = $state('');
	let date = $state('');
	let quantity = $state('1');
	let picked = $state<Record<string, string>>({});
	let busy = $state(false);
	let message = $state('');

	const item = $derived(data.menu.find((m) => m.packageId === packageId) ?? data.menu[0]);
	const open = $derived(item?.days.filter((d) => d.state === 'open') ?? []);
	const chosenDate = $derived(open.find((d) => d.date === date)?.date ?? open[0]?.date ?? '');
	const dishIds = $derived((item?.choices ?? []).map((c, i) => c.find((d) => d.id === picked[`${item.packageId}.${i}`])?.id ?? (c.find((d) => d.isDefault) ?? c[0]).id));
	// The key stays while the order stays the same, so a second tap after a lost reply makes no second order.
	const order = $derived(JSON.stringify([item?.packageId, chosenDate, quantity, dishIds]));
	let sent = { order: '', key: '' };

	async function send(request: () => Promise<unknown>, done: (reply: unknown) => string) {
		busy = true;
		message = '';
		try {
			message = done(await request());
			onchange();
		} catch (e) {
			const code = e instanceof ApiError ? e.code : '';
			message = t(['ordering_closed', 'sold_out', 'ask_reception', 'cannot_order'].includes(code) ? `manage.meals.error.${code}` : 'guest.error.generic');
		} finally {
			busy = false;
		}
	}

	function place() {
		if (sent.order !== order) sent = { order, key: crypto.randomUUID() };
		return send(
			() => api.post(`/api/manage/${token}/meals`, { packageId: item.packageId, date: chosenDate, quantity: Number(quantity), dishIds, key: sent.key }),
			(reply) => {
				sent = { order: '', key: '' };
				return t((reply as { requested: boolean }).requested ? 'manage.meals.requested' : 'manage.meals.ordered');
			}
		);
	}
	const cancel = (id: string) => send(() => api.post(`/api/manage/${token}/meals/${id}/cancel`), () => t('manage.meals.cancelled'));
</script>

{#if data.included.length}
	<h3>{t('manage.meals.included')}</h3>
	<ul>
		{#each data.included as m (m.date + m.slot)}<li>{meal(m.slot)}{t('guest.comma')}{day(m.date, locale)}: {list(m.dishes)}</li>{/each}
	</ul>
{/if}

{#if data.orders.length}
	<h3 id="own-meals">{t('manage.meals.yours')}</h3>
	<ul aria-labelledby="own-meals">
		{#each data.orders as o (o.id)}
			<li class="row">
				<span>
					<strong>{o.name}{t('guest.comma')}{meal(o.slot)}{t('guest.comma')}{day(o.date, locale)}</strong><br />
					<span class="muted">{[list(o.dishes), o.amount ? money(o.amount) : '', t(`manage.meals.status.${o.status}`)].filter(Boolean).join(' · ')}</span>
				</span>
				{#if o.canCancel}<Button variant="secondary" disabled={busy} onclick={() => cancel(o.id)}>{t('manage.meals.cancel', { name: o.name, date: day(o.date, locale) })}</Button>{/if}
			</li>
		{/each}
	</ul>
{/if}

{#if message}<p role="status">{message}</p>{/if}

{#if item}
	<h3>{t('manage.meals.add')}</h3>
	<Select label={t('manage.meals.meal')} options={data.menu.map((m) => ({ id: m.packageId, label: `${m.name}, ${money(m.price)} ${t(m.perPerson ? 'manage.meals.perPerson' : 'manage.meals.perOrder')}` }))} value={item.packageId} onchange={(id) => (packageId = id)} />
	{#if item.description}<p class="muted">{item.description}</p>{/if}
	{#each item.dishes as d (d.id)}<p>{d.name} <span class="muted">{allergenLine(d, locale, t)}</span></p>{/each}
	{#each item.items as name (name)}<p>{name}</p>{/each}
	{#each item.choices as choice, i (i)}
		<fieldset>
			<legend>{t('manage.meals.dish')}</legend>
			{#each choice as d (d.id)}
				<label class="choice">
					<input type="radio" name={`meal-dish-${i}`} checked={dishIds[i] === d.id} onchange={() => (picked = { ...picked, [`${item.packageId}.${i}`]: d.id })} />
					<span><strong>{d.name}</strong><br /><span class="muted">{allergenLine(d, locale, t)}</span></span>
				</label>
			{/each}
		</fieldset>
	{/each}
	{#each item.days.filter((d) => d.state === 'sold_out') as d (d.date)}<p class="muted">{t('manage.meals.soldOut', { date: day(d.date, locale) })}</p>{/each}
	{#if open.length}
		<Select label={t('manage.meals.date')} options={open.map((d) => ({ id: d.date, label: day(d.date, locale) }))} value={chosenDate} onchange={(v) => (date = v)} />
		{#if item.from}<p class="muted">{t('manage.meals.time', { from: item.from, to: item.to })}</p>{/if}
		<Select label={t('manage.meals.quantity')} options={Array.from({ length: 10 }, (_, i) => ({ id: String(i + 1), label: String(i + 1) }))} bind:value={quantity} />
		<p><strong>{t('manage.meals.total', { amount: money(item.price * Number(quantity)) })}</strong></p>
		<p class="muted">{t(item.needsApproval ? 'manage.meals.needsApproval' : 'manage.meals.onRoom')}</p>
		<Button disabled={busy} onclick={place}>{t(item.needsApproval ? 'manage.meals.request' : 'manage.meals.order')}</Button>
	{:else}
		<p>{t('manage.meals.error.ordering_closed')}</p>
	{/if}
{/if}

<style>
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-heading);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	legend {
		padding: 0;
		margin-block-end: var(--gap-related);
		font: var(--font-body-strong);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
	}
	.choice {
		display: flex;
		gap: var(--gap-related);
		align-items: flex-start;
		min-block-size: var(--control-height);
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
