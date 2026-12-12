<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { session } from '#lib/session.svelte.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { liveQuantity, parseQuantity } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import { tickChange } from './offline.ts';
	import { allergenList, roomName, type KitchenMeal, type KitchenServing } from './kitchen.ts';

	let { meal, onchange, offline = false }: { meal: KitchenMeal; onchange: () => void; offline?: boolean } = $props();

	const sum = (rooms: KitchenServing[], key: 'portions' | 'served') => rooms.reduce((n, r) => n + r.dishes.reduce((m, d) => m + d[key], 0), 0);
	// A meal on a later day cannot be served yet.
	const future = $derived(meal.date > session.today);
	const waiting = $derived(meal.serving.filter((r) => r.status === 'waiting'));
	const ticked = $derived(meal.serving.filter((r) => r.status !== 'waiting'));
	const count = (key: string, n: number) => t(n === 1 ? `${key}1` : key, { n });

	let folded = $state(true);
	let saving = $state(false);
	let failed = $state('');
	let part = $state<KitchenServing | null>(null);
	let ask = $state<KitchenServing | null>(null);
	// A room with a guest not asked, or an open allergy conflict, is served only after a second tap.
	const hasConflict = (r: KitchenServing) => r.allergies.some((a) => a.conflicts.length > 0);
	const risky = (r: KitchenServing) => r.notAsked > 0 || hasConflict(r);
	function confirmServe() { const r = ask!; ask = null; void serve(r, sum([r], 'portions')); }
	let parting = $state(false);
	const whole = (v: string) => liveQuantity(v).split('.')[0];
	let typed = $state<Record<string, string>>({});

	const toastRoom = (room: string) => (room ? t('meals.serve.room', { room }) : roomName(room));
	const key = (r: KitchenServing) => ({ date: meal.date, slot: meal.slot, stay: r.stay, room: r.room });

	async function send(path: string, body: object, message?: string, undo?: object, later?: ReturnType<typeof tickChange>) {
		saving = true;
		failed = '';
		try {
			await (later ? api.post(`/api/meals/${path}`, body, later.id) : api.post(`/api/meals/${path}`, body));
			if (message) toasts.show(message, { undo: undo && { label: t('meals.serve.undo'), run: () => void send('undo', undo) } });
		} catch (e) {
			// no connection or a server fault keeps a served tick, a refusal is shown
			if (later && (e instanceof TypeError || (e as { status?: number }).status! >= 500)) {
				connection.keep(later);
				toasts.show(t('meals.offline.kept', { room: toastRoom(later.room) }));
			} else failed = errorText(e);
		} finally {
			saving = false;
			onchange();
		}
	}
	const serve = (r: KitchenServing, n: number, dishes?: { dishId: string; portions: number }[]) => {
		const body = { ...key(r), ...(dishes && { dishes }) };
		return send('serve', body, count('meals.serve.toast', n).replace('{room}', toastRoom(r.room)), key(r), tickChange(body, t('meals.serve.served', { n })));
	};

	function openPart(r: KitchenServing) {
		part = r;
		typed = Object.fromEntries(r.dishes.map((d) => [d.id, String(d.portions)]));
		parting = true;
	}
	function savePart() {
		const dishes = part!.dishes.map((d) => ({ dishId: d.id, portions: (parseQuantity(typed[d.id]) ?? 0) }));
		parting = false;
		void serve(part!, dishes.reduce((n, d) => n + d.portions, 0), dishes);
	}
</script>

{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
{#if !meal.serving.length}
	<EmptyState title={t('meals.serve.none')} />
{:else}
	<h3>{t('meals.serve.progress', { served: sum(ticked, 'served'), n: sum(meal.serving, 'portions') })}</h3>
	{#if waiting.length}
		<Section title={t(`meals.serve.waiting${waiting.length === 1 ? '1' : ''}`, { rooms: waiting.length, n: sum(waiting, 'portions') })}>
			{#if future}<p class="muted">{t('meals.serve.future', { date: formatDay(meal.date) })}</p>{/if}
			<ul>
				{#each waiting as r (r.stay + r.room)}
					<li>
						<div class="text">
							<b>{roomName(r.room)}</b>
							{#each r.allergies as a (a.guest)}
								<span>{t('meals.serve.guest', { n: a.guest, allergens: allergenList(a.allergens) })}</span>
								{#each a.conflicts as c (c.dish)}<StatusBadge tone="danger">{t('meals.kitchen.badge.conflict')}</StatusBadge><span>{t('meals.kitchen.conflict', { dish: c.dish, allergens: allergenList(c.allergens) })}</span>{/each}
								{#if a.unrecorded.length}<span>{t('meals.kitchen.unrecorded', { dishes: a.unrecorded.join(', ') })}</span>{/if}
							{/each}
							{#if r.notAsked}<StatusBadge tone="warning">{count('meals.serve.notAsked', r.notAsked)}</StatusBadge>{/if}
							<span>{r.dishes.map((d) => `${d.name} ${d.portions}`).join(', ')}</span>
						</div>
						<div class="actions">
							<Button disabled={saving || future} onclick={() => (risky(r) ? (ask = r) : serve(r, sum([r], 'portions')))}>{t('meals.serve.served', { n: sum([r], 'portions') })} <span class="visually-hidden">{roomName(r.room)}</span></Button>
							{#if sum([r], 'portions') > 1}<Button variant="secondary" disabled={saving || future} onclick={() => openPart(r)}>{t('meals.serve.part')} <span class="visually-hidden">{roomName(r.room)}</span></Button>{/if}
							<Button variant="secondary" disabled={saving || offline || future} onclick={() => send('no-show', key(r), t('meals.serve.noShowToast', { room: toastRoom(r.room) }), key(r))}>{t('meals.serve.noShow')} <span class="visually-hidden">{roomName(r.room)}</span></Button>
						</div>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}
	{#if ticked.length}
		<Button variant="secondary" onclick={() => (folded = !folded)}>{t(`meals.serve.done${ticked.length === 1 ? '1' : ''}`, { rooms: ticked.length, portions: count('meals.serve.portions', sum(ticked, 'served')) })}</Button>
		{#if !folded}
			<ul>
				{#each ticked as r (r.stay + r.room)}
					<li>
						<div class="text">
							<b>{roomName(r.room)}</b>
							<span>{r.status === 'no_show' ? t('meals.serve.noShowBy', { name: r.by }) : r.dishes.map((d) => `${d.name} ${d.served}`).join(', ')}</span>
						</div>
						{#if r.queued}<StatusBadge tone="warning">{t('offline.kept')}</StatusBadge>{:else}<Button variant="secondary" disabled={saving || offline} onclick={() => send('undo', key(r))}>{t('meals.serve.undo')} <span class="visually-hidden">{roomName(r.room)}</span></Button>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
{/if}

<Dialog title={ask ? t('meals.serve.confirmTitle', { room: roomName(ask.room) }) : ''} bind:open={() => !!ask, (v) => { if (!v) ask = null; }}>
	{#if ask}
		{#if ask.notAsked}<p>{t(ask.notAsked === 1 ? 'meals.serve.confirmNotAsked1' : 'meals.serve.confirmNotAsked', { n: ask.notAsked })}</p>{/if}
		{#if hasConflict(ask)}<p>{t('meals.serve.confirmConflict')}</p>{/if}
	{/if}
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (ask = null)}>{t('meals.serve.confirmNo')}</Button>
		<Button onclick={confirmServe}>{t('meals.serve.confirmYes')}</Button>
	{/snippet}
</Dialog>

<Dialog title={part ? t('meals.serve.partTitle', { room: roomName(part.room) }) : ''} bind:open={parting}>
	{#each part?.dishes ?? [] as d (d.id)}<Field inputmode="numeric" format={whole} label={d.name} bind:value={typed[d.id]} />{/each}
	{#snippet actions()}
		<Button onclick={savePart}>{t('meals.serve.save')}</Button>
	{/snippet}
</Dialog>

<style>
	h3 {
		margin: 0;
		font: var(--font-title);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
		padding-block: var(--space-3);
	}
	li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.text {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-tight);
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	li :global(.button) {
		min-block-size: var(--control-height-tall);
	}
	.failed {
		margin: 0;
		color: var(--color-status-danger-fg);
	}
</style>
