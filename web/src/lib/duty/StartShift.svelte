<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { clockTime, dutyChanged, type Me } from './duty.ts';

	// The shell puts this where its design says. It starts a shift, or says since when the person is on one.
	let { onchange }: { onchange?: (me: Me) => void } = $props();

	let me = $state<Me | null>(null);
	let message = $state('');
	let busy = $state(false);

	async function load() {
		try {
			me = await api.get<Me>('/api/duty/me');
			onchange?.(me);
		} catch {
			me = null; // no signal or no access: the control stays out of the way
		}
	}

	async function start() {
		busy = true;
		message = '';
		try {
			await api.post('/api/duty/start', {});
			dutyChanged();
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	onMount(load);
</script>

{#if me?.shift}
	<StatusBadge tone="success">{t('shell.onShift', { time: clockTime(me.shift.startedAt, me.timeZone) })}</StatusBadge>
{:else if me}
	<Button variant="secondary" icon="clock" disabled={busy} onclick={start}>{t('shell.startShift')}</Button>
	{#if message}<span role="alert">{message}</span>{/if}
{/if}
