<script lang="ts">
	import { goto } from '$app/navigation';
	import { notReadyText } from '#lib/alerts/alertText.ts';
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, weekday } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import BookingDialog from '#lib/booking/BookingDialog.svelte';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import type { CalendarData, Stay } from '#lib/booking/types.ts';
	import { status, t } from '#lib/i18n.ts';
	import { onNewBooking } from '#lib/shell/shortcuts.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { buildToday, formatWait, leavingRows, leavingShown, leavingToday as leavingCount, type NeedRow, type Reason, type Waiting } from '#lib/today/today.ts';
	import { lateChats } from '#lib/today/roles.ts';
	import type { Now } from '#lib/team/team.ts';
	import AttentionPanel from '#lib/alerts/AttentionPanel.svelte';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import KioskVisits from '#lib/kiosk-staff/KioskVisits.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import ManagerToday from '#lib/today/ManagerToday.svelte';
	import HousekeepingToday from '#lib/today/HousekeepingToday.svelte';
	import OwnerToday from '#lib/today/OwnerToday.svelte';
	import MealsToday from '#lib/meals/MealsToday.svelte';
	import ApprovalsWaiting from '#lib/meals/ApprovalsWaiting.svelte';
	import ManagerShift from '#lib/today/ManagerShift.svelte';
	import GuestReplyPanel from '#lib/today/GuestReplyPanel.svelte';
	import RevenueToday from '#lib/today/RevenueToday.svelte';
	import LateFeeRequests from '#lib/today/LateFeeRequests.svelte';
	import RefundsWaiting from '#lib/today/RefundsWaiting.svelte';
	import { deskChores } from '#lib/today/manager.ts';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	// What the front desk works from today: who needs the desk now, who is still to arrive, who is in the house,
	// rooms not ready and the money to collect. See docs/target-model.md 4.1 and docs/personas.md.
	const today = session.today;
	let data = $state<CalendarData>({ rooms: [], stays: [] });
	let waiting = $state<Waiting[]>([]);
	let loaded = $state(false);
	let bump = $state(0);
	function changed() { bump++; void load(); }
	let message = $state('');
	let newOpen = $state(false);
	let refundsReady = $state(false);
	let replyTo = $state<{ id: string; guest: string } | null>(null);
	let attentionReady = $state(false);

	let late = $state(new Set<string>());
	const view = $derived(buildToday(data, waiting, today, new Date(), late));
	const leaving = $derived(leavingCount(data, today));
	const money = (n: number, currency = view.collect.currency) => formatMoney(n, currency);

	const cutoff = $derived(data.checkoutCutoff ?? '12:00');
	const leavers = $derived(leavingShown(leavingRows(data, today, cutoff)));

	async function load() {
		try {
			message = '';
			data = await api.get<CalendarData>(`/api/calendar?from=${addDays(today, -1)}&to=${addDays(today, 1)}`);
			const threads = await api.get<(Waiting & { lastSender: string })[]>('/api/messages').catch(() => []);
			const now = await api.get<Now>('/api/team/now').catch(() => null);
			late = lateChats(now?.groups.flatMap((g) => g.items) ?? []);
			waiting = threads.filter((x) => x.lastSender === 'guest');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		if (classic) load();
	});

	async function act(s: Stay, action: 'check-in' | 'check-out') {
		message = '';
		try {
			await api.post(`/api/reservations/${s.reservationId}/${action}`);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	const panelId = $derived(page.url.searchParams.get('reservation'));
	const panelTab = $derived(page.url.searchParams.get('tab') === 'money' ? 'money' : 'booking');
	const open = (id: string | null, tab?: 'money') => goto(id ? `?reservation=${id}${tab ? `&tab=${tab}` : ''}` : page.url.pathname);
	// A manager or owner decides first (refunds, risky bookings, forced rooms); the front desk sees the people first.
	const decider = $derived(['manager', 'owner'].includes(session.effectiveRole ?? ''));
	const ready = $derived(loaded && attentionReady && (!decider || refundsReady));
	const canBook = $derived(['front_desk', 'manager'].includes(session.effectiveRole ?? ''));
	// The owner, housekeeping and revenue have their own Today blocks; this page's lists are the desk's and the manager's.
	const classic = $derived(['front_desk', 'manager'].includes(session.effectiveRole ?? ''));
	$effect(() => (canBook ? onNewBooking(() => (newOpen = true)) : undefined)); // the n key

	const reasonText = (r: Reason) => {
		switch (r.kind) {
			case 'no_room': return t('today.noRoom');
			case 'owes': return t('today.owes', { amount: money(r.amount) });
			case 'not_ready': return notReadyText(r.room, r.state);
			case 'leaves_owing': return t('today.leavesOwing', { amount: money(r.amount) });
			case 'waiting': return t('today.waiting', { wait: formatWait(r.minutes), text: r.text }) + (r.late ? ` ${t('today.pastTarget')}` : '');
		}
	};
	const buttonText = (n: NeedRow) => (n.open === 'assign' ? t('panel.assign') : n.open === 'checkin' ? t('panel.checkIn') : n.open === 'money' ? t('today.settle') : t('today.reply'));
	function go(n: NeedRow) {
		if (n.open === 'reply') replyTo = { id: n.reservationId, guest: n.guest };
		else open(n.reservationId, n.open === 'money' ? 'money' : undefined);
	}

	const owedText = (s: Stay) => ((s.balance ?? 0) > 0 ? t('arrivals.due', { amount: money(s.balance!, s.currency) }) : s.total > 0 ? t('arrivals.paid') : '');
	const owes = (s: Stay) => (s.balance ?? 0) > 0;
	const roomOf = (s: Stay) => data.rooms.find((r) => r.id === s.roomId);

	const needCols = [
		{ id: 'guest', label: t('arrivals.guest'), value: (n: NeedRow) => (n.stay && roomOf(n.stay) ? `${n.guest} · ${t('arrivals.room')} ${roomOf(n.stay)?.number}` : n.guest), priority: 'main' as const },
		{ id: 'why', label: t('today.why'), value: (n: NeedRow) => n.reasons.map(reasonText).join(' '), priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	// Only the arrivals list shows it: a foreign guest with no stay registration yet.
	const registrationCol = { id: 'registration', label: t('today.registration'), value: (s: Stay) => (s.needsRegistration ? t('today.noRegistration') : ''), priority: 'detail' as const };
	const stayCols = [
		{ id: 'guest', label: t('arrivals.guest'), value: (s: Stay) => s.guestName, priority: 'main' as const },
		{ id: 'room', label: t('arrivals.room'), value: (s: Stay) => roomOf(s)?.number ?? '', priority: 'detail' as const },
		{ id: 'status', label: t('today.leaves'), value: (s: Stay) => s.to, priority: 'detail' as const },
		{ id: 'balance', label: t('arrivals.balance'), value: owedText, priority: 'detail' as const, align: 'end' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const leavingToday = (s: Stay) => s.to === today;
	// In the house: the name, one line for room and leaving, and a balance line only for a guest who owes, so cards without one are as tall as each other.
	const where = (s: Stay) =>
		[roomOf(s) ? `${t('arrivals.room')} ${roomOf(s)?.number}` : '', leavingToday(s) ? t('today.leavesToday') : t('arrivals.leaves', { date: `${weekday(s.to)} ${formatDay(s.to)}` })].filter(Boolean).join(' · ');
	const houseCols = [
		stayCols[0],
		{ id: 'where', label: t('today.col.where'), value: where, priority: 'detail' as const },
		{ ...stayCols[3], value: (s: Stay) => (owes(s) ? owedText(s) : '') },
		stayCols[4]
	];
</script>

<svelte:head><title>{t('today.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('today.title')} note={!loaded ? undefined : !classic ? t('today.noteDate', { date: `${weekday(today)} ${formatDay(today)}` }) : t('today.note', { date: `${weekday(today)} ${formatDay(today)}`, arriving: view.needs.filter((n) => n.stay?.from === today && n.stay.status !== 'checked_in').length + view.arriving.length, inHouse: view.inHouse.length })}>
	{#snippet primary()}{#if canBook}<Button icon="plus" onclick={() => (newOpen = true)}>{t('booking.new')}</Button>{/if}{/snippet}
</PageHeader>
{#if ['owner', 'manager', 'front_desk'].includes(session.effectiveRole ?? '')}<MealsToday />{/if}
{#if session.effectiveRole === 'owner'}
	<OwnerToday {today} />
{:else if session.effectiveRole === 'housekeeping'}
	<HousekeepingToday {today} />
{:else if session.effectiveRole === 'revenue'}
	<RevenueToday {today} />
{:else}
<LoadState {loaded} {message} what={t('today.title')} onretry={load} />

<!-- The day is shown once the guests, the refunds and the alerts are all in, so the lists do not jump down as each arrives. -->
{#if loaded && decider && data.rooms.length === 0}
	<EmptyState title={t('today.setupTitle')} text={t('today.setupText')}>
		{#snippet action()}<Button href="/setup">{t('today.setupAction')}</Button>{/snippet}
	</EmptyState>
{/if}

<div class="day" hidden={!ready}>
	<KioskVisits onopen={(id) => open(id)} />
{#if decider}
	<div class="block" data-block="needs">
	<RefundsWaiting bind:loaded={refundsReady} refresh={bump} />
			<LateFeeRequests />
				<ApprovalsWaiting />
	<AttentionPanel refresh={bump} hideWhenEmpty bind:settled={attentionReady} onchange={load} exclude={[...deskChores, 'refund_waiting']} title={t('today.decisionsTitle')} />
	</div>
{/if}

{#if decider}
	<ManagerToday {view} {data} {today} onopen={(id) => open(id)} />
		<ManagerShift />
{:else}
{#if view.needs.length}
	<section data-block="needs" class="stack-tight today-list" aria-label={t('today.needsTitle', { count: view.needs.length })}>
		<h2>{t('today.needsTitle', { count: view.needs.length })}</h2>
		<DataTable label={t('today.needsTitle', { count: view.needs.length })} rows={view.needs} rowKey={(n) => n.reservationId} columns={needCols} onopen={(n) => go(n)}>
			{#snippet cell(n, column)}
				{#if column.id === 'why'}
					<span class="why"><span class="muted">{n.reasons.map(reasonText).join(' ')}</span>{#if n.stay?.needsRegistration}<StatusBadge tone="warning">{t('today.noRegistration')}</StatusBadge>{/if}</span>
				{:else if column.id === 'actions'}
					<span class="row-actions"><Button variant="secondary" onclick={() => go(n)}>{buttonText(n)}</Button></span>
				{:else}
					{column.value(n)}
				{/if}
			{/snippet}
		</DataTable>
	</section>
{/if}

{#if view.arriving.length}
	<section class="stack-tight today-list" aria-label={t('today.arrivingTitle', { count: view.arriving.length })}>
		<h2>{t('today.arrivingTitle', { count: view.arriving.length })}</h2>
		<DataTable label={t('today.arrivingTitle', { count: view.arriving.length })} rows={view.arriving} rowKey={(s) => s.id} columns={[...stayCols.filter((c) => c.id !== 'status' && c.id !== 'actions'), registrationCol, ...stayCols.filter((c) => c.id === 'actions')]} onopen={(s) => open(s.reservationId)}>
			{#snippet cell(s, column)}
				{#if column.id === 'actions'}
					<span class="row-actions"><Button variant="secondary" onclick={() => (s.roomId ? act(s, 'check-in') : open(s.reservationId))}>{s.roomId ? t('panel.checkIn') : t('panel.assign')}</Button></span>
				{:else if column.id === 'registration'}
					{#if s.needsRegistration}<StatusBadge tone="warning">{t('today.noRegistration')}</StatusBadge>{/if}
				{:else}
					{column.value(s)}
				{/if}
			{/snippet}
		</DataTable>
	</section>
{/if}

{#if leaving.total > 0}
	<section class="stack-tight today-list" aria-label={t('today.leavingTitle', { count: leaving.total })}>
		<h2>{t('today.leavingTitle', { count: leaving.total })}</h2>
		<p class="muted">{leaving.stillHere === 0 ? t('today.leavingAllGone', { total: leaving.total }) : t('today.leavingLine', { gone: leaving.gone, total: leaving.total, still: leaving.stillHere })}</p>
		<ul class="plain">
			{#each leavers as l (l.key)}
				<li>
					<Button variant="quiet" onclick={() => open(l.id)}>{t(l.room ? 'today.leavingRow' : 'today.leavingRowNoRoom', { room: l.room, guest: l.guest })}</Button>
					<span class="muted">{l.gone ? t('today.left') : t('today.leavesAt', { time: l.leaveAt })}</span>
					{#if l.owed > 0}<span class="owed">{t('arrivals.due', { amount: formatMoney(l.owed, session.currency) })}</span>{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}
		<section class="stack-tight today-list" aria-label={t('today.inHouseTitle', { count: view.inHouse.length })}>
	<h2>{t('today.inHouseTitle', { count: view.inHouse.length })}</h2>
	<DataTable label={t('today.inHouseTitle', { count: view.inHouse.length })} rows={view.inHouse} rowKey={(s) => s.id} columns={houseCols} onopen={(s) => open(s.reservationId)}>
		{#snippet cell(s, column)}
			{#if column.id === 'balance'}
				{#if owes(s)}<span class="owed">{owedText(s)}</span>{/if}
			{:else if column.id === 'actions'}
				<span class="row-actions">
					{#if owes(s)}<Button variant="secondary" onclick={() => open(s.reservationId, 'money')}>{t('panel.takePayment')}</Button>{/if}
					{#if leavingToday(s)}<Button variant="secondary" onclick={() => act(s, 'check-out')}>{t('panel.checkOut')}</Button>{/if}
				</span>
			{:else}
				{column.value(s)}
			{/if}
		{/snippet}
		{#snippet empty()}{#if loaded}<p class="muted">{t('today.noneInHouse')}</p>{/if}{/snippet}
	</DataTable>
</section>

{#if view.notReady.length}
	<Section title={t('today.notReadyTitle', { count: view.notReady.length })}>
		<ul class="plain">
			{#each view.notReady as x (x.stay.id)}
				<li><span>{t('today.roomFor', { room: x.room.number, guest: x.stay.guestName })}</span><StatusBadge tone="warning">{status(x.room.status)}</StatusBadge></li>
			{/each}
		</ul>
	</Section>
{/if}

{#if view.collect.amount > 0}
	<Section title={t('today.collectTitle')}>
		<p class="muted">{t('today.collectNote')}</p>
		<p class="collect"><strong>{money(view.collect.amount)}</strong> <span class="muted">{view.collect.guests === 1 ? t('today.collectFromOne') : t('today.collectFrom', { count: view.collect.guests })}</span> <Button variant="secondary" href="/money/payments">{t('today.openPayments')}</Button></p>
		<ul class="plain">
			{#each view.collect.stays as s (s.id)}
				<li><Button variant="quiet" onclick={() => open(s.reservationId, 'money')}>{t('today.roomFor', { room: roomOf(s)?.number ?? '', guest: s.guestName })}</Button><span class="owed">{money(s.fullBalance ?? s.balance ?? 0, s.currency)}</span></li>
			{/each}
		</ul>
	</Section>
{/if}

{/if}

<!-- The people come first; the alerts below are about other things than the guests above. -->
{#if !decider}<AttentionPanel refresh={bump} bind:settled={attentionReady} onchange={load} onScreen={view.needs.length} exclude={['unassigned_arrival', 'unpaid_arrival', 'unpaid_departure', 'room_not_ready']} />{/if}
</div>
{/if}

<ReservationPanel id={panelId} startTab={panelTab} onclose={() => open(null)} onchange={changed} />
{#if replyTo}<GuestReplyPanel reservationId={replyTo.id} guest={replyTo.guest} onclose={() => (replyTo = null)} onsent={load} />{/if}
<BookingDialog bind:open={newOpen} from={today} onsaved={(id) => (load(), open(id))} />

<style>
	h2 { margin: 0; font: var(--font-heading); }
	.day { display: contents; }
	.block { display: flex; flex-direction: column; gap: var(--gap-group); }
	.day[hidden] { display: none; }
	.why { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-1) var(--gap-related); }
	.muted { color: var(--color-text-muted); }
	.owed { color: var(--color-status-warning-fg); font: var(--font-body-strong); }
	.row-actions { display: inline-flex; flex-wrap: wrap; gap: var(--gap-related); justify-content: flex-end; }
	.plain { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-2); }
	.plain li { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); }
	/* A guest name stays on one line; the reason column takes the squeeze. */
	@media (min-width: 640px) { .today-list :global(td[data-priority='main']) { white-space: nowrap; } }
	/* A long button label wraps between words, so the table never runs off the screen. */
	.row-actions :global(.button) { min-inline-size: var(--size-button-min); white-space: normal; }
	@media (min-width: 1024px) { .row-actions :global(.button) { white-space: nowrap; } }
	.today-list :global(td[data-align='end']) { white-space: normal; }
	.collect { margin: 0; display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--gap-related); }
</style>
