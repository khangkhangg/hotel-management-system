<script lang="ts">
	import { goto } from '$app/navigation';
	import { session } from '#lib/session.svelte.ts';
	import { dateFormat } from '#lib/format.ts';
	import { onDestroy, onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { clockTime, initials, kioskStale, type KioskPerson, type Me } from '#lib/duty/duty.ts';
	import { t } from '#lib/i18n.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	const BACK_IN = 5; // seconds the confirmation stays, so the next person starts fresh

	let people = $state<KioskPerson[]>([]);
	let tz = $state('Asia/Ho_Chi_Minh');
	let loaded = $state(false);
	let message = $state('');
	let picked = $state<KioskPerson | null>(null);
	let pin = $state('');
	let error = $state('');
	let busy = $state(false);
	let confirmOut = $state(false);
	let done = $state<{ text: string; at: string } | null>(null);
	let left = $state(BACK_IN);
	let timer: ReturnType<typeof setInterval> | undefined;
	let fixing = $state<KioskPerson | null>(null);
	let managerId = $state('');
	let managerPin = $state('');
	let fixError = $state('');

	const time = (iso: string) => clockTime(iso, tz);
	const stale = $derived(people.filter(kioskStale));
	const managers = $derived(people.filter((p) => p.role === 'manager' && p.hasPin));
	const roleName = (r: string) => roleLabels[r as Role] ?? r;

	// Leaving takes a PIN: of the person signed in here, or of a manager or owner.
	const unlockers = $derived(people.filter((p) => p.hasPin && (p.userId === session.current?.user.id || p.role === 'manager' || p.role === 'owner')));
	let leaving = $state(false);
	let leaverId = $state('');
	let leaverPin = $state('');
	let leaveError = $state('');

	async function askLeave() {
		// With nobody able to unlock, the only way out is to sign out.
		if (!unlockers.length) {
			await api.post('/api/sign-out').catch(() => {});
			session.leave();
			return goto('/sign-in');
		}
		leaverId = (unlockers.find((p) => p.userId === session.current?.user.id) ?? unlockers[0]).userId;
		leaverPin = leaveError = '';
		leaving = true;
	}

	async function leave() {
		busy = true;
		leaveError = '';
		try {
			await api.post('/api/duty/kiosk/leave', { userId: leaverId, pin: leaverPin });
			if (session.current) session.current.kiosk = false;
			await goto('/');
		} catch (e) {
			leaverPin = '';
			leaveError = pinError(e);
		} finally {
			busy = false;
		}
	}

	async function enter() {
		try {
			await api.post('/api/duty/kiosk/enter');
			if (session.current) session.current.kiosk = true;
		} catch (e) {
			message = errorText(e);
			return;
		}
		await load();
	}

	async function load() {
		try {
			const [k, me] = await Promise.all([api.get<{ people: KioskPerson[] }>('/api/duty/kiosk'), api.get<Me>('/api/duty/me')]);
			people = k.people;
			tz = me.timeZone;
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}

	function reset() {
		clearInterval(timer);
		picked = null;
		pin = '';
		error = '';
		done = null;
		confirmOut = false;
		void load();
	}

	function press(d: string) {
		if (busy || pin.length >= 4) return;
		pin += d;
		error = '';
	}

	async function submit() {
		if (!picked || pin.length < 4 || busy) return;
		if (picked.clocked && !confirmOut) {
			confirmOut = true;
			return;
		}
		busy = true;
		const action = picked.clocked ? 'out' : 'in';
		try {
			await api.post('/api/duty/kiosk/clock', { userId: picked.userId, pin, action });
			done = { text: t(action === 'in' ? 'kiosk.inDone' : 'kiosk.outDone', { name: picked.name }), at: time(new Date().toISOString()) };
			left = BACK_IN;
			clearInterval(timer);
			timer = setInterval(() => {
				left -= 1;
				if (left <= 0) reset();
			}, 1000);
		} catch (e) {
			pin = '';
			error = pinError(e);
		} finally {
			busy = false;
			confirmOut = false;
		}
	}

	function pinError(e: unknown) {
		if (e instanceof ApiError && e.status === 429) return t('kiosk.locked');
		if (e instanceof ApiError && e.status === 403) return t('kiosk.badPin');
		return errorText(e);
	}

	function keys(e: KeyboardEvent) {
		if (!picked || done || confirmOut || leaving) return;
		if (/^[0-9]$/.test(e.key)) press(e.key);
		else if (e.key === 'Backspace') pin = pin.slice(0, -1);
		else if (e.key === 'Enter') void submit();
	}

	function openFix(p: KioskPerson) {
		fixing = p;
		managerId = managers[0]?.userId ?? '';
		managerPin = '';
		fixError = '';
	}

	async function fix() {
		if (!fixing?.shiftId) return;
		busy = true;
		fixError = '';
		try {
			await api.post('/api/duty/kiosk/fix', { managerId, pin: managerPin, shiftId: fixing.shiftId });
			fixing = null;
			toasts.show(t('kiosk.fixed'));
			await load();
		} catch (e) {
			fixError = pinError(e);
		} finally {
			busy = false;
		}
	}

	const whenText = (iso: string) =>
		dateFormat({ weekday: 'short', day: 'numeric', month: 'short', timeZone: tz }).format(new Date(iso)) + ' ' + time(iso);

	onMount(enter);
	onDestroy(() => clearInterval(timer));
</script>

<svelte:head><title>{t('kiosk.title')} · {t('app.name')}</title></svelte:head>
<svelte:window onkeydown={keys} />

<PageHeader title={t('kiosk.title')} note={t('kiosk.note')}>
	{#snippet secondary()}<Button variant="secondary" disabled={!loaded} onclick={askLeave}>{t('kiosk.leave')}</Button>{/snippet}
</PageHeader>

{#if done}
	<Section title={done.text} note={t('kiosk.doneAt', { time: done.at })}>
		<p role="status">{t('kiosk.backIn', { n: left })}</p>
		<Button variant="secondary" onclick={reset}>{t('kiosk.backNow')}</Button>
	</Section>
{:else if picked}
	<div class="centred">
	<Section title={t('kiosk.pinFor', { name: picked.name })} note={picked.clocked ? t('kiosk.pinHelpOut') : t('kiosk.pinHelp')}>
		<div class="pin">
			<div class="dots" role="img" aria-label={`${pin.length} / 4`}>
				{#each [0, 1, 2, 3] as i (i)}<span class="dot" class:on={i < pin.length}></span>{/each}
			</div>
			{#if error}<p class="problem" role="alert">{error}</p>{/if}
			<div class="keys">
				{#each ['1', '2', '3', '4', '5', '6', '7', '8', '9'] as d (d)}
					<button type="button" class="key" onclick={() => press(d)} aria-label={t('kiosk.digit', { n: d })}>{d}</button>
				{/each}
				<button type="button" class="key zero" onclick={() => press('0')} aria-label={t('kiosk.digit', { n: '0' })}>0</button>
				<button type="button" class="key" onclick={() => (pin = pin.slice(0, -1))}>{t('kiosk.erase')}</button>
			</div>
			<div class="actions">
				<Button variant="secondary" onclick={reset}>{t('kiosk.back')}</Button>
				<Button disabled={pin.length < 4 || busy} onclick={submit}>{picked.clocked ? t('duty.clockOut') : t('duty.clockIn')}</Button>
			</div>
		</div>
	</Section>
	</div>
{:else}
	<LoadState {loaded} {message} what={t('kiosk.loading')} onretry={load} />
	{#if loaded}
		{#if stale.length}
			<Section title={t('kiosk.staleTitle')}>
				{#each stale as p (p.userId)}
					<div class="row">
						<span>{p.name} <span class="muted">· {whenText(p.since!)}</span></span>
						<Button variant="secondary" onclick={() => openFix(p)}>{t('kiosk.fix')}<span class="visually-hidden"> {p.name}</span></Button>
					</div>
				{/each}
			</Section>
		{/if}
		<Section title={t('kiosk.pickName')} note={t('kiosk.team', { n: people.length })}>
			{#if people.length}
				<ul class="names">
					{#each people as p (p.userId)}
						<li>
							<button type="button" class="person" onclick={() => ((picked = p), (pin = ''), (error = ''))}>
								<span class="avatar" aria-hidden="true">{initials(p.name)}</span>
								<span class="who"><strong>{p.name}</strong><span class="muted">{roleName(p.role)}</span></span>
								<StatusBadge tone={p.clocked ? 'success' : 'neutral'}>
									{p.clocked && p.since ? t('kiosk.clocked', { time: time(p.since) }) : t('kiosk.notClocked')}
								</StatusBadge>
							</button>
						</li>
					{/each}
				</ul>
			{:else}
				<EmptyState title={t('kiosk.empty')} text={t('kiosk.emptyText')} />
			{/if}
		</Section>
	{/if}
{/if}

<Dialog title={t('kiosk.leave')} bind:open={leaving}>
	<form id="leave-form" onsubmit={(e) => (e.preventDefault(), leave())}>
		<Select label={t('kiosk.leaveWho')} options={unlockers.map((p) => ({ id: p.userId, label: p.name }))} bind:value={leaverId} />
		<Field label={t('kiosk.leavePin')} type="password" inputmode="numeric" bind:value={leaverPin} error={leaveError} />
	</form>
	{#snippet actions()}
		<Button type="submit" form="leave-form" disabled={busy || leaverPin.length < 4}>{t('kiosk.leave')}</Button>
		<Button variant="secondary" onclick={() => (leaving = false)}>{t('kiosk.cancel')}</Button>
	{/snippet}
</Dialog>

{#if confirmOut && picked}
	<Dialog title={t('kiosk.outTitle', { name: picked.name })} open={true} onclose={() => (confirmOut = false)}>
		<p>{t('kiosk.outBody', { time: picked.since ? time(picked.since) : '' })}</p>
		{#snippet actions()}
			<Button disabled={busy} onclick={submit}>{t('duty.clockOut')}</Button>
			<Button variant="secondary" onclick={() => (confirmOut = false)}>{t('kiosk.stay')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if fixing}
	<Dialog title={t('kiosk.fixTitle', { name: fixing.name })} open={true} onclose={() => (fixing = null)}>
		<p>{t('kiosk.fixBody', { when: fixing.since ? whenText(fixing.since) : '', end: fixing.plannedEnd ? time(fixing.plannedEnd) : '' })}</p>
		{#if managers.length}
			<Select label={t('kiosk.fixWho')} options={managers.map((m) => ({ id: m.userId, label: m.name }))} bind:value={managerId} />
			<Field label={t('kiosk.fixPin')} type="password" inputmode="numeric" bind:value={managerPin} error={fixError} />
		{:else}
			<p class="problem" role="alert">{t('kiosk.noManager')}</p>
		{/if}
		{#snippet actions()}
			<Button disabled={busy || managerPin.length < 4 || !managers.length} onclick={fix}>{t('kiosk.fixConfirm')}</Button>
			<Button variant="secondary" onclick={() => (fixing = null)}>{t('kiosk.cancel')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	.names {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.person {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		inline-size: 100%;
		min-block-size: var(--control-height-tall);
		padding: var(--space-2) var(--space-4);
		border: 0;
		border-block-start: var(--border-width) solid var(--color-divider);
		background: transparent;
		color: var(--color-text);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.person:focus-visible,
	.key:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.avatar {
		display: grid;
		place-items: center;
		inline-size: var(--avatar-size);
		block-size: var(--avatar-size);
		border-radius: var(--radius-full);
		background: var(--color-status-success-bg);
		color: var(--color-status-success-fg);
		font-weight: var(--font-weight-semibold);
	}
	.who {
		display: flex;
		flex: 1;
		flex-direction: column;
	}
	.muted {
		color: var(--color-text-muted);
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		min-block-size: var(--control-height-big);
		gap: var(--gap-related);
	}
	.pin {
		margin-inline: auto;
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		align-items: center;
		max-inline-size: var(--keypad-width);
	}
	.dots {
		display: flex;
		gap: var(--space-4);
	}
	.dot {
		inline-size: var(--pin-dot-size);
		block-size: var(--pin-dot-size);
		border-radius: var(--radius-full);
		border: var(--border-width-strong) solid var(--color-border-input);
	}
	.dot.on {
		background: var(--color-ink);
		border-color: var(--color-ink);
	}
	.keys {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: var(--space-3);
		inline-size: 100%;
	}
	.key {
		min-block-size: var(--control-height-tall);
		border: var(--border-width) solid var(--color-border-button);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
		color: var(--color-text);
		font: inherit;
		font-size: var(--font-size-xl);
		font-weight: var(--font-weight-semibold);
		cursor: pointer;
	}
	.key.zero {
		grid-column: span 2;
	}
	.centred {
		margin-inline: auto;
		max-inline-size: calc(var(--keypad-width) + 2 * var(--pad-card) + 2 * var(--border-width));
	}
	.actions {
		display: grid;
		grid-template-columns: 1fr 1fr;
		inline-size: 100%;
		gap: var(--gap-related);
	}
	.problem {
		margin: 0;
		color: var(--color-status-danger-fg);
	}
</style>
