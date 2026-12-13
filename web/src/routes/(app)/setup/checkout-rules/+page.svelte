<script lang="ts">
	import { session } from '#lib/session.svelte.ts';
	import { api, errorText } from '#lib/api.ts';
	import { currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';

	let cutoff = $state('');
	let fee = $state('');
	let currency = $state(session.currency);
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);
	let loaded = $state(false);

	// parseMoney refuses 0 because prices must be positive, but 0 is a valid late fee (no fee).
	const feeMinor = $derived(parseMoney(fee, currency) ?? (fee.trim() !== '' && Number(fee.replace(/,/g, '')) === 0 ? 0 : null));

	async function load() {
		try {
			message = '';
			const r = await api.get<{ cutoff: string; fee: number; currency: string }>('/api/checkout-rules');
			cutoff = r.cutoff;
			currency = r.currency;
			fee = groupedAmount(r.fee, r.currency);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		void load();
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = ok = '';
		busy = true;
		try {
			await api.put('/api/checkout-rules', { cutoff, fee: feeMinor });
			ok = t('checkoutRules.saved');
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('checkoutRules.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('checkoutRules.title')} note={t('checkoutRules.note')} />

<LoadState {loaded} {message} what={t('checkoutRules.title')} onretry={load} />
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}

{#if loaded}
	<Section title={t('checkoutRules.section')}>
		<form class="stack" onsubmit={save}>
			<div class="short"><Field label={t('checkoutRules.cutoff')} type="time" bind:value={cutoff} /></div>
			<div class="short">
				<Field
					label={t('checkoutRules.fee', { currency })}
					inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)}
					bind:value={fee}
					error={feeMinor === null || feeMinor < 0 ? t('checkoutRules.feeBad') : undefined}
				/>
			</div>
			<p class="muted">{t('checkoutRules.feeHelp')}</p>
			<div class="row"><Button type="submit" disabled={busy || !cutoff || feeMinor === null || feeMinor < 0}>{t('common.save')}</Button></div>
		</form>
	</Section>
{/if}

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.short {
		max-inline-size: var(--field-min);
	}
	.row {
		display: flex;
		gap: var(--gap-related);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
</style>
