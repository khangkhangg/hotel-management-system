<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { weekDay } from '#lib/schedule.ts';
	import { t as tt } from '#lib/i18n.ts';
	import { clockTime, dutyChanged, earlyMinutes, hoursText, type Leave, type Me, type Staff } from '#lib/duty/duty.ts';
	import { pending } from '#lib/duty/pending.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DatePick from '#lib/ui/DatePick.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Day = { date: string; start: string; end: string; off: boolean };
	type Week = { published: boolean; nextPublished: boolean; days: Day[] };

	let me = $state<Me | null>(null);
	let meLoaded = $state(false);
	let meMessage = $state('');
	let staff = $state<Staff>({ phone: '', languages: [], skills: [] });
	let tab = $state('today');
	let note = $state('');
	let message = $state('');
	let busy = $state(false);
	let confirming = $state(false);
	let week = $state<Week | null>(null);
	let weekMessage = $state('');
	let weekLoaded = $state(false);
	let leaves = $state<Leave[]>([]);
	let panel = $state(false);
	let day = $state('');
	let length = $state('whole');
	let reason = $state('');
	let leaveError = $state('');
	let unsaved = $state(false);

	const tz = $derived(me?.timeZone ?? 'Asia/Ho_Chi_Minh');
	const today = $derived(me?.today ?? session.today);
	const shift = $derived(me?.shift ?? null);
	const waiting = $derived(pending.items.length > 0);
	const time = (iso: string) => clockTime(iso, tz);
	const heading = $derived(tt('duty.today', { date: formatDay(today) }));

	async function loadMe() {
		try {
			me = await api.get<Me>('/api/duty/me');
			meLoaded = true;
			meMessage = '';
		} catch (e) {
			// no signal: the clock buttons still work and save on this phone. A refusal from the server is shown.
			if (e instanceof ApiError) meMessage = errorText(e);
			else meLoaded = true;
		}
	}

	async function loadStaff() {
		try {
			staff = await api.get<Staff>('/api/duty/staff/me');
		} catch {
			/* the phone stays in English */
		}
	}

	async function loadWeek() {
		try {
			[week, leaves] = await Promise.all([api.get<Week>('/api/duty/week'), api.get<Leave[]>('/api/duty/leave')]);
			weekMessage = '';
			weekLoaded = true;
		} catch (e) {
			weekMessage = errorText(e);
		}
	}

	// What the phone shows while an action waits for the connection.
	function assume(path: string) {
		const nowIso = new Date().toISOString();
		const base = me ?? { timeZone: tz, today, shift: null, autoClosed: null };
		let next = base.shift;
		if (path === '/api/duty/start') next = { id: '', startedAt: nowIso, plannedEnd: new Date(Date.now() + 8 * 3600e3).toISOString(), onBreak: false, breakSeconds: 0, canUndo: false };
		else if (path === '/api/duty/break/start' && next) next = { ...next, onBreak: true };
		else if (path === '/api/duty/break/end' && next) next = { ...next, onBreak: false };
		else if (path === '/api/duty/end') next = null;
		me = { ...base, shift: next };
	}

	async function act(path: string, body?: unknown) {
		busy = true;
		message = '';
		try {
			if (await pending.post(path, body)) await loadMe();
			else assume(path);
			dutyChanged();
			note = path === '/api/duty/end' ? '' : note;
		} catch (e) {
			message =
				e instanceof ApiError && e.code === 'already_on_shift'
					? tt('duty.alreadyIn', { time: shift ? time(shift.startedAt) : '' })
					: tt('duty.failed');
			await loadMe();
		} finally {
			busy = false;
			confirming = false;
		}
	}

	const early = $derived(shift ? earlyMinutes(new Date(), shift.plannedEnd) : 0);

	async function undo() {
		busy = true;
		try {
			await api.post('/api/duty/undo');
			await loadMe();
			dutyChanged();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function wrong() {
		try {
			await api.post('/api/duty/wrong');
			toasts.show(tt('duty.autoClosedSent'));
		} catch (e) {
			message = errorText(e);
		}
	}

	function openLeave() {
		day = addDays(today, 1);
		length = 'whole';
		reason = '';
		leaveError = '';
		panel = true;
	}

	async function sendLeave(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		leaveError = '';
		try {
			await api.post('/api/duty/leave', { day, halfDay: length === 'half', reason });
			panel = false;
			toasts.show(tt('duty.leaveSent'));
			await loadWeek();
		} catch (e) {
			leaveError = e instanceof ApiError && e.code === 'bad_request' ? tt('duty.leaveBadDay') : errorText(e);
		} finally {
			busy = false;
		}
	}

	const tones = { pending: 'warning', approved: 'success', declined: 'danger', withdrawn: 'neutral' } as const;
	const leaveText = (l: Leave) => `${formatDay(l.day)}${l.halfDay ? ' · ' + tt('duty.leaveHalf') : ''}`;

	$effect(() => {
		if (tab === 'week' && !weekLoaded && !weekMessage) void loadWeek();
	});

	onMount(() => {
		void loadMe();
		void loadStaff();
		return pending.start(session.current?.user.id ?? '', () => void loadMe());
	});
</script>

<svelte:head><title>{tt('duty.title')} · {tt('app.name')}</title></svelte:head>

<PageHeader title={tt('duty.title')} />

<div class="phone">
	<Segmented
		options={[
			{ id: 'today', label: tt('duty.tabToday') },
			{ id: 'week', label: tt('duty.tabWeek') }
		]}
		bind:value={tab}
	/>

	{#if waiting}
		<p class="banner" role="status">{tt('duty.offlineSaved')}</p>
	{/if}
	{#if message}
		<p class="banner problem" role="alert">{message}</p>
	{/if}

	{#if tab === 'today'}
		<LoadState loaded={meLoaded} message={meMessage} what={tt('duty.title')} onretry={loadMe} />
		{#if meLoaded}
		<Card>
			<h2>{heading}</h2>
			{#if !shift}
				<p class="muted">{tt('duty.noShift')}</p>
				{#if me?.autoClosed}
					<p class="line">
						{tt('duty.autoClosed', { time: time(me.autoClosed.endedAt) })}
						<Button variant="secondary" onclick={wrong}>{tt('duty.autoClosedWrong')}</Button>
					</p>
				{/if}
				<div class="big"><Button block disabled={busy} onclick={() => act('/api/duty/start', {})}>{tt('duty.clockIn')}</Button></div>
			{:else}
				<p class="line">
					<StatusBadge tone={shift.onBreak ? 'warning' : 'success'}>
						{shift.onBreak ? tt('duty.onBreak') : tt('duty.clockedIn', { time: time(shift.startedAt) })}
					</StatusBadge>
					<span class="muted">{tt('duty.shiftEnds', { time: time(shift.plannedEnd) })}</span>
				</p>
				{#if shift.canUndo}
					<p class="muted">
						{tt('duty.undoNote')}
						<Button variant="quiet" disabled={busy} onclick={undo}>{tt('duty.undo')}</Button>
					</p>
				{/if}
				<Field label={tt('duty.note')} bind:value={note} />
				<div class="pair">
					{#if shift.onBreak}
						<Button variant="secondary" disabled={busy} onclick={() => act('/api/duty/break/end')}>{tt('duty.endBreak')}</Button>
					{:else}
						<Button variant="secondary" disabled={busy} onclick={() => act('/api/duty/break/start')}>{tt('duty.startBreak')}</Button>
					{/if}
					<Button disabled={busy} onclick={() => (confirming = true)}>{tt('duty.clockOut')}</Button>
				</div>
			{/if}
		</Card>
		{#if session.role === 'housekeeping'}
			<Button variant="secondary" href="/rooms" block>{tt('duty.myRooms')}</Button>
		{/if}
		{/if}
	{:else}
		<LoadState loaded={weekLoaded} message={weekMessage} what={tt('duty.weekLoading')} onretry={loadWeek} />
		{#if weekLoaded && week}
			<Card>
				<h2>{tt('duty.weekHeading', { from: formatDay(today), to: formatDay(addDays(today, 6)) })}</h2>
				{#if week.published}
					<ul class="days">
						{#each week.days as d (d.date)}
							<li class:today={d.date === today}>
								<span>{weekDay(d.date)}{d.date === today ? ' · ' + tt('duty.tabToday') : ''}</span>
								<span>{d.off ? tt('duty.off') : `${d.start} - ${d.end}`}</span>
							</li>
						{/each}
					</ul>
					{#if !week.nextPublished}<p class="muted">{tt('duty.weekNone')}</p>{/if}
				{:else}
					<p class="muted">{tt('duty.weekNoneNow')}</p>
				{/if}
				<Button variant="secondary" onclick={openLeave}>{tt('duty.askLeave')}</Button>
			</Card>
			{#if leaves.length}
				<Card>
					<h2>{tt('duty.leaveList')}</h2>
					<ul class="days">
						{#each leaves as l (l.id)}
							<li>
								<span>{leaveText(l)}</span>
								<StatusBadge tone={tones[l.state as keyof typeof tones] ?? 'neutral'}>{tt(`duty.leave${l.state[0].toUpperCase()}${l.state.slice(1)}`)}</StatusBadge>
								{#if l.declineReason}<p class="why">{tt('duty.leaveWhy', { reason: l.declineReason })}</p>{/if}
							</li>
						{/each}
					</ul>
				</Card>
			{/if}
		{/if}
	{/if}
</div>

{#if confirming && shift}
	<Dialog title={tt('duty.confirmTitle')} open={true} onclose={() => (confirming = false)}>
		<p>
			{early > 0
				? tt('duty.confirmEarly', { start: time(shift.startedAt), end: time(shift.plannedEnd), early: hoursText(early) })
				: tt('duty.confirmPlain', { start: time(shift.startedAt) })}
		</p>
		{#snippet actions()}
			<Button disabled={busy} onclick={() => act('/api/duty/end', { note })}>{tt('duty.clockOut')}</Button>
			<Button variant="secondary" onclick={() => (confirming = false)}>{tt('duty.keepWorking')}</Button>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={tt('duty.leaveTitle')} bind:open={panel} dirty={unsaved} onclose={() => (unsaved = false)}>
	<form id="leave-form" class="stack" onsubmit={sendLeave} oninput={() => (unsaved = true)}>
		<FormGrid>
				<DatePick label={tt('duty.leaveDay')} bind:value={day} error={leaveError} />
			</FormGrid>
			<Segmented
				options={[
					{ id: 'whole', label: tt('duty.leaveWhole') },
					{ id: 'half', label: tt('duty.leaveHalf') }
				]}
				bind:value={length}
			/>
		<Field label={tt('duty.leaveReason')} bind:value={reason} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (panel = false)}>{tt('common.cancel')}</Button>
		<Button type="submit" form="leave-form" disabled={busy}>{tt('duty.leaveSend')}</Button>
	{/snippet}
</SidePanel>

<style>
	.phone {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		max-inline-size: var(--form-width);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-md);
	}
	.phone :global(.card) {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		margin: 0;
	}
	.pair {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--gap-related);
	}
	.big :global(button),
	.big :global(a) {
		min-block-size: var(--control-height-big);
	}
	.banner {
		margin: 0;
		padding: var(--pad-control-x);
		border-radius: var(--radius-md);
		background: var(--color-status-success-bg);
		color: var(--color-status-success-fg);
	}
	.banner.problem {
		background: var(--color-status-danger-bg);
		color: var(--color-status-danger-fg);
	}
	.days {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.days li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--gap-related);
		padding-block: var(--space-2);
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.why {
		flex-basis: 100%;
		margin: 0;
		color: var(--color-text-subtle);
		font: var(--font-label);
	}
	.days li.today {
		font-weight: var(--font-weight-semibold);
	}
</style>
