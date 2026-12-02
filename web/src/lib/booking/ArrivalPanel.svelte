<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import type { Arrival } from '#lib/guest/arrival.ts';

	let { id }: { id: string } = $props();
	let sees = $state<Arrival | null>(null);
	let busy = $state(false);
	let denied = $state(false); // roles without the check-in permission get no panel

	// Opening this panel reads the door code, and the server logs that read (without the code).
	$effect(() => {
		sees = null;
		denied = false;
		api.get<{ guestSees: Arrival | null }>(`/api/reservations/${id}/arrival`).then((r) => (sees = r.guestSees), () => (denied = true));
	});

	async function send() {
		busy = true;
		try {
			await api.post(`/api/reservations/${id}/arrival/send`);
			toasts.show(t('arrival.sent'));
		} catch (e) {
			toasts.show(errorText(e));
		}
		busy = false;
	}
</script>

{#if !denied}
<PanelSection title={t('arrival.panelTitle')}>
	{#if sees}
		<p class="muted">{t('arrival.guestSees')}</p>
		{#if sees.text}<p>{sees.text}</p>{/if}
		{#each sees.rooms as r (r.number)}
			<p>{t('arrival.room', { number: r.number })}{#if r.doorCode} · {t('arrival.doorCode')} <bdi>{r.doorCode}</bdi>{/if}</p>
			{#if r.wifiName}<p class="muted">{t('arrival.wifiName')}: <bdi>{r.wifiName}</bdi></p>{/if}
		{/each}
		<div><Button variant="secondary" disabled={busy} onclick={send}>{t('arrival.sendNow')}</Button></div>
	{:else}
		<p class="muted">{t('arrival.hidden')}</p>
	{/if}
</PanelSection>
{/if}

<style>
	p { margin: 0; font: var(--font-body); }
	.muted { color: var(--color-text-muted); font: var(--font-caption); }
</style>
