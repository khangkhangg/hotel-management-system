<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { ApiError, api, errorText } from '#lib/api.ts';
	import { formatDay } from './dates.ts';
	import { guestsText, meterText, sourceName, stayText } from './stayText.ts';
	import { amountExample, currencySymbol, groupedAmount, liveAmount, parseMoney, fullMoney } from './money.ts';
	import { t, status } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import CancelRisk from './CancelRisk.svelte';
	import Thread from './Thread.svelte';
	import ArrivalPanel from './ArrivalPanel.svelte';
	import KioskSignature from '#lib/kiosk-staff/KioskSignature.svelte';
	import RegistrationForm from '#lib/registration/RegistrationForm.svelte';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import InvoiceBlock from './InvoiceBlock.svelte';
	import DepositBlock from './DepositBlock.svelte';
	import EarlyCheckOut from './EarlyCheckOut.svelte';
	import MealsBlock from '#lib/meals/MealsBlock.svelte';
	import LateFeeWaiver from './LateFeeWaiver.svelte';
	import MeterBlock from './MeterBlock.svelte';
	import NoticeBlock from './NoticeBlock.svelte';
	import RenewBlock from './RenewBlock.svelte';
	import RecurringCharges from './RecurringCharges.svelte';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import type { Folio, FolioLine, Reservation, ReservationRoom, Room, ThreadItem } from './types.ts';

	type Props = { id: string | null; onclose: () => void; onchange?: () => void; startTab?: 'booking' | 'money' };
	let { id, onclose, onchange, startTab = 'booking' }: Props = $props();

	const tones = { pending: 'warning', confirmed: 'info', checked_in: 'success', checked_out: 'neutral', cancelled: 'neutral', no_show: 'danger' } as const;
	const refundTones = { pending: 'warning', done: 'neutral', rejected: 'danger', withdrawn: 'neutral' } as const;
	const methods = $derived(['cash', 'card_terminal', 'bank_transfer', 'other'].map((id) => ({ id, label: t(`statements.method.${id}`) })));

	let open = $state(false);
	let res = $state<Reservation | null>(null);
	let folio = $state<Folio | null>(null);
	let pinned = $state<ThreadItem[]>([]);
	let rooms = $state<Room[]>([]);
	let message = $state('');
	// A load that fails before the booking arrives shows its own state, with Try again.
	let loadFailed = $state(false);
	let stay = $state<StayState | null>(null);
	let cancelling = $state(false);
	type StayState = { step: string; note: string; roomAssigned: boolean };
	type CancelFee = { free: boolean; what: string; fee: number; paid: number; owed: number; refund: number };
	let cancelFee = $state<CancelFee | 'failed' | null>(null);
	let lateFee = $state<{ fee: number; cutoff: string } | null>(null);
	let overPay = $state<{ balance: number; amount: number } | null>(null);
	// A long stay payment above what is due now waits for a yes.
	let ahead = $state<{ amount: number; due: number } | null>(null);
	let waiveReason = $state('');
	const canWaive = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	async function waiveAndCheckOut() {
		try {
			await api.post(`/api/reservations/${id}/waive-late-fee`, { reason: waiveReason.trim() });
		} catch (e) {
			message = errorText(e);
			return;
		}
		lateFee = null;
		waiveReason = '';
		void run('check-out', undefined, t('lateFee.waived'));
	}

	// The dialogs show what the policy charges before anything is confirmed.
	function openCancel() {
		cancelling = true;
		cancelFee = null;
		api.get<CancelFee>(`/api/reservations/${id}/cancel-preview`).then((v) => (cancelFee = v), () => (cancelFee = 'failed'));
	}
	let early = $state<ComponentProps<typeof EarlyCheckOut>['cost'] | null>(null);
	let shorter = $state<typeof early>(null);
	async function checkOutClick() {
		// leaving before the last night shortens the stay, so the new total is shown first
		if (!folio?.longStay && res!.rooms.some((r) => r.to > session.today)) {
			const cost = await api.post<NonNullable<typeof early>>(`/api/reservations/${id}/check-out`, { preview: true }).catch((e) => ((message = errorText(e)), false as const));
			if (cost === false) return;
			if (cost && cost.total !== cost.previousTotal) return void (shorter = cost);
		}
		if (folio && folio.balance > 0) owedOutAsk = true;
		else void doCheckOut();
	}
	async function doCheckOut() {
		owedOutAsk = false;
		// A long stay left early keeps paying for a while, so the cost is shown first.
		if (folio?.longStay && res!.rooms.some((r) => r.to > session.today)) {
			const cost = await api.post<NonNullable<typeof early>>(`/api/reservations/${id}/check-out`, { preview: true }).catch((e) => void (message = errorText(e)));
			if (!cost) return;
			if (cost.early) return void (early = cost);
		}
		const v = await api.get<{ late: boolean; fee: number; cutoff: string }>(`/api/reservations/${id}/check-out-preview`).catch(() => null);
		if (v?.late) lateFee = v;
		else void run('check-out', undefined, t('panel.checkedOut'));
	}
	let tab = $state('booking');
	let pick = $state<Record<string, string>>({});
	let method = $state('cash');
	let amount = $state('');
	let autoAmount = '';
	const typedCents = $derived(parseMoney(amount, res?.currency ?? session.currency));
	const badAmount = $derived(t('panel.badAmount', { example: amountExample(res?.currency ?? session.currency) }));
	let note = $state('');
	let reason = $state('');
	let version = $state(0);

	$effect(() => {
		open = id !== null;
		if (id) {
			tab = startTab;
			load(id);
		}
		else (res = null), (folio = null);
	});

	async function load(reservation: string) {
		message = '';
		loadFailed = false;
		try {
			// Both arrive before either shows, so the header never pairs the new stay with the old balance.
			const [fresh, freshFolio] = await Promise.all([api.get<Reservation>(`/api/reservations/${reservation}`), api.get<Folio>(`/api/reservations/${reservation}/folio`)]);
			res = fresh;
			folio = freshFolio;
			edit = Object.fromEntries(res.rooms.map((r) => [r.id, { from: r.from, to: r.to, room: r.roomId ?? '' }]));
			void api.get<{ pinned: ThreadItem[] }>(`/api/reservations/${reservation}/thread`).then((th) => (pinned = th.pinned), () => (pinned = []));
			signed = !!folio.longStay?.agreementOn;
			signedOn = folio.longStay?.agreementOn ?? session.today;
			// The usual payment is what is still owed, so it starts filled in.
			// Follows the balance until the person types their own amount.
			if (dueNow > 0 && (amount === '' || amount === autoAmount)) amount = autoAmount = groupedAmount(dueNow, res.currency);
			rooms = await api.get<Room[]>('/api/rooms');
		await suggestRooms(res);
			await offerMoves(res);
			serviceRequests = await api.get<ServiceRequest[]>('/api/service-requests').then((rows) => rows.filter((x) => x.code === res!.code), () => []);
			extras = await api.get<Extra[]>(`/api/extras?source=${encodeURIComponent(res.source)}`).catch(() => []);
			extraId = extras[0]?.id ?? '';
			stay = res.status === 'confirmed' || res.status === 'pending' ? await api.get<StayState>(`/api/reservations/${reservation}/stay-state`).catch(() => null) : null;
			version++;
		} catch (e) {
			if (res) message = errorText(e);
			else loadFailed = true;
		}
	}

	// Dates and room of each room of the booking, for the form that changes them without dragging on the calendar.
	let edit = $state<Record<string, { from: string; to: string; room: string }>>({});
	// The Undo sends the old dates and room back the same way, so the server prices and checks them like any change.
	async function changeStay(room: ReservationRoom, target = edit[room.id], undoing = false) {
		message = '';
		const was = { from: room.from, to: room.to, room: room.roomId ?? '' };
		try {
			const expected = { from: room.from, to: room.to, roomId: room.roomId ?? '' };
			const r = await api.post<{ total: number; previousTotal: number }>(`/api/reservations/${id}/reschedule`, { reservationRoomId: room.id, from: target.from, to: target.to, roomId: target.room || undefined, expected });
			const now = { ...room, from: target.from, to: target.to, roomId: target.room || room.roomId };
			toasts.show(r.total === r.previousTotal ? t('panel.stayChanged') : t('panel.stayChangedPrice', { total: money(r.total), was: money(r.previousTotal) }), undoing ? {} : { undo: { label: t('common.undo'), run: () => void changeStay(now, was, true) } });
			await load(id!);
			onchange?.();
		} catch (err) {
			const lost = changedText(err, true);
			if (!lost) return void (message = errorText(err));
			await load(id!);
			edit[room.id] = target;
			message = lost;
		}
	}

	// Offer the first room the server says is free and ready for those nights, so the desk can confirm instead of choosing.
	async function suggestRooms(r: Reservation) {
		const used = new Set(Object.values(pick));
		for (const rr of r.rooms) {
			if (rr.roomNumber || pick[rr.id]) continue;
			let answered = true;
			const free = await api.get<{ id: string }[]>(`/api/reservations/${r.id}/free-rooms?reservationRoomId=${rr.id}`).catch(() => ((answered = false), []));
			if (answered) freeIds[rr.id] = new Set(free.map((x) => x.id));
			const first = free.find((x) => !used.has(x.id));
			// The desk may have chosen a room while the answer was on its way; their choice wins.
			if (first && !pick[rr.id]) used.add(first.id);
		}
	}

	const toAssign = $derived(res ? res.rooms.filter((r) => !r.roomNumber && pick[r.id]) : []);
	// What the booking still owes back: a cancelled stay keeps its fee, so only the overpaid part goes back.
	const giveBack = $derived.by(() => {
		if (!folio) return 0;
		const paid = folio.payments.filter((p) => p.method !== 'deposit').reduce((a, p) => a + p.amount - p.refunds.filter((r) => r.status === 'done' || r.status === 'pending').reduce((b, r) => b + r.amount, 0), 0);
		return res?.status === 'cancelled' ? Math.min(paid, Math.max(0, -folio.balance)) : paid;
	});
	// A refund that waits for approval is already asked for, so the headline stops saying "give back".
	const pendingRefund = $derived(folio ? folio.payments.reduce((a, p) => a + p.refunds.filter((r) => r.status === 'pending').reduce((b, r) => b + r.amount, 0), 0) : 0);
	let owedOutAsk = $state(false);
	// A stay with no room never offers Check in: the per-room Assign comes first, then Check in appears.
	const roomless = $derived(res ? res.rooms.some((r) => !r.roomNumber) : false);
	const unfilled = $derived(res ? res.rooms.some((r) => !r.roomNumber && !pick[r.id]) : false);
	// A long stay asks for the open months now and the later months when they fall due, never the whole stay at once.
	const dueNow = $derived.by(() => {
		if (!folio || folio.balance <= 0) return 0;
		const ls = folio.longStay;
		if (!ls) return folio.balance;
		return Math.min(ls.dueNow, folio.balance);
	});
	const owed = $derived(session.effectiveRole !== 'revenue' ? dueNow : 0);
	// The footer method also offers Pay later, so a guest can check in and settle at check-out.
	let chainMethod = $state('cash');
	const owes = $derived(chainMethod === 'later' ? 0 : owed);
	const chainMethods = $derived([...methods, { id: 'later', label: t('panel.payLater') }]);
	const arrival = $derived(res ? res.rooms.map((r) => r.from).sort()[0] : '');
	const later = $derived(arrival > session.today);
	// Rare and risky actions sit in a More menu, away from the main button (design system, Detail 1).
	// The next step comes from what the booking shows now, so it changes as soon as a room or a payment is added.
	const stepKey = $derived(
		!res || (res.status !== 'confirmed' && res.status !== 'pending') ? '' : res.rooms.some((r) => !r.roomNumber) ? 'assign' : folio && folio.balance > 0 ? 'take_payment' : 'check_in'
	);
	const stepText = $derived(
		stepKey === 'assign' ? t('panel.stepAssign') : stepKey === 'take_payment' ? t(folio?.payments.some((p) => p.status === 'done' && p.amount > 0) ? 'panel.stepTakeRest' : 'panel.stepTake') : stepKey === 'check_in' ? (res?.status === 'confirmed' && arrival > session.today ? t('panel.stepCheckInOpens', { day: formatDay(arrival) }) : t('panel.stepCheckIn')) : ''
	);
	const moreItems = $derived(
		res?.status === 'confirmed'
			? [{ label: t('panel.noShow'), onclick: () => run('no-show', undefined, t('panel.noShown'), true), disabled: later, hint: later ? t('error.too_early') : undefined }, { label: t('panel.cancel'), onclick: openCancel, danger: true }]
			: res?.status === 'pending'
				? [{ label: t('panel.cancel'), onclick: openCancel, danger: true }]
				: []
	);
	// Check-in opens on the arrival day, so a later stay can be roomed and paid ahead but not checked in.
	const checkInLabel = $derived.by(() => {
		const assign = toAssign.map((r) => rooms.find((x) => x.id === pick[r.id])?.number).join(' and ');
		const vars = { rooms: assign, amount: money(owes) };
		if (later) return assign && owes ? t('panel.laterAssignTake', vars) : assign ? t('panel.laterAssign', vars) : owes ? t('panel.laterTake', vars) : '';
		if (assign && owes) return t('panel.chainBoth', vars);
		if (assign) return t('panel.chainAssign', vars);
		if (owes) return t('panel.chainTake', vars);
		return t('panel.checkIn');
	});

	// The next step for a stay with no room is in the body, so the footer button takes the person to it.
	const focusAssign = () => document.querySelector<HTMLElement>('dialog .assign select, dialog .assign button')?.focus();

	// Assign, take the balance, then check in. Each step stops the chain when it fails, and the panel
	// reloads either way so the button shows the step that is left.
	async function checkInChain() {
		let failed = '';
		let done = '';
		try {
			if (later) {
				for (const r of toAssign) await api.post(`/api/reservations/${id}/assign`, { roomId: pick[r.id], reservationRoomId: r.id });
				if (owes) await api.post(`/api/folios/${folio!.folioId}/payments`, { method: chainMethod, amount: owes, note: '' });
			} else if (!toAssign.length && !owes) {
				await api.post(`/api/reservations/${id}/check-in`);
			} else {
				// One request on the server: assign, take the balance, check in. It stops at the step that fails.
				for (const r of toAssign.slice(1)) await api.post(`/api/reservations/${id}/assign`, { roomId: pick[r.id], reservationRoomId: r.id });
				await api.post(`/api/reservations/${id}/take-payment-and-check-in`, { roomId: toAssign[0] ? pick[toAssign[0].id] : '', reservationRoom: toAssign[0]?.id, method: chainMethod, amount: owes });
			}
			done = later ? t('panel.readyForArrival') : t('panel.checkedIn');
		} catch (e) {
			failed = errorText(e);
		}
		await load(id!);
		if (done) toasts.show(done); // after the reload, so the panel never shows the old state under the success message
		message = failed;
		onchange?.();
	}

	// Cancel and no-show can be taken back for a moment, so their message carries an Undo.
	async function undoLast(stay: string) {
		try {
			await api.post(`/api/reservations/${stay}/undo`);
			toasts.show(t('panel.undone'));
			if (id === stay) await load(stay);
			onchange?.();
		} catch (e) {
			toasts.show(errorText(e));
		}
	}

	async function run(path: string, body?: unknown, done = '', undoable = false) {
		message = '';
		try {
			const stay = id!;
			await api.post(`/api/reservations/${stay}/${path}`, body);
			await load(id!);
			toasts.show(done, undoable ? { undo: { label: t('common.undo'), run: () => void undoLast(stay) } } : {});
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}

	type Extra = { id: string; name: string; unit: string; price: number };
	let extras = $state<Extra[]>([]);
	let extraId = $state('');
	let extraQty = $state('1');

	async function sellExtra(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		try {
			await api.post(`/api/reservations/${id}/extras`, { extraId, quantity: Number(extraQty) });
			toasts.show(t('panel.extraAdded'));
			extraQty = '1';
			await load(id!);
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}

	let paying = $state(false); // a second press while the first is saving would record the money twice
	async function takePayment(event: SubmitEvent | null, acceptCredit = false, aheadOk = false) {
		event?.preventDefault();
		if (paying) return;
		message = '';
		const cents = parseMoney(amount, res?.currency ?? session.currency);
		if (cents === null) {
			message = badAmount;
			return;
		}
		if (folio?.longStay && !aheadOk && cents > dueNow) return void (ahead = { amount: cents, due: dueNow });
		try {
			paying = true;
			await api.post(`/api/folios/${folio!.folioId}/payments`, { method, amount: cents, note, ...(acceptCredit ? { acceptCredit } : {}) }, crypto.randomUUID());
			overPay = null;
			amount = note = '';
			await load(id!);
			toasts.show(t('panel.paymentTaken'));
			onchange?.();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'over_balance') overPay = { balance: Number(e.detail.balance), amount: cents };
			else message = errorText(e);
		} finally {
			paying = false;
		}
	}

	let refundAsk = $state<string | null>(null);
	// The confirm sits low in a scrolling panel, so it comes into view when it appears.
	$effect(() => { if (refundAsk) document.getElementById('refund-ask')?.parentElement?.scrollIntoView?.({ block: 'nearest' }); });
	async function refund(paymentId: string, cents: number) {
		message = '';
		try {
			const r = await api.post<{ id: string; status: string }>(`/api/payments/${paymentId}/refunds`, { amount: cents, reason });
			// A refund that waits can be withdrawn; one that is done has moved money and cannot.
			const withdraw = () => api.post(`/api/refunds/${r.id}/withdraw`).then(() => (toasts.show(t('panel.refundWithdrawn')), load(id!))).catch((e) => toasts.show(errorText(e)));
			toasts.show(r.status === 'done' ? t('panel.refunded') : t('panel.refundWaits'), r.status === 'done' ? {} : { undo: { label: t('common.undo'), run: () => void withdraw() } });
			reason = '';
			await load(id!);
		} catch (e) {
			message = errorText(e);
		}
	}

	// an arrival whose room is not ready today is offered one that is
	let offers = $state<Record<string, { id: string; number: string }>>({});
	async function offerMoves(r: Reservation) {
		offers = {};
		if (r.status !== 'confirmed') return;
		for (const rr of r.rooms) {
			const now = rooms.find((x) => x.id === rr.roomId);
			if (rr.from !== session.today || !now || now.status === 'clean' || now.status === 'inspect') continue;
			const free = await api.get<{ id: string; number: string }[]>(`/api/reservations/${r.id}/free-rooms?reservationRoomId=${rr.id}`).catch(() => []);
			if (free[0]) offers[rr.id] = free[0];
		}
	}
	// booking sites cancel their own bookings and keep any fee
	const siteNames: Record<string, string> = { booking_com: 'Booking.com', agoda: 'Agoda', expedia: 'Expedia', google: 'Google' };
	const site = $derived(siteNames[(res?.source ?? '').toLocaleLowerCase('en').replace(/[^a-z0-9]+/g, '_')]);
	// Rooms the server says are free for each unassigned room's nights; until it answers every room of the type is offered.
	let freeIds = $state<Record<string, Set<string>>>({});
	// Clean rooms are listed first; the others keep their status in the label.
	const assignRooms = (room: { id: string; roomTypeId: string }) =>
		typeRooms(room.roomTypeId)
			.filter((o) => !freeIds[room.id] || freeIds[room.id].has(o.id))
			.sort((a, b) => Number(rooms.find((r) => r.id === a.id)?.status !== 'clean') - Number(rooms.find((r) => r.id === b.id)?.status !== 'clean'));
	const typeRooms = (typeId: string) => rooms.filter((r) => r.roomTypeId === typeId && r.status !== 'out_of_order').map((r) => ({ id: r.id, label: `${r.number} (${status(r.status)})` }));
	const word = status;
	// The panel is the guest's bill and takes payments, so every figure in it keeps every digit.
	const money = (n: number) => fullMoney(n, res?.currency ?? session.currency);
	// What the desk answered to an extra the hotel arranges, shown next to its bill line.
	type ServiceRequest = { code: string; folioLineId: string | null; service: string; status: 'pending' | 'confirmed' | 'declined' | 'done'; time: string };
	let serviceRequests = $state<ServiceRequest[]>([]);
	const requestNote = (line: FolioLine) => {
		const q = serviceRequests.find((x) => x.folioLineId === line.id);
		return q ? ` · ${t(`panel.request.${q.status}`)}${q.time ? ` ${q.time}` : ''}` : '';
	};
	// A meal is listed once, under Meals, so the extras here leave out the lines of meal packages.
	// shortcut: matched by package name in the line text, replace when folio lines carry their meal order.
	let mealNames = $state<string[]>([]);
	const extraLines = $derived((folio?.lines ?? []).filter((l) => l.kind === 'extra' && !mealNames.some((n) => l.description.startsWith(n))));
	const lineText = (line: FolioLine) => meterText(line.description).replace(/night of (\d{4}-\d{2}-\d{2})/, (_, d) => t('panel.nightOf', { date: formatDay(d) })).replace(/\d{4}-\d{2}-\d{2}/g, (d) => formatDay(d)) + (line.quantity > 1 ? ` × ${line.quantity}` : '');
	// A long stay month shows its total, and below it what is in there besides the room.
	const monthNote = (periodId: string, dueOn: string) => {
		const lines = folio!.lines.filter((l) => l.periodId === periodId && l.kind !== 'room').map((l) => `${lineText(l)} ${money(l.amount)}`);
		return lines.length ? t('panel.monthIncludes', { day: formatDay(dueOn), lines: lines.join(', ') }) : t('panel.monthDue', { day: formatDay(dueOn) });
	};
	// A long stay is invoiced month by month, and the charges outside the months on their own.
	const bills = $derived.by(() => {
		const long = folio?.longStay;
		if (!long) return [];
		const months = long.periods.filter((m) => m.status === 'open' || m.status === 'issued').map((m) => ({ id: m.id, label: t('invoice.month', { seq: m.seq }), balance: m.owed, total: m.total }));
		return long.otherTotal > 0 ? [...months, { id: '', label: t('invoice.otherCharges'), balance: long.otherOwed, total: long.otherTotal }] : months;
	});
	let picked = $state<string | null>(null);
	// The newest sent month until the desk picks another.
	const bill = $derived(bills.find((b) => b.id === picked) ?? bills.findLast((b) => b.id !== '') ?? bills[0]);
	// The written agreement of a long stay, shown only where a tax rule reads one.
	let signed = $state(false);
	let signedOn = $state('');
	const agreementChanged = $derived(!!folio?.longStay && (signed ? signedOn : '') !== (folio.longStay.agreementOn ?? ''));
	async function saveAgreement(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		try {
			await api.put(`/api/reservations/${id}/written-agreement`, { on: signed ? signedOn : null });
			toasts.show(t('panel.agreementSaved'));
			await load(id!);
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}
	const canMoney = $derived(session.effectiveRole !== 'revenue');
	// Passport details go only to the roles that see the guest's contact details.
	// Pricing a stay is the rates permission: owner, manager and revenue, as on the server.
	const canRent = $derived(['owner', 'manager', 'revenue'].includes(session.effectiveRole ?? ''));
	const canDocs = $derived(['owner', 'manager', 'front_desk'].includes(session.effectiveRole ?? ''));
	const tabs = $derived([{ id: 'booking', label: t('panel.tabBooking') }, ...(folio && canMoney ? [{ id: 'money', label: folio.payments.length ? `${t('panel.tabMoney')} (${folio.payments.length})` : t('panel.tabMoney') }] : []), ...(canDocs ? [{ id: 'documents', label: t('panel.tabDocuments') }] : []), { id: 'notes', label: t('panel.tabNotes') }]);
</script>

<SidePanel title={res ? res.guest.name : t('panel.loading')} wide bind:open onclose={onclose}>
	{#snippet meta()}
		{#if res}
			<StatusBadge tone={tones[res.status]}>{status(res.status)}</StatusBadge>
			<span>{res.code}</span>
			<span>{t('panel.source', { source: sourceName(res.source) })}</span>
			{#if res.policyVersion}<span>{t('panel.policyAccepted')}</span>{/if}
			{#if canMoney && folio}<strong class="due-line">{folio.balance > 0 ? t(res.status === 'cancelled' ? 'panel.cancelFeeDue' : res.status === 'no_show' ? 'panel.noShowFeeDue' : 'panel.balanceDue', { amount: money(folio.balance) }) : folio.balance < 0 ? (res.status === 'cancelled' ? (pendingRefund > 0 && giveBack === 0 ? t('panel.cancelRefundWaits', { fee: money(folio.total), amount: money(pendingRefund) }) : t('panel.cancelRefundDue', { fee: money(folio.total), amount: money(-folio.balance) })) : `${t('panel.creditToReturn')} ${money(-folio.balance)}`) : t(res.status === 'cancelled' ? (folio.total > 0 ? 'panel.cancelSettled' : 'panel.cancelNoFee') : res.status === 'no_show' || res.status === 'checked_out' ? 'panel.settled' : pendingRefund > 0 ? 'panel.refundWaitsHead' : folio.paid > 0 ? 'panel.paidInFull' : 'panel.nothingPaid', { fee: money(folio.total), amount: money(pendingRefund) })}</strong>{/if}
		{/if}
	{/snippet}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if !connection.online}<p class="notice" role="status">{t('panel.offline')}</p>{/if}
	{#if loadFailed}
		<p class="notice danger" role="alert">{t('panel.loadFailed')}</p>
		<p class="muted">{t('panel.loadFailedBody')}</p>
		<div><Button variant="secondary" onclick={() => id && load(id)}>{t('common.retry')}</Button></div>
	{:else if res}
		<Segmented options={tabs} bind:value={tab} />

		{#if tab === 'booking'}
			{#if stepText && !(stepKey === 'assign' && res.status === 'confirmed' && !later)}<p class="steps" data-step={stepKey}>{stepText}</p>{/if}
		{#if folio?.longStay}<p>{folio.longStay.deposit.due ? t('panel.longStayNoteDeposit', { amount: money(folio.longStay.deposit.due) }) : t('panel.longStayNote')}</p>{/if}

			{#each res.rooms as room (room.id)}
				<PanelSection title={t('panel.stay')}>
					<dl class="facts">
						<dt>{t('panel.dates')}</dt>
						<dd>{stayText(room.from, room.to, room.nights.length)}</dd>
						<dt>{t('booking.roomType')}</dt>
						<dd>{room.roomTypeName}</dd>
						<dt>{t('panel.guests')}</dt>
						<dd>{guestsText(room.adults, room.children)}</dd>
						{#if room.roomNumber && res.status !== 'cancelled'}
							<dt>{t('panel.chooseRoom')}</dt>
							<dd>{t('panel.room', { number: room.roomNumber })}</dd>
						{/if}
					</dl>
					{#if offers[room.id]}
						<p class="notice">{t('panel.notReady', { number: room.roomNumber ?? '', other: offers[room.id].number })}</p>
						<div><Button variant="secondary" disabled={!connection.online} onclick={() => changeStay(room, { from: room.from, to: room.to, room: offers[room.id].id })}>{t('panel.moveTo', { number: offers[room.id].number })}</Button></div>
					{/if}
					{#if (res.status === 'confirmed' || res.status === 'pending') && !room.roomNumber}
						<div class="assign">
							<Select label={t('panel.chooseRoom')} options={[{ id: '', label: t('panel.noRoomYet') }, ...assignRooms(room)]} bind:value={pick[room.id]} />
							<Button variant="secondary" disabled={!pick[room.id]} onclick={() => run('assign', { roomId: pick[room.id], reservationRoomId: room.id }, t('panel.assigned'))}>{t('panel.assign')}</Button>
						</div>
					{/if}
					{#if (res.status === 'confirmed' || res.status === 'pending' || res.status === 'checked_in') && edit[room.id]}
						<details>
							<summary>{t(res.status === 'checked_in' ? 'panel.changeDeparture' : 'panel.changeStay')}</summary>
							<form class="change" onsubmit={(ev) => { ev.preventDefault(); changeStay(room); }}>
								<FormGrid>
									{#if res.status !== 'checked_in'}<Field label={t('booking.arrival')} type="date" bind:value={edit[room.id].from} />{/if}
									<Field label={t('booking.departure')} type="date" bind:value={edit[room.id].to} />
								</FormGrid>
								{#if room.roomId && res.status !== 'checked_in'}
									<Select label={t('panel.chooseRoom')} options={typeRooms(room.roomTypeId)} bind:value={edit[room.id].room} />
								{/if}
								<div><Button type="submit" variant="secondary">{t('panel.saveStay')}</Button></div>
							</form>
						</details>
					{/if}
				</PanelSection>
			{/each}

			{#if folio?.longStay && canDocs && id && ['pending', 'confirmed', 'checked_in'].includes(res.status)}{#key version}<MeterBlock {id} />{/key}{/if}
			{#if folio?.longStay && canRent && id && ['pending', 'confirmed', 'checked_in'].includes(res.status)}<RenewBlock {id} periods={folio.longStay.periods} currency={res.currency} onchange={() => { void load(id!); onchange?.(); }} />{/if}
			{#if folio?.longStay && canDocs && id && res.status === 'checked_in'}<NoticeBlock {id} onchange={() => { void load(id!); onchange?.(); }} />{/if}

			{#if folio?.longStay?.agreementNeeded && canDocs && ['pending', 'confirmed', 'checked_in'].includes(res.status)}
				<form class="agreement" onsubmit={saveAgreement}>
					<Checkbox label={t('panel.agreement')} bind:checked={signed} />
					{#if signed}<Field label={t('panel.agreementOn')} type="date" bind:value={signedOn} />{/if}
					<small class="muted">{t('panel.agreementHint')}</small>
					{#if agreementChanged}<div><Button type="submit" variant="secondary" disabled={!connection.online || (signed && !signedOn)}>{t('panel.agreementSave')}</Button></div>{/if}
				</form>
			{/if}

			{#if res.status === 'confirmed' && owed}
				<div class="pay">
					<PanelSection title={later ? t('panel.payAhead') : t('panel.payAtCheckIn')}><Choice label={later ? t('panel.payAhead') : t('panel.payAtCheckIn')} hideLabel options={chainMethods} value={chainMethod} onchange={(id) => (chainMethod = id)} /></PanelSection>
				</div>
			{/if}

			{#if pinned.length}
				<PanelSection title={t('panel.pinnedNotes')}>
					<ul class="svc">{#each pinned as n (n.id)}<li>{n.body}</li>{/each}</ul>
				</PanelSection>
			{/if}

			{#if extraLines.length}
				<PanelSection title={t('panel.services')}>
					<table class="lines" aria-label={t('panel.services')}><tbody>{#each extraLines as l (l.id)}<tr><td>{lineText(l)}{requestNote(l)}</td><td class="num">{money(l.amount)}</td></tr>{/each}</tbody></table>
				</PanelSection>
			{/if}

			{#if canDocs && id && res.rooms[0]}
				<MealsBlock {id} bind:names={mealNames} canAdd={['pending', 'confirmed', 'checked_in'].includes(res.status)} roomId={res.rooms[0].roomId} roomTypeId={res.rooms[0].roomTypeId} roomNumber={res.rooms[0].roomNumber ?? ''} guests={res.rooms.reduce((n, r) => n + r.adults + r.children, 0)} currency={res.currency} onchange={() => { void load(id!); onchange?.(); }} />
			{/if}

			{#if res.guest.email || res.guest.phone}
				{#key res.id}<KioskSignature id={res.id} />{/key}
				{#key res.id}<ArrivalPanel id={res.id} />{/key}
				<PanelSection title={t('panel.guest')}>
				<dl class="facts">
					{#if res.guest.email}<dt>{t('panel.email')}</dt><dd>{res.guest.email}</dd>{/if}
					{#if res.guest.phone}<dt>{t('panel.phone')}</dt><dd>{res.guest.phone}</dd>{/if}
				</dl>
			</PanelSection>
			{/if}

			{#if (res.status === 'confirmed' || res.status === 'pending') && id}<CancelRisk {id} {version} />{/if}

		{:else if tab === 'money' && folio && canMoney}
			{@const title = folio.longStay ? t('panel.monthly') : t('panel.folio')}
			<PanelSection {title}>
				<table class="lines" aria-label={title}>
					<tbody>
						{#each folio.longStay?.periods ?? [] as m (m.id)}
							<tr>
								<td><span class="mtitle">{t('panel.month', { seq: m.seq, from: formatDay(m.from), to: formatDay(m.to) })}</span> <span class="mmeta"><StatusBadge tone="neutral">{t(m.owed <= 0 && m.total > 0 ? 'panel.bill.paid' : `panel.bill.${m.status}`)}</StatusBadge> <small class="muted note">{monthNote(m.id, m.dueOn)}</small></span>{#if canDocs}<LateFeeWaiver month={m} currency={folio.currency} canWaive={!!folio.longStay?.canWaive} onchange={() => { void load(id!); onchange?.(); }} />{/if}</td>
								<td class="num">{money(m.total)}</td>
							</tr>
						{/each}
						{#each folio.lines.filter((l) => !l.periodId) as line (line.id)}
							<tr><td>{lineText(line)}</td><td class="num">{money(line.amount)}</td></tr>
						{/each}
					</tbody>
					<tfoot>
						<tr><th scope="row">{t('panel.total')}</th><td class="num">{money(folio.total)}</td></tr>
						<tr><th scope="row">{t('panel.paid')}</th><td class="num">{money(folio.paid)}</td></tr>
						{#if folio.refunded}<tr><th scope="row">{t('panel.refundedTotal')}</th><td class="num">{money(folio.refunded)}</td></tr>{/if}
						<tr class="due"><th scope="row">{t(folio.balance < 0 ? 'panel.creditToReturn' : 'panel.balance')}</th><td class="num">{money(Math.abs(folio.balance))}</td></tr>
					</tfoot>
				</table>
			</PanelSection>

			{#if folio.longStay}
				{#key version}<RecurringCharges id={res.id} currency={folio.currency} canEnd={canDocs && ['pending', 'confirmed', 'checked_in'].includes(res.status)} onchange={() => { void load(id!); onchange?.(); }} />{/key}
				<DepositBlock id={res.id} deposit={folio.longStay.deposit} balance={folio.balance} currency={folio.currency} status={res.status} onchange={() => { void load(id!); onchange?.(); }} />
			{/if}

			{#if !folio.longStay}
				<InvoiceBlock folioId={folio.folioId} balance={folio.balance} total={folio.total} currency={folio.currency} guestName={res?.guest.name ?? ''} />
			{:else if bill}
				{#if bills.length > 1}<Choice label={t('invoice.for')} options={bills} value={bill.id} onchange={(v) => (picked = v)} />{/if}
				{#key bill.id}
					<InvoiceBlock folioId={folio.folioId} billingPeriodId={bill.id || undefined} balance={bill.balance} total={bill.total} currency={folio.currency} guestName={res?.guest.name ?? ''} />
				{/key}
			{/if}

			{#if folio.payments.length}
				<PanelSection title={t('panel.payments')}>
					{#each folio.payments as p (p.id)}
						<div class="pay">
							<span>{p.method === 'deposit' ? t('deposit.title') : methods.find((m) => m.id === p.method)?.label} {money(p.amount)}{p.note ? `, ${p.note}` : ''}</span>
							<StatusBadge tone={p.status === 'paid' ? 'success' : 'neutral'}>{word(p.status)}</StatusBadge>
							{#each p.refunds as r (r.id)}<small class="muted">{t('panel.refundLine', { amount: money(r.amount) })}</small><StatusBadge tone={refundTones[r.status]}>{word(r.status)}</StatusBadge>{#if r.status === 'rejected' && r.decidedReason}<small class="muted">{t('panel.refundRejectedWhy', { reason: r.decidedReason })}</small>{/if}{/each}
						</div>
					{/each}
				</PanelSection>
			{/if}

			{#if folio.balance > 0}
			<PanelSection title={t('panel.takePayment')}>
				<form id="payment-form" class="take pay-form" onsubmit={(e) => takePayment(e)}>
					<div class="method"><Choice label={t('panel.method')} options={methods} value={method} onchange={(id) => (method = id)} /></div>
					<Field label={t('panel.amount')} inputmode="decimal" unit={currencySymbol(res?.currency ?? session.currency)} format={(v) => liveAmount(v, res?.currency ?? session.currency)} bind:value={amount} error={amount.trim() && typedCents === null ? badAmount : undefined} />
					<Field label={t('panel.note')} bind:value={note} maxlength={500} />
				</form>
				{#if amount.trim() === ''}<small class="muted">{t('panel.enterAmount')}</small>{/if}
			</PanelSection>
			{/if}

			{#if extras.length && res.status !== 'cancelled' && res.status !== 'no_show' && res.status !== 'checked_out'}
				<PanelSection title={t('panel.extra')}>
					<form class="take" onsubmit={sellExtra}>
						<div class="method"><Select label={t('panel.extraWhich')} options={extras.map((x) => ({ id: x.id, label: `${x.name} (${money(x.price)})` }))} bind:value={extraId} /></div>
						<Field label={t('panel.extraQty')} inputmode="numeric" bind:value={extraQty} />
						<Button type="submit" variant="secondary" disabled={!Number(extraQty)}>{t('panel.addExtra')}</Button>
					</form>
				</PanelSection>
			{/if}

			{#if folio.payments.some((p) => p.method !== 'deposit')}
				<details>
					<summary>{t('panel.refund')}</summary>
					{#if giveBack === 0}<p class="muted">{pendingRefund > 0 ? t('panel.refundWaitsHead', { amount: money(pendingRefund) }) : t('panel.nothingToGiveBack')}</p>{:else}<p class="due-line">{t('panel.giveBackAmount', { amount: money(giveBack) })}</p>
					<Field label={t('panel.refundReason')} bind:value={reason} maxlength={500} />
				{#if reason.trim() === ''}<small class="muted">{t('panel.refundNeedsReason')}</small>{/if}
					<p class="row">
						{#each folio.payments.filter((p) => p.method !== 'deposit') as p (p.id)}
							{@const unrefunded = p.amount - p.refunds.filter((r) => r.status === 'done' || r.status === 'pending').reduce((a, r) => a + r.amount, 0)}
						<!-- A cancelled booking keeps its fee, so only what the guest overpaid can go back. -->
						{@const left = res.status === 'cancelled' ? Math.min(unrefunded, Math.max(0, -folio.balance)) : unrefunded}
						{#if left > 0}
							{#if refundAsk === p.id}
								<span id="refund-ask">{t('panel.refundAsk', { amount: money(left), reason: reason.trim() })}</span>
								<Button variant="primary" onclick={() => { refundAsk = null; void refund(p.id, left); }}>{t('panel.refundConfirm')}</Button>
								<Button variant="quiet" onclick={() => (refundAsk = null)}>{t('common.cancel')}</Button>
							{:else}
								<Button variant="secondary" disabled={reason.trim() === ''} onclick={() => (refundAsk = p.id)}>{t('panel.refundRest', { amount: money(left) })}</Button>
							{/if}
						{/if}
						{/each}
					</p>
{/if}</details>
			{/if}
		{:else if tab === 'documents' && canDocs}
			<RegistrationForm id={res.id} guestName={res.guest.name} onsaved={() => onchange?.()} />
		{:else}
			{#if id}<Thread reservationId={res.id} {version} onundo={() => { void load(id!); onchange?.(); }} />{/if}
		{/if}
	{/if}
	{#snippet actions()}
		{#if res}
			{#if moreItems.length}<span class="more"><MoreMenu label={t('panel.more')} items={moreItems} /></span>{/if}
			<fieldset class="footer" disabled={!connection.online}>
		{#if tab === 'documents' && canDocs}
				<Button type="submit" form="registration-form">{t('panel.saveRegistration')}</Button>
			{:else if tab === 'money' && folio && folio.balance > 0 && canMoney}
				<Button type="submit" form="payment-form" disabled={paying || typedCents === null}>{t('panel.takePayment')}</Button>
			{:else if res.status === 'confirmed'}
				
				<div class="chain">
					{#if roomless && !later}<Button onclick={focusAssign}>{t('panel.chooseARoom')}</Button>{:else if checkInLabel}<Button disabled={unfilled} onclick={checkInChain}>{checkInLabel}</Button>{:else}<small class="muted">{t('panel.checkInLater', { day: formatDay(arrival) })}</small>{/if}
				</div>
			{:else if res.status === 'pending'}
				<Button onclick={() => run('confirm-payment', undefined, t('panel.paymentConfirmed'))}>{t('panel.confirmPayment')}</Button>
			{:else if res.status === 'checked_in'}
				{@const takeFirst = owed > 0 && canMoney}
				<Button variant={!takeFirst && res.rooms.every((r) => r.to <= session.today) ? 'primary' : 'secondary'} onclick={checkOutClick}>{t('panel.checkOut')}</Button>
				{#if takeFirst}<Button onclick={() => (tab = 'money')}>{t('panel.takePayment')}</Button>{/if}
			{/if}
			</fieldset>
		{/if}
	{/snippet}
</SidePanel>

{#if cancelling}
	<Dialog title={t(site ? 'panel.siteCancelTitle' : 'panel.cancelTitle', { guest: res?.guest.name ?? '' })} open={true} onclose={() => (cancelling = false)}>
		<p>{site ? t('panel.siteCancelBody', { site }) : t('panel.cancelBody')}</p>
		<div class="fee" role="status">
			{#if !site}{#if cancelFee === null}
				<p>{t('cancelFee.loading')}</p>
			{:else if cancelFee === 'failed'}
				<p>{t('cancelFee.failed')}</p>
			{:else if cancelFee.free}
				<p class="due-line">{t('cancelFee.free')}</p>
			{:else}
				<p class="due-line">{t('cancelFee.fee', { what: cancelFee.what, fee: money(cancelFee.fee) })}</p>
			{/if}{/if}
			{#if cancelFee && cancelFee !== 'failed'}
				{#if cancelFee.paid}<p>{t('cancelFee.paid', { paid: money(cancelFee.paid) })}</p>{/if}
				{#if cancelFee.refund}<p>{t('cancelFee.refund', { refund: money(cancelFee.refund) })}</p>{/if}
				{#if cancelFee.owed}<p>{t('cancelFee.owed', { owed: money(cancelFee.owed) })}</p>{/if}
			{/if}
			{#if folio?.longStay && folio.longStay.deposit.held > 0}<p>{t('panel.cancelDeposit', { amount: money(folio.longStay.deposit.held) })}</p>{/if}
		</div>
		{#snippet actions()}
			<Button
				variant="secondary"
				onclick={() => {
					cancelling = false;
					run('cancel', undefined, t('panel.cancelled'), true);
				}}>{t(site ? 'panel.siteCancelConfirm' : 'panel.cancelConfirm')}</Button
			>
			<Button onclick={() => (cancelling = false)}>{t('panel.keepBooking')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if early && id}
	<EarlyCheckOut {id} cost={early} manager={canWaive} onclose={() => (early = null)} ondone={() => { early = null; toasts.show(t('panel.checkedOut')); void load(id!); onchange?.(); }} />
{/if}

{#if lateFee}
	<Dialog title={t('lateFee.title', { guest: res?.guest.name ?? '' })} open={true} onclose={() => (lateFee = null)}>
		<p class="due-line">{t('lateFee.late', { cutoff: lateFee.cutoff, fee: money(lateFee.fee) })}</p>
		{#if canWaive}
			<Field label={t('lateFee.waiveReason')} bind:value={waiveReason} />
			{#if !waiveReason.trim()}<p class="muted">{t('lateFee.waiveNeeded')}</p>{/if}
		{/if}
		{#snippet actions()}
			<Button
				onclick={() => {
					const fee = lateFee?.fee ?? 0;
					lateFee = null;
					void run('check-out', undefined, t('lateFee.done', { fee: money(fee) }));
				}}>{t('lateFee.confirm', { fee: money(lateFee?.fee ?? 0) })}</Button
			>
			{#if canWaive}<Button variant="secondary" disabled={!waiveReason.trim()} onclick={waiveAndCheckOut}>{t('lateFee.waive')}</Button>{/if}
			<Button variant="secondary" onclick={() => (lateFee = null)}>{t('lateFee.keep')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if shorter}
	<Dialog title={t('earlyOut.title')} open={true} onclose={() => (shorter = null)}>
		<p>{t('earlyOut.shorter', { total: money(shorter.total), before: money(shorter.previousTotal) })}</p>
		{#if shorter.balance}<p class="due-line">{t(shorter.balance > 0 ? 'earlyOut.owes' : 'earlyOut.credit', { amount: money(Math.abs(shorter.balance)) })}</p>{/if}
		{#snippet actions()}
			<Button onclick={() => { shorter = null; void run('check-out', undefined, t('panel.checkedOut')); }}>{t('panel.checkOut')}</Button>
			<Button variant="quiet" onclick={() => (shorter = null)}>{t('panel.owedOutBack')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if owedOutAsk && folio}
	<Dialog title={t('panel.owedOutTitle')} open={true} onclose={() => (owedOutAsk = false)}>
		<p class="due-line">{t('panel.owedOut', { amount: money(folio.balance) })}</p>
		{#snippet actions()}
			<Button variant="secondary" onclick={() => void doCheckOut()}>{t('panel.owedOutConfirm')}</Button>
			<Button onclick={() => (owedOutAsk = false)}>{t('panel.owedOutBack')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if ahead}
	<Dialog title={t('panel.aheadTitle')} open={true} onclose={() => (ahead = null)}>
		<p>{t('panel.aheadBody', { amount: money(ahead.amount), due: money(ahead.due) })}</p>
		{#snippet actions()}
			<Button onclick={() => { ahead = null; void takePayment(null, false, true); }}>{t('panel.aheadConfirm', { amount: money(ahead?.amount ?? 0) })}</Button>
			<Button variant="secondary" onclick={() => (ahead = null)}>{t('panel.changeAmount')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if overPay}
	<Dialog title={t('panel.overTitle')} open={true} onclose={() => (overPay = null)}>
		<p>{t('panel.balanceDue', { amount: money(overPay.balance) })}</p>
		<p>{t('panel.overEntered', { amount: money(overPay.amount) })}</p>
		<p>{t('error.over_balance', { amount: money(overPay.amount - overPay.balance) })}</p>
		{#snippet actions()}
			<Button onclick={() => void takePayment(null, true, true)}>{t('panel.recordCredit')}</Button>
			<Button variant="secondary" onclick={() => (overPay = null)}>{t('panel.changeAmount')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	.mtitle { display: block; }
	.mmeta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-2); margin-block-start: var(--space-1); }
	fieldset.footer {
		display: contents;
	}
	p {
		margin: 0;
	}
	.fee {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.due-line {
		color: var(--color-text);
		font: var(--font-body-strong);
	}
	.svc {
		margin: 0;
		padding-inline-start: var(--space-6);
	}
	.facts {
		display: grid;
		grid-template-columns: var(--label-width) 1fr;
		gap: var(--space-2) var(--gap-group);
		margin: 0;
		font: var(--font-body);
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
	}
	.assign {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: end;
		gap: var(--gap-related);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.change {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding-block-start: var(--space-2);
	}
	/* The long label may wrap on a phone, so the button grows instead of being cut. */
	.more { margin-inline-end: auto; }
	.chain { display: flex; flex: 1 1 auto; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--gap-related); min-inline-size: 0; }
	.steps {
		font: var(--font-body-strong);
	}
	.muted {
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	.lines {
		inline-size: 100%;
		border-collapse: collapse;
		font: var(--font-body);
	}
	.lines td,
	.lines th {
		padding: var(--space-1) 0;
		text-align: start;
		font-weight: var(--font-weight-regular);
	}
	.lines .num {
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	tfoot tr:first-child > * {
		border-block-start: var(--border-width) solid var(--color-divider);
		padding-block-start: var(--space-2);
	}
	.due > * {
		font: var(--font-heading);
		padding-block-start: var(--space-2);
	}
	.pay {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-body);
	}
	.take.pay-form {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.method {
		grid-column: 1 / -1;
	}
	.take {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		align-items: end;
		gap: var(--gap-related);
	}
	.agreement {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.note {
		display: block;
	}
	summary {
		cursor: pointer;
		font: var(--font-control);
	}
</style>
