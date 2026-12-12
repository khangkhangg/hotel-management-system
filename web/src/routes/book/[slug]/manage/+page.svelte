<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { pickLocale } from '#lib/guest/locale.ts';
	import { createBooking } from '#lib/guest/booking.svelte.ts';
	import ManageShell from '#lib/guest/parts/ManageShell.svelte';
	import { guestDay, guestTime } from '#lib/guest/monthly.ts';
	import { timeLeft } from '#lib/guest/countdown.ts';
	import { cancelNote } from '#lib/guest/cancellation.ts';
	import GuestVoice from '#lib/guest/GuestVoice.svelte';
	import ChangeDates from '#lib/guest/ChangeDates.svelte';
	import Bills from '#lib/guest/Bills.svelte';
	import type { Bills as LongBills } from '#lib/guest/monthly.ts';
	import CheckInOnline from '#lib/guest/CheckInOnline.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import GuestMeals, { type Meals } from '#lib/guest/GuestMeals.svelte';
	import Field from '#lib/ui/Field.svelte';
	import ServiceRequest from '#lib/guest/mystay/ServiceRequest.svelte';
	import { statusTone, type Request, type Service } from '#lib/guest/mystay/mystay.ts';
	import ArrivalCard from '#lib/guest/ArrivalCard.svelte';
	import type { Arrival } from '#lib/guest/arrival.ts';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';

	type View = {
		guest: string; adults: number; children: number;
		total: number;
		due: number;
		holdUntil?: string;
		code: string;
		status: string;
		from: string;
		to: string;
		changeRequest?: { from: string; to: string };
		currency: string;
		paid: number;
		cancellable: boolean;
		refund: number;
		penalty: number;
		hotelRefund: number;
		hotel: string;
		room: string;
		requests?: string;
		serviceRequests?: Request[];
		arrivalTime?: string;
		email: string;
		source: string; long?: boolean; holdEnded?: boolean;
		address: string;
		arrival: Arrival | null;
	};

	const slug = page.params.slug;
	const token = $derived(page.url.searchParams.get('token')); // "Get a new link" drops it without a reload
	const saved = (() => {
		try {
			return localStorage.getItem('guest-locale') ?? undefined;
		} catch {
			return undefined;
		}
	})();
	let { data } = $props();
	const b = createBooking(() => data.info, slug ?? '',{ preview: true });
	b.locale = pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, saved, browser: navigator.languages, fallback: data.info.defaultLocale ?? 'en' });
	const locale = $derived(b.locale);
	const t = b.t;
	let now = $state(Date.now());

	let view = $state<View | null>(null);
	let bills = $state<LongBills | null>(null);
	let invalid = $state(false);
	let offline = $state(false);
	let legal = $state<{ name: string; taxCode: string; address: string; phone: string; email: string } | null>(null);
	let code = $state('');
	let email = $state('');
	let sent = $state(false);
	let wait = $state(0);
	let message = $state('');
	let confirming = $state(false);
	// A star tapped in the review email is sent by the chat panel, so that link opens it.
	let panel = $state<'' | 'dates' | 'chat' | 'extras' | 'meals'>(page.url.searchParams.get('stars') ? 'chat' : '');
	let extras = $state<{ id: string; name: string; unit: string; price: number }[]>([]);
	let services = $state<Service[]>([]);
	let busy = $state(false);
	let pick = $state('');
	let meals = $state<Meals | null>(null);
	const loadMeals = () =>
		api
			.get<Meals>(`/api/manage/${token}/meals?lang=${locale}`)
			.then((m) => (meals = m))
			.catch(() => undefined);

	const money = (n: number) => formatMoney(n, view?.currency ?? 'USD', locale);

	const load = () =>
		api
			.get<View>(`/api/manage/${token}`)
			.then(async (v) => {
				bills = v.long ? await api.get<LongBills>(`/api/manage/${token}/bills`) : null;
				view = v;
			})
			.catch((e) => {
				if (e instanceof TypeError) offline = true;
				else invalid = true;
			});

	$effect(() => {
		document.documentElement.lang = b.locale;
		document.documentElement.dir = b.dir;
	});

	onMount(() => {
		// The confirmation page leaves the code and email for this tab only; the emailed link still opens the booking.
		try { const k = JSON.parse(sessionStorage.getItem(`guest-manage:${slug}`) ?? 'null'); if (k) { code = k.code ?? ''; email = k.email ?? ''; } } catch { /* no prefill */ }
		const tick = setInterval(() => (now = Date.now()), 30_000);
		api
			.get<{ legal: NonNullable<typeof legal>; extras: typeof extras; services: Service[] }>(`/api/public/${slug}`)
			.then((i) => { legal = i.legal;
				services = i.services ?? []; extras = i.extras; })
			.catch(() => undefined);
		return () => clearInterval(tick);
	});
	$effect(() => {
		if (token) {
			load();
			loadMeals();
		} else {
			view = null;
			meals = null;
			bills = null;
			invalid = false;
		}
	});

	async function requestLink(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		message = '';
		try {
			await api.post(`/api/public/${slug}/manage-link`, { code, email });
			sent = true;
			wait = 60;
			const tick = setInterval(() => {
				wait -= 1;
				if (wait <= 0) clearInterval(tick);
			}, 1000);
		} catch (e) {
			message = e instanceof ApiError && e.code === 'slow_down' ? t('guest.error.slow_down') : t('guest.error.generic');
		}
		busy = false;
	}

	async function resend() {
		await api.post(`/api/manage/${token}/resend`);
		message = t('manage.resent');
	}

	async function addExtra(x: (typeof extras)[number]) {
		busy = true;
		try {
			await api.post(`/api/manage/${token}/extras`, { id: x.id, quantity: 1 });
			panel = '';
			pick = '';
			message = t('manage.extras.added', { name: x.name });
			load();
		} catch {
			message = t('guest.error.generic');
		}
		busy = false;
	}

	async function cancel() {
		busy = true;
		try {
			const r = await api.post<{ refund: number; penalty: number; refundPending: boolean }>(`/api/manage/${token}/cancel`);
			message = (view?.hotelRefund ?? 0) > 0 ? t('manage.cancelledPaidHotel', { amount: money(view?.hotelRefund ?? 0) }) : r.refundPending ? t('manage.cancelledPending') : r.refund > 0 ? t('manage.cancelledRefund', { amount: money(r.refund) }) : t('manage.cancelled');
			await load();
			confirming = false;
		} catch {
			message = t('guest.error.generic');
		}
		busy = false;
	}
</script>

<svelte:head>
	<title>{t('guest.manage')}</title>
	<meta name="robots" content="noindex,nofollow" />
</svelte:head>

<ManageShell {b}>
<main id="main" class="page">
	<p><Button variant="secondary" icon={b.dir === 'rtl' ? 'right' : 'left'} href={`/book/${slug}`}>{t('guest.backToHotel')}</Button></p>
	<h2 class="title">{t('guest.manage')}</h2>
	{#if offline}
		<StatusChip tone="offline" text={t('guest.offline')}>
			<Button
				variant="secondary"
				onclick={() => {
					offline = false;
					load();
				}}>{t('guest.tryAgain')}</Button
			>
		</StatusChip>
	{/if}
	{#if message}<p role="status">{message}</p>{/if}

	{#if !token}
		{#if sent}
			<p role="status">{t('manage.sent')}</p>
			{#if wait > 0}<p class="muted">{t('manage.resendWait', { seconds: wait })}</p>{:else}<div><Button variant="quiet" onclick={() => (sent = false)}>{t('manage.newLink')}</Button></div>{/if}
		{:else}
			<form class="stack" onsubmit={requestLink}>
				<p class="muted">{t('manage.intro')}</p>
				<Field label={t('guest.done.code')} bind:value={code} />
				<Field label={t('guest.email')} type="email" autocomplete="email" bind:value={email} />
				<Button type="submit" disabled={busy || !code.trim() || !email.trim()}>{t('manage.sendLink')}</Button>
			</form>
		{/if}
	{:else if invalid}
		<StatusChip tone="error" text={t('manage.invalid')} />
		<Button href={`/book/${slug}/manage`}>{t('manage.newLink')}</Button>
	{:else if !view}
		<!-- Holds the booking's place while it loads, so the page does not flash empty. -->
		<div class="card loading" role="status" aria-busy="true"><p class="muted">{t('guest.loadingBooking')}</p></div>
	{:else if view}
		{#if view.arrival}<ArrivalCard arrival={view.arrival} {t} />{/if}
		<section class="card stack">
			<h2>{view.hotel}</h2>
			<p class="muted">{view.address}</p>
			<dl class="facts">
				<div><dt>{t('guest.done.code')}</dt><dd><strong>{view.code}</strong></dd></div>
				<div><dt>{t('manage.status')}</dt><dd><strong>{t(`manage.state.${view.status}`)}</strong></dd></div>
				<div><dt>{t('guest.stay.title')}</dt><dd><bdi>{guestDay(view.from, locale)}</bdi> → <bdi>{guestDay(view.to, locale)}</bdi> · {t('guest.nights', { count: Math.round((Date.parse(view.to) - Date.parse(view.from)) / 86400000) })}</dd></div>
				{#if view.guest}<div><dt>{t('guest.guests')}</dt><dd>{view.guest} · {t('guest.stay.guests', { adults: view.adults || 1, children: view.children || 0 })}</dd></div>{/if}
				{#if view.room}<div><dt>{t('manage.room')}</dt><dd>{view.room}</dd></div>{/if}
				{#if view.arrivalTime}<div><dt>{t('guest.manage.arrival')}</dt><dd><bdi>{view.arrivalTime}</bdi></dd></div>{/if}
				{#if view.email}<div><dt>{t('manage.email')}</dt><dd>{view.email}</dd></div>{/if}
			</dl>
			{#if view.changeRequest}<p role="status">{t('manage.dates.waiting', { from: guestDay(view.changeRequest.from, locale), to: guestDay(view.changeRequest.to, locale) })}</p>{/if}
			{#if view.requests}<p>{t('guest.manage.requests')}: {view.requests}</p>{/if}
			{#each view.serviceRequests ?? [] as r (r.id)}
				{@const status = view.status === 'cancelled' && r.status !== 'done' ? 'cancelled' : r.status}
				<p class="svc"><span>{r.service}</span>{#if r.date}<bdi>{guestDay(r.date, locale)}</bdi>{/if}{#if r.time}<bdi>{r.time}</bdi>{/if}<StatusChip compact tone={statusTone(status)} text={t(`guest.service.status.${status}`)} /></p>
			{/each}
			{#if view.source !== 'website' && view.source !== 'direct'}<p class="muted">{t('manage.otherSite')}</p>{/if}
			{#if !view.long}
				<dl class="facts money">
					<div><dt>{t('guest.done.totalLabel')}</dt><dd>{money(view.total)}</dd></div>
					<div><dt>{t('manage.paidLabel')}</dt><dd>{money(view.paid)}</dd></div>
					<div class="due"><dt>{t('manage.dueLabel')}</dt><dd>{money(view.due)}</dd></div>
				</dl>
			{/if}
			{#if view.status === 'cancelled' && !view.long && view.paid > view.total}<p>{t('manage.refundAsked', { amount: money(view.paid - view.total) })}</p>{/if}
			{#if view.holdEnded}
				<StatusChip tone="warning" text={t('monthly.holdEnded')} />
				<div><Button variant="secondary" href={`/book/${slug}`}>{t('monthly.bookAgain')}</Button></div>
			{/if}
			{#if bills}<Bills token={token!} {locale} {t} data={bills} onchange={load} />{/if}
			{#if !view.long && view.status === 'pending' && view.holdUntil}<p>{t('manage.payBy', { amount: money(view.due), time: guestTime(view.holdUntil, locale, b.info.timeZone ?? '') })}</p>
				{#if timeLeft(view.holdUntil, now, t) !== null}<p data-part="countdown"><strong>{t('manage.holdLeft', { time: timeLeft(view.holdUntil, now, t) ?? '' })}</strong></p>{/if}{/if}
			<div class="row">
				{#if view.status !== 'cancelled'}<div class="link"><Button variant="quiet" block onclick={resend}>{t('manage.resend')}</Button></div>{/if}
				
			</div>
			{#if confirming}
				<Dialog title={t('manage.cancel')} open onclose={() => (confirming = false)}>
					<p>{#if bills?.cancel}{t(bills.cancel.owe ? 'monthly.cancelOwe' : 'monthly.cancelKeep', { keep: money(bills.cancel.keep), back: money(bills.cancel.back), owe: money(bills.cancel.owe) })}{:else}{@const n = cancelNote(view)}{t(n.key, { amount: money(n.amount ?? 0) })}{/if}</p>
					{#snippet actions()}
						<Button variant="danger" onclick={cancel} disabled={busy}>{t('manage.confirmCancel')}</Button>
						<Button onclick={() => (confirming = false)}>{t('manage.keep')}</Button>
					{/snippet}
				</Dialog>
			{/if}
			{#if view.cancellable}
				<Button block onclick={() => (panel = 'dates')}>{t('manage.dates.open')}</Button>
			{#if (extras.length || services.length) && !view.long}
				<div class="link"><Button variant="quiet" block onclick={() => (panel = 'extras')}>{t('manage.extras.open')}</Button></div>
				{#if panel === 'extras'}
					<SidePanel title={t('manage.extras.open')} open onclose={() => (panel = '')}>
						<ul class="stack plain">
							{#each extras as x (x.id)}
								<li class="extra"><span class="name">{x.name}</span> <span class="muted price">{money(x.price)} {t(`guest.extra.${x.unit}`)}</span>{#if pick === x.id}<span class="row"><Button disabled={busy} onclick={() => addExtra(x)}>{t('manage.extras.confirm', { amount: money(x.price) })}</Button> <Button variant="quiet" onclick={() => (pick = '')}>{t('manage.extras.back')}</Button></span>{:else}<Button variant="quiet" disabled={busy} onclick={() => (pick = x.id)}>{t('manage.extras.addShort')}<span class="vh"> {x.name}</span></Button>{/if}</li>
							{/each}
						</ul>
						{#if services.length}<ServiceRequest token={token!} slug={slug!} {services} currency={view.currency} {locale} {t} onsent={() => { panel = ''; message = t('guest.service.sent'); }} />{/if}
					</SidePanel>
				{/if}
			{/if}
			{#if panel === 'dates'}
				<SidePanel title={t('manage.dates.title')} open onclose={() => (panel = '')}>
					<ChangeDates {token} {locale} from={view.from} to={view.to} pending={view.changeRequest ?? null} {t} onsent={() => { panel = ''; message = t('manage.dates.sent'); load(); }} />
				</SidePanel>
			{/if}
			{:else if view.status !== 'cancelled'}
				<p class="muted">{t('manage.change')}</p>
			{/if}
			{#if view.cancellable}<CheckInOnline {token} {locale} {t} />{/if}
			{#if token}
				<div class="link"><Button variant="quiet" block onclick={() => (panel = 'chat')}>{t('manage.chat.open')}</Button></div>
				{#if panel === 'chat'}
					<SidePanel title={t('manage.chat.title')} open onclose={() => (panel = '')}>
						<GuestVoice {token} {locale} {t} stars={Number(page.url.searchParams.get('stars')) || undefined} />
					</SidePanel>
				{/if}
			{/if}
			{#if view.cancellable && !confirming}<div class="apart"><Button variant="danger" block onclick={() => (confirming = true)}>{t('manage.cancel')}</Button></div>{/if}
		</section>
	{/if}
	{#if view && token && meals?.on}
			<div class="link"><Button variant="quiet" block onclick={() => (panel = 'meals')}>{t('manage.meals.open')}</Button></div>
			{#if panel === 'meals'}
				<SidePanel title={t('manage.meals.open')} open onclose={() => (panel = '')}>
					<GuestMeals {token} data={meals} {locale} {t} onchange={() => { loadMeals(); load(); }} />
				</SidePanel>
			{/if}
		{/if}
</main>
</ManageShell>

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.page {
		max-inline-size: min(var(--page-width), var(--manage-width));
		margin-inline: auto;
		padding: var(--space-4);
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		font: var(--font-body);
	}
	.loading {
		min-block-size: calc(var(--control-height) * 2);
		background: var(--color-surface-muted);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.card {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.facts {
		margin: 0;
		display: grid;
		gap: var(--space-2);
	}
	.facts > div {
		display: grid;
		grid-template-columns: minmax(0, 2fr) 3fr;
		gap: var(--space-3);
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.money {
		padding-block-start: var(--space-3);
		border-block-start: var(--border-width) solid var(--color-border);
	}
	.money .due dt {
		color: var(--color-text);
	}
	.money .due {
		font-weight: 700;
	}
	.link {
		border-block-end: var(--border-width) solid var(--color-border);
	}
	.link :global(.button.quiet) {
		justify-content: flex-start;
		border-radius: 0;
		padding-inline: 0;
	}
	.apart {
		margin-block-start: var(--space-4);
		padding-block-start: var(--space-4);
		border-block-start: var(--border-width) solid var(--color-border);
	}
	.extra {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: center;
		column-gap: var(--space-3);
	}
	.extra .price {
		grid-column: 1;
	}
	.extra > :global(.button), .extra > .row {
		grid-column: 2;
		grid-row: 1 / 3;
	}
	.vh {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.svc {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
