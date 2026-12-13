<script lang="ts">
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { formatMoney, roundMoney } from '#lib/booking/money.ts';
	import type { Folio } from '#lib/booking/types.ts';
	import { sourceName } from '#lib/booking/stayText.ts';
	import { sourcesOf } from '#lib/risk/risk.ts';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Item = { reservationId: string; code: string; guest: string; score: number; level: string; reasons: { code: string; text: string }[]; status: string; createdAt: string; askedAt: string | null; channel: string; total: number; currency: string };

	type Upcoming = { reservationId: string; code: string; guest: string; arrival: string; score: number; level: string; reasons: { code: string; text: string }[]; phone?: string; source?: string };
	type Hint = { date: string; roomType: string; rooms: number; booked: number; expected: number; suggestedExtra: number };
	type Waiting = { name: string; email: string; arrive: string; depart: string; adults: number; notified: boolean };
	let items = $state<Item[]>([]);
	let upcoming = $state<Upcoming[]>([]);
	let hints = $state<Hint[]>([]);
	let waiting = $state<Waiting[]>([]);
	let panelId = $state<string | null>(null);
	const likely = $derived(upcoming.filter((u) => u.level !== 'low'));
	let loaded = $state(false);
	let noAccess = $state(false);
	let upcomingFailed = $state(false);
	let checking = $state<Item | null>(null);
	let step = $state<'check' | 'ask'>('check');
	let draft = $state('');
	let cancelling = $state(false);
	let refunds = $state<{ id: string; amount: number }[] | null>(null); // null while the payments load
	let refundsFailed = $state(false);
	const refundable = $derived((refunds ?? []).reduce((a, r) => a + r.amount, 0));

	async function askCancel(i: Item) {
		cancelling = true;
		refunds = null;
		refundsFailed = false;
		try {
			const f = await api.get<Folio>(`/api/reservations/${i.reservationId}/folio`);
			refunds = f.payments
				.map((p) => ({ id: p.id, amount: p.amount - p.refunds.filter((r) => r.status === 'done' || r.status === 'pending').reduce((a, r) => a + r.amount, 0) }))
				.filter((r) => r.amount > 0);
		} catch {
			refunds = [];
			refundsFailed = true;
		}
	}

	// Money goes back first, so a refused refund leaves the stay booked.
	async function cancelStay(i: Item) {
		busy = true;
		try {
			for (const r of refunds ?? []) await api.post(`/api/payments/${r.id}/refunds`, { amount: r.amount, reason: t('risk.refundReason') });
		} catch (e) {
			message = errorText(e);
			busy = false;
			cancelling = false;
			return;
		}
		await decide(i, 'decline');
		cancelling = false;
		checking = null;
	}
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);

	async function load() {
		try {
			message = '';
			[items, upcoming, hints, waiting] = await Promise.all([
				api.get<Item[]>('/api/risk'),
				api.get<Upcoming[]>('/api/cancel-risk?days=14').then((u) => ((upcomingFailed = false), u), () => ((upcomingFailed = true), [] as Upcoming[])),
				api.get<Hint[]>('/api/overbooking-hints?days=30').catch(() => []),
				api.get<Waiting[]>('/api/waitlist').catch(() => [])
			]);
			loaded = true;
		} catch (e) {
			noAccess = e instanceof ApiError && e.status === 403;
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	const first = (i: Item) => i.guest.split(' ')[0];
	// The message waits 10 seconds, so a slip can be taken back. Closing the panel takes it back too.
	let byEmail = $state(false);
	let holding = $state(0);
	let timer: ReturnType<typeof setInterval> | undefined;
	function undo() {
		clearInterval(timer);
		holding = 0;
	}
	function hold(i: Item) {
		holding = 10;
		timer = setInterval(() => {
			if (--holding > 0) return;
			undo();
			sendAsk(i);
		}, 1000);
	}
	$effect(() => undo);

	function check(i: Item) {
		checking = i;
		step = 'check';
		byEmail = false;
		cancelling = false;
		draft = t('risk.askDraft', { name: first(i), code: i.code });
	}
	async function sendAsk(i: Item) {
		busy = true;
		try {
			await api.post(`/api/risk/${i.reservationId}/ask`, { text: draft, ...(byEmail ? { email: true } : {}) });
			message = '';
			ok = t('risk.asked', { name: first(i) });
			checking = null;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
	async function decide(i: Item, verb: 'approve' | 'decline') {
		message = ok = '';
		busy = true;
		try {
			await api.post(`/api/risk/${i.reservationId}/${verb}`);
			await load();
			ok = t(`risk.${verb}d`, { code: i.code });
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('risk.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('risk.title')} note={t('risk.note')} />
{#if noAccess}
	<EmptyState title={t('risk.noAccessTitle')} text={t('risk.noAccess')}>
		{#snippet action()}<Button href="/today" variant="secondary">{t('risk.noAccessAction')}</Button>{/snippet}
	</EmptyState>
{:else}
<LoadState {loaded} {message} what={t('risk.title')} onretry={load} />
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}

{#if loaded}
	{#if items.length === 0}
		<EmptyState title={t('risk.emptyTitle')} text={t('risk.none')}>
			{#snippet action()}<Button href="/today" variant="secondary">{t('risk.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<ul class="items">
			{#each items as i (i.reservationId)}
				<li class="card">
					<h2>{t('risk.booking', { code: i.code, guest: i.guest })}</h2>
					<p class="muted">{t('risk.score', { score: i.score })}{i.askedAt ? ` ${t('risk.askedNote')}` : ''}</p>
					<div class="row">
						<Button disabled={busy} onclick={() => check(i)}>{t('risk.check', { name: i.guest })}</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
{/if}

{#if loaded}
	<section class="card">
		<h2>{upcomingFailed ? t('risk.upcoming') : t('risk.upcomingCount', { n: likely.length })}</h2>
		<p class="muted">{t('risk.upcomingNote')}</p>
		{#if upcomingFailed}
				<p class="notice danger" role="alert">{t('risk.upcomingFailed')} <Button variant="quiet" onclick={load}>{t('common.retry')}</Button></p>
			{:else if likely.length === 0}
			<p class="muted">{t('risk.upcomingNone')}</p>
		{:else}
			{#if likely.some((u) => !u.phone)}<p class="muted">{t('risk.noPhone')}</p>{/if}
			<ul class="likely">
				{#each likely as u (u.reservationId)}
					<li>
						<strong>{u.guest || t('risk.noName')} · {formatDay(u.arrival)} · {t(`cancelRisk.${u.level}`)}</strong>
						<small class="muted">{u.code}{u.source ? ` · ${sourceName(u.source)}` : ''}{#if u.phone} · <a href={`tel:${u.phone.replace(/[^\d+]/g, '')}`}>{t('risk.call', { phone: u.phone })}</a>{/if}</small>
						<Button variant="secondary" onclick={() => (panelId = u.reservationId)}>{t('inbox.openBooking')}<span class="visually-hidden"> {u.guest}</span></Button>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section class="card">
		<h2>{t('risk.hintsCount', { n: hints.length })}</h2>
		<p class="muted">{t('risk.hintsNote')}</p>
		{#if hints.length === 0}
			<p class="muted">{t('risk.hintsNone')}</p>
		{:else}
			<ul class="reasons plain">
				{#each hints as h (h.date + h.roomType)}
					<li>{t('risk.hint', { date: formatDay(h.date), roomType: h.roomType, booked: h.booked, rooms: h.rooms, extra: h.suggestedExtra })}</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section class="card">
		<h2>{t('risk.waitlistCount', { n: waiting.length })}</h2>
		{#if waiting.length === 0}
			<p class="muted">{t('risk.waitlistNone')}</p>
		{:else}
			<ul class="reasons plain">
				{#each waiting as w (w.email + w.arrive + w.depart)}
					<li>{w.name} · {w.email} · {t('common.dayRange', { from: formatDay(w.arrive), to: formatDay(w.depart) })} · {w.notified ? t('risk.told') : t('risk.waiting')}</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
{/if}

{#if checking}
	{@const c = checking}
	<SidePanel title={t('risk.check', { name: c.guest })} open onclose={() => (undo(), (checking = null))}>
		{#if step === 'check'}
			<PanelSection title={t('risk.why')}>
			<ul class="reasons">{#each c.reasons as r (r.code)}<li>{r.text}</li>{/each}</ul>
			</PanelSection>
			<PanelSection title={t('risk.evidence')}>
			<ul class="plain" aria-label={t('risk.evidence')}>
				<li><span class="muted">{t('risk.ev.channel')}</span> {sourceName(c.channel)}</li>
				<li><span class="muted">{t('risk.ev.amount')}</span> {roundMoney(c.total, c.currency)}</li>
				<li><span class="muted">{t('risk.ev.chance')}</span> {t('risk.ev.chanceValue', { level: t(`risk.level.${c.level}`), score: c.score })}</li>
				{#if sourcesOf(c.reasons).length}<li><span class="muted">{t('risk.ev.sources')}</span> {sourcesOf(c.reasons).map((s) => t(`risk.source.${s}`)).join(', ')}</li>{/if}
			</ul>
			</PanelSection>
			<PanelSection title={t('risk.choices')}>
			<dl>
				<dt>{t('risk.keep')}</dt><dd>{t('risk.keepNote')}</dd>
				<dt>{t('risk.ask')}</dt><dd>{t('risk.askNote')}</dd>
				<dt>{t('risk.cancel')}</dt><dd>{t('risk.cancelNote')}</dd>
			</dl>
			</PanelSection>
		{:else}
			<label class="area"><span>{t('risk.askLabel', { name: first(c) })}</span><textarea rows="6" maxlength="2000" bind:value={draft} disabled={holding > 0}></textarea></label>
			<Checkbox label={t('risk.byEmail')} bind:checked={byEmail} />
			<p class="muted">{t('risk.byChannelNote')}</p>
			{#if holding > 0}<p class="notice" role="status">{t('risk.sendingIn', { name: first(c), n: holding })}</p>{/if}
			<p class="muted">{t('risk.askDraftNote')}</p>
		{/if}
		{#snippet actions()}
			{#if step === 'check'}
				<Button variant="secondary" disabled={busy} onclick={() => decide(c, 'approve').then(() => (checking = null))}>{t('risk.keep')}</Button>
				<Button variant="secondary" disabled={busy} onclick={() => (step = 'ask')}>{t('risk.ask')}</Button>
				<Button variant="secondary" disabled={busy} onclick={() => askCancel(c)}>{t('risk.cancel')}</Button>
			{:else}
				<Button variant="quiet" disabled={holding > 0} onclick={() => (step = 'check')}>{t('risk.back')}</Button>
				{#if holding > 0}
					<Button variant="secondary" onclick={undo}>{t('risk.undo')}</Button>
				{:else}
					<Button disabled={busy || !draft.trim()} onclick={() => hold(c)}>{t('risk.send', { name: first(c) })}</Button>
				{/if}
			{/if}
		{/snippet}
	</SidePanel>
	<Dialog title={t('risk.cancelTitle', { name: c.guest })} bind:open={cancelling}>
		<p>{t('risk.cancelEffect')}</p>
		{#if refundable > 0}<p>{t('risk.cancelRefund', { amount: formatMoney(refundable, c.currency) })}</p>{/if}
		{#if refundsFailed}<p role="alert">{t('risk.cancelNoPayments')}</p>{/if}
		<p><strong>{t('risk.cancelFinal')}</strong></p>
		{#snippet actions()}
			<Button variant="primary" onclick={() => (cancelling = false)}>{t('risk.cancelKeep')}</Button>
			<Button variant="secondary" disabled={busy || refunds === null} onclick={() => cancelStay(c)}>{refundable > 0 ? t('risk.cancelAndRefund', { amount: formatMoney(refundable, c.currency) }) : t('risk.cancel')}</Button>
		{/snippet}
	</Dialog>
{/if}

<ReservationPanel id={panelId} onclose={() => (panelId = null)} onchange={load} />

<style>
	h2, p { overflow-wrap: anywhere; }
	.row :global(button), .row :global(button span) { white-space: normal; overflow-wrap: anywhere; }
	.area { display: flex; flex-direction: column; gap: var(--space-1); font: var(--font-label); }
	textarea { inline-size: 100%; box-sizing: border-box; padding: var(--space-3); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); font: var(--font-input); color: var(--color-text); background: var(--color-surface); resize: vertical; }
	textarea:focus-visible { outline: var(--border-width-strong) solid var(--color-focus); outline-offset: var(--border-width-strong); }
	dt { font: var(--font-body-strong); }
	dd { margin: 0 0 var(--gap-related); color: var(--color-text-muted); }
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.items {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: var(--page-width);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.next {
		display: block;
		padding-inline: var(--space-4);
	}
	.reasons {
		margin: 0;
		padding-inline-start: var(--space-6);
	}
	.plain {
		list-style: none;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	/* a name and a date read from the left, like the lines around them, not centred like a call to action */
	.plain :global(.button) {
		justify-content: flex-start;
		text-align: start;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.likely {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.likely li {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
		padding-block: var(--space-3);
	}
	.likely li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
</style>
