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

	let amount = $state('');
	let currency = $state(session.currency);
	let message = $state('');
	let ok = $state(false);
	let busy = $state(false);
	let loaded = $state(false);

	// 0 is a real float (no cash in the tin), which parseMoney refuses as "not a positive amount".
	const minor = $derived(/^0([.,]0+)?$/.test(amount.trim()) ? 0 : parseMoney(amount, currency));

	async function load() {
		try {
			message = '';
			const r = await api.get<{ amount: number; currency: string }>('/api/cash-float');
			currency = r.currency;
			amount = groupedAmount(r.amount, r.currency);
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
		message = '';
		ok = false;
		busy = true;
		try {
			await api.put('/api/cash-float', { amount: minor });
			ok = true;
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('cashFloat.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('cashFloat.title')} note={t('cashFloat.note')} />

<LoadState {loaded} {message} what={t('cashFloat.title')} onretry={load} />
{#if ok}<p class="notice success" role="status">{t('cashFloat.saved')}</p>{/if}

{#if loaded}
	<Section title={t('cashFloat.section')}>
		<form class="stack" onsubmit={save}>
			<div class="short">
				<Field label={t('cashFloat.label', { currency })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={amount} error={minor === null ? t('cashFloat.bad') : undefined} />
			</div>
			<p class="muted">{t('cashFloat.help')}</p>
			<div class="row"><Button type="submit" disabled={busy || minor === null}>{t('common.save')}</Button></div>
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
