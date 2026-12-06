<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { formatDay } from './dates.ts';
	import { formatMoney } from './money.ts';

	type Props = { id: string; onchange: () => void };
	let { id, onchange }: Props = $props();

	type Cost = { moveOut: string; previousMoveOut: string; total: number; previousTotal: number; balance: number; currency: string };
	let moveOut = $state('');
	let cost = $state<Cost | null>(null);
	let asking = $state(false);
	let message = $state('');
	const money = (n: number) => formatMoney(n, cost!.currency);

	async function send(preview: boolean) {
		message = '';
		try {
			const r = await api.post<Cost>(`/api/reservations/${id}/long-stay/notice`, { moveOut, preview });
			if (preview) [cost, moveOut] = [r, r.moveOut];
			else {
				asking = false;
				cost = null;
				toasts.show(t('notice.given', { day: formatDay(r.moveOut) }));
				onchange();
			}
		} catch (e) {
			asking = false;
			cost = null;
			message = errorText(e);
		}
	}
</script>

<PanelSection title={t('notice.title')}>
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	<form onsubmit={(e) => { e.preventDefault(); void send(true); }}>
		<Field label={t('notice.moveOut')} type="date" bind:value={moveOut} />
		<div><Button type="submit" variant="secondary" disabled={!connection.online}>{t('notice.cost')}</Button></div>
	</form>
	{#if cost && cost.moveOut === moveOut}
		<p>{t('notice.effect', { day: formatDay(cost.moveOut), was: formatDay(cost.previousMoveOut), total: money(cost.total), before: money(cost.previousTotal), owed: money(Math.max(cost.balance, 0)) })}</p>
		<div><Button variant="secondary" disabled={!connection.online} onclick={() => (asking = true)}>{t('notice.give')}</Button></div>
	{/if}
</PanelSection>

<Dialog title={cost ? t('notice.confirm', { day: formatDay(cost.moveOut) }) : ''} bind:open={asking}>
	<p>{t('notice.final')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (asking = false)}>{t('notice.keep')}</Button>
		<Button onclick={() => send(false)}>{t('notice.give')}</Button>
	{/snippet}
</Dialog>

<style>
	p {
		margin: 0;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
</style>
