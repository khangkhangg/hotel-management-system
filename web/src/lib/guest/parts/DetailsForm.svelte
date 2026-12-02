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
</script>

<form id="guest-form" class="stack" data-part="form" onsubmit={b.book}>
	<Field label={b.t('guest.name')} autocomplete="name" bind:value={b.name} />
	<Field label={b.t('guest.email')} type="email" autocomplete="email" bind:value={b.email} />
	<Field label={b.t('guest.phone')} type="tel" autocomplete="tel" bind:value={b.phone} />
	{#if b.chosen?.offer}
		<OfferChoices offer={b.chosen.offer} persons={(b.split?.[0]?.adults ?? 1) + (b.split?.[0]?.children ?? 0)} locale={b.locale} t={b.t} bind:picked={b.dishPicks} bind:answers={b.answers} bind:consent={b.consent} />
	{/if}
	{#if b.info.extras.length && !monthly}
		<fieldset>
			<legend>{b.t('guest.extras')}</legend>
			{#each b.info.extras as x (x.id)}
				<label class="choice">
					<input type="checkbox" checked={b.picked.includes(x.id)} onchange={() => b.toggleExtra(x.id)} />
					<span><strong>{x.name}</strong><br /><span class="muted"><bdi>{b.money(x.price)}</bdi> {b.t(`guest.extra.${x.unit}`)}</span></span>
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
					<span><strong>{b.t(`guest.pay.${k}`)}</strong><br /><span class="muted">{b.t(`guest.pay.${k}Note`)}</span></span>
				</label>
			{/each}
		</fieldset>
	{/if}
	{#if b.info.site.policyAck}
		<a class="policy" href={`/book/${b.slug}/terms?lang=${b.locale}`} target="_blank" rel="noopener">{b.t('guest.policyLink')}</a>
		<label class="choice"><input type="checkbox" bind:checked={b.policiesRead} /><span>{b.t('guest.policyAck')}</span></label>
	{/if}
	{#if b.error}<StatusChip tone="error" text={b.error} />{/if}
	{#if !narrow.current}
		<Button type="submit" disabled={b.busy || !!b.missing || b.preview}>{monthly ? b.t('monthly.confirm') : b.kind === 'card' ? b.t('guest.payNow') : b.t('guest.confirm')}</Button>
	{/if}
</form>

<style>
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
	.policy {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
	}
</style>
