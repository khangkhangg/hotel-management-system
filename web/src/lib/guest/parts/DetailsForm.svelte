<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import { below } from '../narrow.ts';
	import OfferChoices from '../OfferChoices.svelte';
	import StatusChip from './StatusChip.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024); // below this width ConfirmBar carries the button
	const monthly = $derived(b.current?.monthly);
	// A field says what is wrong once the guest has left it, not while they are still typing.
	// Only a share of a nightly stay is sent now; the same rounding as the server's deposit.
	const depositNow = $derived(!monthly && b.info.bankDeposit && b.current ? Math.floor((b.current.total * b.info.bankDeposit + 50) / 100) : 0);
	let left = $state({ name: false, email: false, phone: false });
	const emailBad = $derived(b.email.trim() !== '' && !/^\S+@\S+\.\S+$/.test(b.email.trim()));
	const nameError = $derived((left.name || b.tried) && !b.name.trim() ? b.t('guest.missing.name') : undefined);
	const emailError = $derived((left.email || b.tried) ? (!b.email.trim() ? b.t('guest.missing.email') : emailBad ? b.t('guest.missing.emailBad') : undefined) : undefined);
	const phoneError = $derived((left.phone || b.tried) && b.phoneBad ? b.t('guest.missing.phoneBad') : undefined);
	const leave = (e: FocusEvent) => {
		const k = (e.target as HTMLInputElement).autocomplete;
		if (k === 'name' || k === 'email') left[k] = true;
		else if (k === 'tel') left.phone = true;
	};
</script>

<form id="guest-form" class="stack" data-part="form" onsubmit={b.book} novalidate onfocusout={leave} oninput={() => (b.touched = true)}>
	<Field label={b.t('guest.name')} autocomplete="name" bind:value={b.name} error={nameError} maxlength={200} />
	<Field label={b.t('guest.email')} type="email" autocomplete="email" bind:value={b.email} error={emailError} />
	<Field label={b.t('guest.phoneOptional')} type="tel" autocomplete="tel" bind:value={b.phone} error={phoneError} />
	<Field label={b.t('guest.arrivalTime')} type="time" native bind:value={b.arrival} />
	<Field label={b.t('guest.requests')} rows={3} maxlength={1000} bind:value={b.requests} />
	{#if b.chosen?.offer}
		<OfferChoices offer={b.chosen.offer} persons={(b.split?.[0]?.adults ?? 1) + (b.split?.[0]?.children ?? 0)} locale={b.locale} t={b.t} bind:picked={b.dishPicks} bind:answers={b.answers} bind:consent={b.consent} />
	{/if}
	{#if b.info.extras.length && !monthly}
		<fieldset>
			<legend>{b.t('guest.extras')}</legend>
			{#each b.info.extras as x (x.id)}
				<label class="choice">
					<input type="checkbox" checked={b.picked.includes(x.id)} onchange={() => b.toggleExtra(x.id)} />
					<span><strong>{b.extraName(x.name)}</strong><br /><span class="muted"><bdi>{b.money(x.price)}</bdi> {b.t(`guest.extra.${x.unit}`)}</span></span>
				</label>
			{/each}
		</fieldset>
	{/if}
	{#if b.info.services?.length && !monthly}
		<fieldset>
			<legend>{b.t('guest.mystay.services')}</legend>
			<p class="muted">{b.t('guest.service.afterBooking')}</p>
			{#each b.info.services as x (x.id)}
				<p><strong>{x.name}</strong>{x.description ? ' · ' + x.description : ''} <span class="muted">{x.price === 0 ? b.t('guest.service.free') : b.money(x.price)}</span></p>
			{/each}
		</fieldset>
	{/if}
	{#if !monthly}
		<fieldset>
			<legend>{b.t('guest.payHow')}</legend>
			{#each b.info.payments as k (k)}
				<label class="choice">
					<input type="radio" name="kind" value={k} bind:group={b.kind} />
					<span><strong>{b.t(`guest.pay.${k}`)}</strong><br /><span class="muted">{b.t(`guest.pay.${k}Note`)}</span>{#if k === 'bank_transfer' && b.kind === k && depositNow}<br /><strong>{b.t('guest.done.sendNow', { amount: b.money(depositNow) })}</strong>{/if}</span>
				</label>
			{/each}
		</fieldset>
	{/if}
	{#if b.info.site.policyAck}
		<a class="policy" href={`/book/${b.slug}/terms?lang=${b.locale}`} target="_blank" rel="noopener">{b.t('guest.policyLink')}</a>
		<label class="choice"><input type="checkbox" bind:checked={b.policiesRead} aria-invalid={b.tried && !b.policiesRead ? 'true' : undefined} /><span>{b.t('guest.policyAck')}</span></label>
	{/if}
	{#if b.terms}<p class="muted" data-part="trust">{b.t(b.terms.key, b.terms.params)}</p>{/if}
	{#if b.error}<StatusChip tone="error" text={b.error} />{/if}
	{#if !narrow.current}
		{#if b.why}<p class="muted" role="status" data-part="why">{b.why}</p>{/if}
		<Button type="submit" disabled={b.busy || b.preview}>{monthly ? b.t('monthly.confirm') : b.kind === 'card' ? b.t('guest.payNow') : b.t('guest.confirm')}</Button>
	{/if}
</form>

<style>
	/* The error line has its place already, so the form does not jump when it comes and goes. */
	:global([data-part='form'] .field:not(:has(.error)))::after {
		content: '\00a0';
		font: var(--font-caption);
	}
	:global([data-part='form'] .error) {
		font: var(--font-body);
	}
	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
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
	legend {
		padding: 0;
		font: var(--font-heading);
		color: var(--color-text);
	}
	.policy {
		color: var(--color-action-ink);
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
	}
</style>
