<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import Lines from './Lines.svelte';
	import MonthlyLedger from '../MonthlyLedger.svelte';
	import { bankFields, roomFirst, vatLine } from '../stay.ts';
	import StatusChip from './StatusChip.svelte';
	import { guestDay, guestTime, hoursLeft } from '../monthly.ts';

	let { b, heading = 'h2' }: { b: Booking; heading?: 'h1' | 'h2' } = $props();
	// Headings step down one level at a time.
	const sub = $derived(heading === 'h1' ? 'h2' : 'h3');
	const made = $derived(b.made!);
	// The room night comes before the extras, whatever order the server sends.
	const lines = $derived(roomFirst(made.lines ?? [], made.room || b.typeName));
	const checkInPolicy = $derived(b.policyItems.find(([field]) => field === 'checkIn')?.[1]);
	$effect(() => { if (made?.code && b.email) sessionStorage.setItem(`guest-manage:${b.slug}`, JSON.stringify({ code: made.code, email: b.email })); });
	const nights = $derived(Math.round((Date.parse(made.to || b.to) - Date.parse(made.from || b.from)) / 86400000));
	const vat = $derived(made.total ? vatLine(b, made.total, made.from || b.from, made.to || b.to) : '');
	const cancelled = $derived(made.status === 'cancelled');
	// shortcut: a user agent test, replace when a browser can say it cannot download a file.
	const inApp = typeof navigator !== 'undefined' && /FBAN|FBAV|Zalo/i.test(navigator.userAgent);
	const gcal = $derived(`https://calendar.google.com/calendar/render?action=TEMPLATE&text=${encodeURIComponent(b.info.name)}&dates=${(made.from || b.from).replaceAll('-', '')}/${(made.to || b.to).replaceAll('-', '')}`);
</script>

{#if b.made}
	<section class="card" data-part="confirmation" data-inapp={inApp || undefined}>
		<div class="top">
		<span class="tick retreat-only"><Icon name="check" /></span>
		<svelte:element this={heading}>{b.t('guest.done.title', { state: b.t(`guest.done.${made.status}`) })}</svelte:element>
		<div class="row">
		<p>{b.t('guest.done.code')}: <strong data-part="code"><bdi>{made.code}</bdi></strong></p>
			<span class="copy"><Button variant="secondary" icon="copy" onclick={() => b.copy()}><span aria-hidden="true">{b.t('guest.copy')}</span><span class="visually-hidden">{b.t('guest.copyField', { field: b.t('guest.done.code') })}</span></Button></span>
			<span role="status">{#if b.copied}{b.t('guest.copied')}{/if}</span>
		</div>
		</div>
		<div class="rest">

		{#if cancelled}
			<p>{b.t('guest.done.released')}</p>
			{#if b.kept}<p>{b.t('guest.done.kept', { from: guestDay(b.from, b.locale), to: guestDay(b.to, b.locale) })} {b.t('guest.nights', { count: b.nights })} · {b.t('guest.stay.guests', { adults: +b.adults || 1, children: +b.children || 0 })}</p>{/if}
			<div class="row"><Button onclick={b.bookAgain}>{b.t('guest.done.again')}</Button></div>
		{/if}
		{#if made.card === 'pending'}
			<p role="status">{b.t('guest.done.cardPending')}</p>
			<div class="row"><Button variant="secondary" onclick={b.checkAgain}>{b.t('guest.done.checkAgain')}</Button></div>
		{:else if made.card === 'failed'}
			<StatusChip tone="error" text={b.t('guest.done.cardFailed')}>
				<div class="row"><Button onclick={b.tryAgain} disabled={b.busy}>{b.t('guest.done.retry')}</Button><Button variant="secondary" onclick={b.bookAgain}>{b.t('guest.done.again')}</Button></div>
			</StatusChip>
		{/if}
		{#if made.monthly}
			<p><strong>{b.t('monthly.send', { amount: b.money(made.monthly.today), time: guestDay(made.monthly.payBy ?? '', b.locale) })}</strong></p>
			<MonthlyLedger monthly={made.monthly} locale={b.locale} money={b.money} t={b.t} />
		{:else if made.total !== undefined}
			<p><span class="muted">{b.t('guest.done.totalLabel')}</span> <strong><bdi>{b.money(made.total)}</bdi></strong></p>
			{#if vat}<p class="muted money">{vat}</p>{/if}
		{/if}
		{#if made.holdUntil && !made.monthly}
			{@const left = hoursLeft(made.holdUntil)}
			<p class="muted">{b.t('guest.done.holdUntil', { time: guestTime(made.holdUntil, b.locale, b.info.timeZone ?? '') })}{#if left > 0}{' '}{b.t('guest.done.holdLeft', { count: left })}{/if}</p>
		{/if}
		{#if made.bankDetails}
			{#if made.depositNow}<p><strong>{b.t('guest.done.sendNow', { amount: b.money(made.depositNow) })}</strong></p><p class="muted">{b.t('guest.done.payRest', { amount: b.money(made.total! - made.depositNow) })}</p>{/if}
			<p>{b.t('guest.done.bank')}</p>
			<ul class="plain" data-part="bank">
				{#each [...bankFields(made.bankDetails, b.t('guest.done.bankName')), { label: b.t('guest.done.reference'), value: made.monthly?.reference ?? made.code }] as f (f.label + f.value)}
					<li>
						<span class="muted">{f.label}</span>
						<span><bdi>{f.value}</bdi></span>
						<Button variant="quiet" onclick={() => b.copy(f.value)}><span aria-hidden="true">{b.t('guest.copy')}</span><span class="visually-hidden">{b.t('guest.copyField', { field: f.label! })}</span></Button>
					</li>
				{/each}
			</ul>
		{/if}

		{#if !cancelled}
			<div class="stack" role="group" aria-label={b.t('guest.stay.title')}>
				<svelte:element this={sub}>{b.t('guest.stay.title')}</svelte:element>
				<p><strong>{(made.rooms ?? 1) > 1 ? `${made.rooms} × ` : ''}{made.room || b.typeName}</strong></p>
				<p><bdi>{guestDay(made.from || b.from, b.locale)}</bdi> {b.arrow} <bdi>{guestDay(made.to || b.to, b.locale)}</bdi></p>
				{#if made.lines?.length}<Lines {b} {lines} />{#if made.lines.length === 1 && nights > 1 && made.total}<p class="muted money">{b.t('guest.done.perNight', { count: nights, amount: b.money(Math.round(made.lines[0].amount / nights)) })}</p>{/if}{/if}
				{#if made.arrivalTime}<p class="muted">{b.t('guest.done.arrival', { time: made.arrivalTime })}</p>{/if}
				{#if made.requests}<p class="muted" dir="auto">{b.t('guest.done.requests', { text: made.requests })}</p>{/if}
				{#if made.paymentKind === 'hotel'}<p>{b.t('guest.pay.hotelNote')}</p>{/if}
				<p class="muted">{b.t('guest.stay.guests', { adults: +b.adults || 1, children: +b.children || 0 })}</p>
			</div>
			<div class="stack" role="group" aria-label={b.t('guest.checkin.title')}>
				<svelte:element this={sub}>{b.t('guest.checkin.title')}</svelte:element>
				{#if b.info.address}<p dir="auto">{b.info.address}</p>{/if}
				{#if b.info.legal.phone}<p><a href={`tel:${b.info.legal.phone.replace(/[^+\d]/g, '')}`}>{b.info.legal.phone}</a></p>{/if}
				{#if b.info.checkIn}<p>{b.t('guest.checkin.time', { time: b.info.checkIn })}</p>{:else if checkInPolicy}<p dir="auto">{checkInPolicy}</p>{/if}
				{#if b.info.visit?.checkOut}<p>{b.t('guest.mystay.checkOut', { time: b.info.visit.checkOut })}</p>{/if}
				<p class="muted">{b.t('guest.checkin.code')}</p>
			</div>
		{/if}

		{#if b.email && !cancelled}
			<p class="muted">{b.t('guest.done.sent', { email: b.email })}</p>
			{#if b.sentTo}<p role="status">{b.t('guest.done.emailSent', { email: b.sentTo })}</p>{/if}
			{#if b.moreEmail}
				<form class="row" onsubmit={b.sendElsewhere}>
					<Field label={b.t('guest.done.newEmail')} type="email" bind:value={b.otherEmail} />
					<Button type="submit" disabled={b.busy || !b.otherEmail.trim()}>{b.t('guest.done.sendEmail')}</Button>
				</form>
			{:else}
				<div><Button variant="secondary" block onclick={() => (b.moreEmail = true)}>{b.t('guest.done.changeEmail')}</Button></div>
			{/if}
		{/if}
		{#if b.error}<StatusChip tone="error" text={b.error} />{/if}
		{#if !cancelled}<p>{b.t('guest.done.next')}</p>{/if}
		<div class="row actions"><Button block href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</Button>
		<span class="dl"><Button variant="secondary" block href={`/api/public/${b.slug}/bookings/${made.code}/calendar.ics`}>{b.t('guest.done.calendar')}</Button></span><a class="button quiet retreat-only gcal" href={gcal} target="_blank" rel="noopener">{b.t('guest.done.calendarGoogle')}</a></div>
		</div>
	</section>
{/if}

<style>
	/* The amounts stay semibold like the total line, so the page needs no extra font file for the currency sign. */
	.money {
		font-weight: 600;
	}
	.row.actions {
		gap: var(--space-3);
	}
	.stack a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
	}
	[data-part='code'] {
		font-size: var(--font-size-xl);
	}
	.visually-hidden {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.retreat-only { display: none; }
	:global([data-guest='retreat']) .retreat-only { display: inline-flex; }
	p + div {
		margin-block-start: var(--space-3);
	}
	/* One bank-row pattern in every theme: the label on its own line, then the value and Copy. The repeated :root outranks the theme rules for list rows. */
	:global(:root:root:root [data-part='bank'] > li) {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: center;
		column-gap: var(--space-3);
	}
	:global(:root:root:root [data-part='bank'] > li > :first-child) {
		grid-column: 1 / -1;
	}
	:global(:root:root:root [data-part='bank'] > li > :nth-child(2)) {
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	@media (width < 640px) {
		:global(:root:root:root [data-part='bank'] > li) { grid-template-columns: 1fr; }
		:global(:root:root:root [data-part='bank'] > li > :first-child) { grid-column: auto; }
		:global(:root:root:root [data-part='bank'] > li > .button) { min-block-size: var(--target-min); justify-self: start; }
	}
	.copy :global(.icon) { display: none; }
	:global([data-guest='retreat']) .copy :global(.icon) { display: inline-flex; }
	:global([data-guest='retreat']) .copy :global(.button > span:not(.icon)) { position: absolute; inline-size: var(--size-hidden); block-size: var(--size-hidden); overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
	:global([data-guest='retreat'] [data-inapp]) .dl { display: none; }
	.dl,
	.copy,
	.top,
	.rest { display: contents; }
</style>
