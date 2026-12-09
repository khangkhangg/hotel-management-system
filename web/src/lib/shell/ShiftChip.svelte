<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { clockTime, type Me } from '#lib/duty/duty.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	let me = $state<Me | null>(null);
	let open = $state(false);
	let message = $state('');
	const shift = $derived(me?.shift ?? null);
	const since = $derived(shift && me ? clockTime(shift.startedAt, me.timeZone) : '');
	const label = $derived(!shift ? t('shift.notIn') : shift.onBreak ? t('shift.onBreak') : t('shell.onShift', { time: since }));

	// no signal or no access: the chip stays out of the way
	const load = () => api.get<Me>('/api/duty/me').then((v) => (me = v?.timeZone ? v : null), () => (me = null));

	async function act(path: string) {
		message = '';
		try {
			await api.post(path);
			open = false;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	onMount(() => {
		void load();
		window.addEventListener('duty:changed', load);
		// a clock-in happens on the kiosk or the phone, so the chip looks again every minute
		const timer = setInterval(load, 60_000);
		return () => {
			clearInterval(timer);
			window.removeEventListener('duty:changed', load);
		};
	});
</script>

{#if me}
	<button type="button" class="chip" onclick={() => (open = true)}>
		<StatusBadge tone={!shift ? 'neutral' : shift.onBreak ? 'warning' : 'success'}>{label}</StatusBadge>
	</button>
	<Dialog title={shift ? (shift.onBreak ? t('shift.onBreak') : t('shift.on')) : t('shift.notIn')} bind:open>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<p>{shift ? t('shift.started', { time: since }) : t('shift.notInHelp')}</p>
		{#snippet actions()}
			<Button variant="quiet" href="/shift" onclick={() => (open = false)}>{t('nav.shift')}</Button>
			{#if shift}
				<Button variant="secondary" onclick={() => act(shift.onBreak ? '/api/duty/break/end' : '/api/duty/break/start')}>{shift.onBreak ? t('shift.endBreak') : t('shift.takeBreak')}</Button>
				<Button onclick={() => act('/api/duty/end')}>{t('shift.clockOut')}</Button>
			{/if}
		{/snippet}
	</Dialog>
{/if}

<style>
	.chip {
		border: 0;
		background: none;
		padding: 0;
		cursor: pointer;
		min-block-size: var(--control-height);
		display: inline-flex;
		align-items: center;
		border-radius: var(--radius-full);
		white-space: nowrap;
	}
	.chip:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	p {
		margin: 0;
	}
</style>
