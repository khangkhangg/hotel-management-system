<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Switch from '#lib/ui/Switch.svelte';

	type Type = { kind: string; enabled: boolean; holdHours: number; bankDetails: string };
	let types = $state<Type[]>([]);
	let loaded = $state(false);
	let message = $state('');
	const kind = (k: string) => types.find((x) => x.kind === k);

	function load() {
		message = '';
		api
			.get<Type[]>('/api/payment-types')
			.then((r) => {
				types = r;
				// The first option, paying at the hotel, starts on when nothing is chosen yet.
				if (!r.some((x) => x.enabled)) types = r.map((x) => (x.kind === 'hotel' ? { ...x, enabled: true } : x));
				loaded = true;
			})
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	/** Saves pay at the hotel and bank transfer. Card needs a provider, so it stays in the booking site settings. */
	export async function save(): Promise<void> {
		for (const k of ['hotel', 'bank_transfer']) {
			const x = kind(k);
			if (!x) continue;
			if (k === 'bank_transfer' && x.enabled && !x.bankDetails.trim()) throw new Error(t('welcome.payments.needBank'));
			await api.put(`/api/payment-types/${k}`, { enabled: x.enabled, holdHours: x.holdHours || 24, bankDetails: x.bankDetails });
		}
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.payments')} onretry={load} />
{#if loaded}
	{#each ['hotel', 'bank_transfer'] as k (k)}
		{@const x = kind(k)}
		{#if x}
			<Switch label={t(`welcome.payments.${k}`)} checked={x.enabled} on={t('welcome.payments.on')} off={t('welcome.payments.off')} onchange={(v) => (x.enabled = v)} />
			{#if k === 'bank_transfer' && x.enabled}
				<Field label={t('welcome.payments.bankDetails')} rows={3} bind:value={x.bankDetails} maxlength={1000} />
			{/if}
		{/if}
	{/each}
	<p class="muted">{t('welcome.payments.card')}</p>
	<div><Button variant="quiet" href="/setup/booking-site">{t('welcome.payments.cardLink')}</Button></div>
{/if}

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
