<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { clock, dayParts, hours, nextMonday, place, span, weekDay } from '#lib/schedule.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import CoverLines from '../CoverLines.svelte';
	import LeavePanel from '../LeavePanel.svelte';
	import type { Cover, Fix, Person, Shift, Team, Week } from '../types.ts';

	const TEAMS: Team[] = ['housekeeping', 'front_desk'];

	// "Set today's shift" arrives with ?day=today: this week, one day.
	const forToday = page.url.searchParams.get('day') === 'today';
	let start = $state(nextMonday(forToday ? addDays(session.today, -7) : session.today));
	let week = $state<Week | null>(null);
	let message = $state('');
	let busy = $state(false);
	let allFixes = $state(false);
	let view = $state(forToday ? 'day' : 'week');
	let day = $state(forToday ? session.today : '');
	let pop = $state<{ day: string; team: Team } | null>(null);
	let leaveId = $state<string | null>(null);
	let publishing = $state(false);

	// The shift panel: an existing shift, or a new one with its person, day and times filled where known.
	type Draft = { id?: string; userId: string; day: string; start: string; end: string; team: Team };
	let draft = $state<Draft | null>(null);
	let panel = $state(false);
	let errors = $state<Record<string, string>>({});

	async function load() {
		const want = start;
		try {
			const w = await api.get<Week>(`/api/schedule/week?start=${want}`);
			if (want !== start) return;
			week = w;
			message = '';
			if (!w.days.includes(day)) day = w.fixes[0]?.day ?? w.days[0];
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		void start;
		week = null;
		load();
	});

	const budgetPercent = $derived(week && week.budgetMinutes ? Math.round((week.plannedMinutes * 100) / week.budgetMinutes) : null);
	const plannedNote = $derived(
		!week || week.plannedMinutes === 0
			? ''
			: budgetPercent === null
				? t('schedule.planned', { hours: hours(week.plannedMinutes) })
				: t('schedule.plannedBudget', { hours: hours(week.plannedMinutes), percent: budgetPercent, budget: hours(week.budgetMinutes) })
	);
	const range = $derived(t('schedule.range', { from: weekDay(start), to: weekDay(addDays(start, 6)) }));
	const note = $derived(!week ? '' : [week.published ? (week.changed ? t('schedule.noteChanged') : '') : t('schedule.noteDraft'), plannedNote].filter(Boolean).join(' '));
	const people = (team: Team) => week?.people.filter((p) => p.team === team) ?? [];
	const shiftsOf = (user: string, d: string) => week?.shifts.filter((s) => s.userId === user && s.day === d) ?? [];
	const askedOn = (user: string, d: string) => week?.leave.find((l) => l.userId === user && l.state === 'asked' && l.firstDay <= d && d <= l.lastDay);
	const fixOf = (d: string, team: Team) => week?.fixes.find((f) => f.day === d && f.team === team);
	// A label is free text; the stock ones read in the staff language.
	const jobLabel = (label: string) => ({ 'full time': t('schedule.kind.full'), 'part time': t('schedule.kind.part'), casual: t('schedule.kind.casual'), manager: t('role.manager') })[label.toLowerCase()] ?? label;
	const nameOf = (id: string | null) => week?.people.find((p) => p.userId === id)?.name ?? t('schedule.open');
	const firstName = (n: string) => n.split(' ')[0];
	const dayMinutes = (d: string) =>
		week?.shifts.filter((s) => s.day === d && s.userId && !askedOn(s.userId, d)).reduce((n, s) => n + s.end - s.start, 0) ?? 0;
	const teamMinutes = (team: Team) => week?.days.reduce((n, d) => n + week!.cover[d][team].ifApprovedMinutes, 0) ?? 0;
	const freeDays = (p: Person) => p.freeDays.map((n) => dayShort(addDays(start, n - 1))).join(', ');
	const tone = (f: Fix) => (f.kind === 'short' ? 'danger' : f.kind === 'leave' ? 'warning' : 'neutral');
	const dayShort = (d: string) => dayParts(d).weekday;

	function fixTitle(f: Fix) {
		const c = week!.cover[f.day][f.team];
		if (f.kind === 'short') return t('schedule.fixShort', { day: weekDay(f.day), span: span(f.start, f.end) });
		if (f.kind === 'leave') return t('schedule.fixLeave', { day: weekDay(f.day), hours: hours(c.needMinutes - c.ifApprovedMinutes) });
		return t('schedule.fixExtra', { day: weekDay(f.day), hours: hours(f.minutes) });
	}

	function coverText(c: Cover, team: Team) {
		if (c.status === 'short') return t('schedule.shortSpan', { span: span(c.short[0].start, c.short[0].end) });
		if (team === 'front_desk') return t('schedule.covered');
		if (c.status === 'leave') return t('schedule.ifLeave', { have: hours(c.ifApprovedMinutes), need: hours(c.needMinutes) });
		return t('schedule.ofNeed', { have: hours(c.haveMinutes), need: hours(c.needMinutes) });
	}

	function whyText(f: Fix) {
		const c = week!.cover[f.day][f.team];
		const leave = f.leaveId ? week!.leave.find((l) => l.id === f.leaveId) : undefined;
		if (f.kind === 'leave') return t('schedule.whyLeave', { name: leave?.name ?? '', have: hours(c.ifApprovedMinutes), need: hours(c.needMinutes) });
		if (f.kind === 'extra') return t('schedule.whyExtra', { hours: hours(f.minutes) });
		const l = week!.load[f.day];
		const peak = Math.max(...c.haveByHour.slice((f.start - 360) / 60, (f.end - 360) / 60));
		const parts = l && l.departures + l.arrivals > 0
			? t('schedule.whyLoad', { out: l.departures, in: l.arrivals, cleaning: hours(l.cleanMinutes), peak, full: l.occupancyPercent })
			: t('schedule.whyNeed', { have: hours(c.haveMinutes), need: hours(c.needMinutes) });
		return `${parts} ${t('schedule.shortSpan', { span: `${clock(f.start)}:00 to ${clock(f.end)}:00` })}.`;
	}

	function fixText(f: Fix) {
		const s = f.suggestion;
		if (!s) return t('schedule.fixNobody');
		const p = week!.people.find((x) => x.userId === s.userId);
		if (f.kind === 'short') {
			const why = p?.kind === 'casual' ? t('schedule.casualFree', { days: freeDays(p) }) : t(`schedule.kind.${s.kind}`).toLowerCase();
			return t('schedule.fixOffer', { hours: hours(s.end - s.start), span: span(s.start, s.end), name: s.name, why });
		}
		if (f.kind === 'leave') {
			const c = week!.cover[f.day][f.team];
			return t('schedule.fixCover', {
				name: s.name,
				span: span(s.start, s.end),
				day: dayShort(f.day),
				have: hours(c.ifApprovedMinutes + s.end - s.start),
				need: hours(c.needMinutes),
				first: firstName(s.name),
				after: hours((p?.weekMinutes ?? 0) + s.end - s.start)
			});
		}
		return t('schedule.fixHalf', { name: s.name, hours: hours(f.minutes) });
	}

	async function act(f: () => Promise<unknown>, done: string) {
		busy = true;
		try {
			await f();
			pop = null;
			toasts.show(done);
			await load();
		} catch (e) {
			toasts.show(errorText(e));
		} finally {
			busy = false;
		}
	}

	function applyFix(f: Fix) {
		const s = f.suggestion!;
		if (f.kind === 'short')
			return act(() => api.post('/api/schedule/shifts', { userId: s.userId, day: f.day, start: s.start, end: s.end, team: f.team }), t('schedule.offered', { name: s.name, span: span(s.start, s.end) }));
		if (f.kind === 'leave')
			return act(() => api.post(`/api/schedule/leave/${f.leaveId}/approve`, { coverUserId: s.userId }), t('schedule.leaveApprovedWith', { name: s.name }));
		const old = week!.shifts.find((x) => x.id === s.shiftId)!;
		return act(() => api.put(`/api/schedule/shifts/${old.id}`, { ...old, end: s.end }), t('schedule.halfDone', { name: s.name }));
	}

	function otherOptions(f: Fix) {
		pop = null;
		if (f.kind === 'leave' && f.leaveId) leaveId = f.leaveId;
		else openShift({ userId: f.suggestion?.userId ?? '', day: f.day, start: f.start, end: f.end || 900, team: f.team });
	}

	const hhmm = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;
	const minutes = (v: string) => {
		const m = /^(\d{1,2}):(\d{2})$/.exec(v.trim());
		return m ? Number(m[1]) * 60 + Number(m[2]) : NaN;
	};

	function openShift(s: Partial<Shift> & { day: string }) {
		pop = null;
		errors = {};
		draft = { id: s.id, userId: s.userId ?? '', day: s.day, start: hhmm(s.start ?? 420), end: hhmm(s.end ?? 900), team: s.team ?? 'housekeeping' };
		panel = true;
	}

	// What saving changes, worked out from the week on screen; the server checks again when it saves.
	const preview = $derived.by(() => {
		if (!draft || !week) return null;
		const from = minutes(draft.start);
		const to = minutes(draft.end);
		if (!(to > from)) return null;
		const old = draft.id ? week.shifts.find((s) => s.id === draft!.id) : undefined;
		const was = old && old.userId && !askedOn(old.userId, old.day) ? old.end - old.start : 0;
		const delta = to - from - was;
		const p = week.people.find((x) => x.userId === draft!.userId);
		const c = week.cover[draft.day]?.[draft.team];
		return {
			length: to - from,
			person: p ? { name: p.name, from: p.weekMinutes, to: p.weekMinutes + (old?.userId === p.userId ? delta : to - from) } : null,
			planned: { from: week.plannedMinutes, to: week.plannedMinutes + delta },
			budget: week.budgetMinutes ? { from: budgetPercent!, to: Math.round(((week.plannedMinutes + delta) * 100) / week.budgetMinutes) } : null,
			day: c ? { from: c.ifApprovedMinutes, to: c.ifApprovedMinutes + delta, need: c.needMinutes } : null
		};
	});

	async function saveShift(event: SubmitEvent) {
		event.preventDefault();
		if (!draft) return;
		const from = minutes(draft.start);
		const to = minutes(draft.end);
		errors = {
			...(Number.isNaN(from) ? { start: t('schedule.badTime') } : {}),
			...(Number.isNaN(to) ? { end: t('schedule.badTime') } : !(to > from) ? { end: t('schedule.endAfterStart') } : {})
		};
		if (Object.keys(errors).length) return;
		const body = { userId: draft.userId || null, day: draft.day, start: from, end: to, team: draft.team };
		busy = true;
		try {
			const r = draft.id
				? await api.put<{ warnings: { message: string }[] }>(`/api/schedule/shifts/${draft.id}`, body)
				: await api.post<{ warnings: { message: string }[] }>('/api/schedule/shifts', body);
			panel = false;
			draft = null;
			toasts.show([t('schedule.shiftSaved'), ...r.warnings.map((w) => w.message)].join(' '));
			await load();
		} catch (e) {
			errors = { form: errorText(e) };
		} finally {
			busy = false;
		}
	}

	async function removeShift() {
		if (!draft?.id) return;
		const id = draft.id;
		panel = false;
		draft = null;
		await act(() => api.delete(`/api/schedule/shifts/${id}`), t('schedule.shiftRemoved'));
	}

	const publish = () =>
		act(async () => {
			await api.post(`/api/schedule/publish?start=${start}`);
			publishing = false;
		}, t('schedule.publishedToast', { range }));

	const peopleOnShifts = $derived(new Set(week?.shifts.filter((s) => s.userId).map((s) => s.userId)).size);
	const gaps = $derived(week?.fixes.filter((f) => f.kind !== 'extra') ?? []);

	function closePop(event: KeyboardEvent) {
		if (event.key === 'Escape' && pop) {
			const back = document.querySelector<HTMLElement>(`[data-cell="${pop.day}-${pop.team}"]`);
			pop = null;
			back?.focus();
		}
	}
	function outside(event: MouseEvent) {
		if (pop && !(event.target as HTMLElement).closest('.popover, [data-cell]')) pop = null;
	}
</script>

<svelte:window onkeydown={closePop} onclick={outside} />
<svelte:head><title>{t('schedule.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('schedule.title')} {note}>
	{#snippet secondary()}
		{#if week?.shifts.length}<Button variant="secondary" icon="plus" onclick={() => openShift({ day })}>{t('schedule.addShift')}</Button>{/if}
	{/snippet}
	{#snippet primary()}
		{#if week?.shifts.length && !(week.published && !week.changed)}
			<Button disabled={busy} onclick={() => (publishing = true)}>
				{week.published ? t('schedule.publishChanges') : t('schedule.publish')}
			</Button>
		{/if}
	{/snippet}
</PageHeader>

<div class="stack">
<div class="weekhead">
<div class="weekbar">
	<Button variant="quiet" icon="left" iconOnly onclick={() => (start = addDays(start, -7))}>{t('schedule.prevWeek')}</Button>
	<strong>{range}</strong>
	<Button variant="quiet" icon="right" iconOnly onclick={() => (start = addDays(start, 7))}>{t('schedule.nextWeek')}</Button>
	{#if week?.published}<StatusBadge tone={week.changed ? 'warning' : 'success'}>{week.changed ? t('schedule.changedBadge') : t('schedule.publishedBadge')}</StatusBadge>{/if}
</div>

</div>
<LoadState loaded={!!week} {message} what={t('schedule.what')} onretry={load} rows={6} />

{#if week}

	{#if !week.shifts.length}
		<EmptyState title={t('schedule.emptyTitle')} text={t('schedule.emptyText')}>
			{#snippet action()}<Button disabled={busy} onclick={() => act(() => api.post(`/api/schedule/draft?start=${start}`), t('schedule.drafted'))}>{t('schedule.draftUsual')}</Button>{/snippet}
		</EmptyState>
		<p class="quiet">{t('schedule.orCopy')} <Button variant="quiet" disabled={busy} onclick={() => act(() => api.post(`/api/schedule/copy?start=${start}`), t('schedule.copied'))}>{t('schedule.copyLast')}</Button></p>
	{:else}
		{#if week.fixes.length}
			<div class="fixes" role="group" aria-label={t('schedule.toFix', { n: week.fixes.length })}>
				<span class="quiet">{t('schedule.toFix', { n: week.fixes.length })}</span>
				{#each allFixes ? week.fixes : week.fixes.slice(0, 4) as f (f.day + f.team + f.kind)}
					<button type="button" class="fix" aria-expanded={pop?.day === f.day && pop.team === f.team}
						onclick={(e) => { e.stopPropagation(); view = 'week'; day = f.day; pop = { day: f.day, team: f.team }; }}>
						<span class="dot {tone(f)}"></span>{fixTitle(f)}
					</button>
				{/each}
				{#if week.fixes.length > 4}<Button variant="quiet" onclick={() => (allFixes = !allFixes)}>{allFixes ? t('common.showLess') : t('schedule.showAllFixes', { n: week.fixes.length })}</Button>{/if}
			</div>
		{/if}

		<div class="bar">
			<div class="views"><Segmented options={[{ id: 'week', label: t('schedule.week') }, { id: 'day', label: t('schedule.dayView') }]} bind:value={view} /></div>
			{#if view === 'day'}
				<div class="daynav">
					<Button variant="quiet" icon="left" iconOnly disabled={day === week.days[0]} onclick={() => (day = addDays(day, -1))}>{t('schedule.prevDay')}</Button>
					<strong>{weekDay(day)}</strong>
					<Button variant="quiet" icon="right" iconOnly disabled={day === week.days[6]} onclick={() => (day = addDays(day, 1))}>{t('schedule.nextDay')}</Button>
				</div>
			{/if}
			<ul class="legend">
				<li><span class="key planned"></span>{t('schedule.keyPlanned')}</li>
				<li><span class="key extra"></span>{t('schedule.keyExtra')}</li>
				<li><span class="key leave"></span>{t('schedule.keyLeave')}</li>
				<li><span class="key short"></span>{t('schedule.keyShort')}</li>
			</ul>
		</div>

		{#snippet bars(list: Shift[], wide: boolean)}
			{#each list as s (s.id)}
				{@const at = place(s.start, s.end)}
				<button type="button" class="shift" class:wide style="--from: {at.start}%; --size: {at.size}%" onclick={() => openShift(s)}>
					<span class="time">{span(s.start, s.end)}</span>
					<span class="track"><span class="fill"></span></span>
					<span class="visually-hidden">{t('schedule.editShift', { name: nameOf(s.userId), day: weekDay(s.day) })}</span>
				</button>
			{/each}
		{/snippet}

		{#snippet popover(f: Fix, flip: boolean)}
			<div class="popover" class:flip role="dialog" aria-label={`${weekDay(f.day)}, ${t(`schedule.team.${f.team}`).toLowerCase()}`}>
				<header>
					<strong>{weekDay(f.day)}, {t(`schedule.team.${f.team}`).toLowerCase()}</strong>
					<StatusBadge tone={tone(f)}>{t(`schedule.kindFix.${f.kind}`)}</StatusBadge>
				</header>
				<p>{whyText(f)}</p>
				<p class="quiet">{t('schedule.fix')}</p>
				<p>{fixText(f)}</p>
				<div class="popactions">
					{#if f.suggestion}
						<Button variant="secondary" disabled={busy} onclick={() => applyFix(f)}>
							{f.kind === 'short' ? t('schedule.offerTo', { name: firstName(f.suggestion.name) }) : f.kind === 'leave' ? t('schedule.approveWithShort', { name: firstName(f.suggestion.name) }) : t('schedule.makeHalf')}
						</Button>
					{/if}
					{#if f.kind === 'extra'}
						<Button variant="quiet" onclick={() => (pop = null)}>{t('schedule.keep')}</Button>
					{:else}
						<Button variant="quiet" onclick={() => otherOptions(f)}>{t('schedule.otherOptions')}</Button>
					{/if}
				</div>
			</div>
		{/snippet}

		{#snippet coverCell(d: string, team: Team)}
			{@const c = week!.cover[d][team]}
			{@const f = fixOf(d, team)}
			{@const words = coverText(c, team)}
			<div class="covercell">
				{#if f}
					<button type="button" class="cover {c.status}" data-cell="{d}-{team}" aria-expanded={pop?.day === d && pop.team === team}
						onclick={(e) => { e.stopPropagation(); pop = pop?.day === d && pop.team === team ? null : { day: d, team }; }}>
						<CoverLines cover={c} />
						<span class="words"><span class="dot {tone(f)}"></span>{words}</span>
						{#if c.status === 'extra'}<span class="words"><span class="dot neutral"></span>{t('schedule.extraHours', { hours: hours(c.extraMinutes) })}</span>{/if}
						<span class="visually-hidden">{weekDay(d)}</span>
					</button>
					{#if pop?.day === d && pop.team === team}{@render popover(f, week!.days.indexOf(d) >= 4)}{/if}
				{:else}
					<div class="cover {team === 'front_desk' ? 'desk' : ''}">
						<CoverLines cover={c} />
						<span class="words">{#if team === 'front_desk'}<span class="dot success"></span>{/if}{words}</span>
					</div>
				{/if}
			</div>
		{/snippet}

		{#snippet personName(p: Person)}
			<div class="name">
				<strong class:quiet={p.kind === 'casual'}>{p.name}</strong>
				{#if p.label}<span class="quiet">{jobLabel(p.label)}</span>{/if}
				{#if p.atLimit}<StatusBadge tone="warning">{t('schedule.atLimit')}</StatusBadge>{/if}
			</div>
		{/snippet}

		{#snippet leaveBadge(user: string, d: string)}
			{@const l = askedOn(user, d)}
			{#if l}
				<button type="button" class="leaveask" onclick={() => (leaveId = l.id)}>
					<StatusBadge tone="warning">{t('schedule.leaveAsked')}</StatusBadge>
					<span class="visually-hidden">{l.name}, {weekDay(d)}</span>
				</button>
			{/if}
		{/snippet}

		{#if view === 'week'}
			<div class="scroll wide-only">
				<div class="grid week" role="table" aria-label={t('schedule.gridLabel', { range })}>
					<div class="row head" role="row">
						<span role="columnheader">{t('schedule.person')}</span>
						{#each week.days as d (d)}
							<span role="columnheader" class="dayhead">{weekDay(d)}</span>
						{/each}
						<span role="columnheader" class="num">{t('schedule.hours')}</span>
					</div>
					{#each TEAMS as team (team)}
						<div class="row coverrow" role="row">
							<div role="rowheader" class="name">
								<strong class="teamname">{t(`schedule.team.${team}`)}</strong>
								<span class="quiet">{team === 'housekeeping' ? t('schedule.needLines') : t('schedule.needDesk')}</span>
							</div>
							{#each week.days as d (d)}<div role="cell">{@render coverCell(d, team)}</div>{/each}
							<span role="cell" class="num">{hours(teamMinutes(team))}</span>
						</div>
						{#if team === 'front_desk' && week.nightOnCall}
							<div class="row note" role="row"><span role="cell">{t('schedule.night', { name: week.nightOnCall })}</span></div>
						{/if}
						{#each people(team) as p (p.userId)}
							<div class="row" role="row">
								<div role="rowheader">{@render personName(p)}</div>
								{#if p.kind === 'casual' && !week.shifts.some((s) => s.userId === p.userId)}
									<span role="cell" class="oncall quiet">{t('schedule.onCall', { days: freeDays(p) })}</span>
									<span role="cell"></span>
								{:else}
									{#each week.days as d (d)}
										<div role="cell" class="cell">
											{#if askedOn(p.userId, d)}{@render leaveBadge(p.userId, d)}{:else}{@render bars(shiftsOf(p.userId, d), false)}{/if}
										</div>
									{/each}
									<span role="cell" class="num">{hours(p.weekMinutes)}</span>
								{/if}
							</div>
						{/each}
					{/each}
					{#if week.shifts.some((s) => !s.userId)}
						<div class="row" role="row">
							<div role="rowheader" class="name"><strong>{t('schedule.openShifts')}</strong></div>
							{#each week.days as d (d)}<div role="cell" class="cell">{@render bars(week.shifts.filter((s) => !s.userId && s.day === d), false)}</div>{/each}
							<span role="cell"></span>
						</div>
					{/if}
					<div class="row total" role="row">
						<div role="rowheader" class="name"><strong>{t('schedule.total')}</strong>{#if budgetPercent !== null}<span class="quiet">{t('schedule.ofBudget', { percent: budgetPercent, budget: hours(week.budgetMinutes) })}</span>{/if}</div>
						{#each week.days as d (d)}<strong role="cell">{hours(dayMinutes(d))}</strong>{/each}
						<strong role="cell" class="num">{hours(week.plannedMinutes)}</strong>
					</div>
				</div>
			</div>
		{/if}

		{#if view === 'day'}
			{@const hk = week.cover[day].housekeeping}
			<div class="scroll wide-only">
				<div class="grid oneday" role="table" aria-label={weekDay(day)}>
					<div class="row head" role="row">
						<span role="columnheader">{t('schedule.person')}</span>
						<span role="columnheader" class="ticks big" aria-hidden="false">{#each [360, 480, 600, 720, 840, 960, 1080, 1200, 1320] as x (x)}<span>{clock(x)}</span>{/each}</span>
						<span role="columnheader" class="num">{t('schedule.hours')}</span>
					</div>
					{#each TEAMS as team (team)}
						{@const c = week.cover[day][team]}
						<div class="row coverrow" role="row">
							<div role="rowheader" class="name">
								<strong class="teamname">{t(`schedule.team.${team}`)}</strong>
								<span class="quiet">{team === 'housekeeping' ? t('schedule.needLines') : t('schedule.needDesk')}</span>
							</div>
							<div role="cell">{@render coverCell(day, team)}</div>
							<span role="cell" class="num">{hours(c.ifApprovedMinutes)}</span>
						</div>
						{#if team === 'front_desk' && week.nightOnCall}
							<div class="row note" role="row"><span role="cell">{t('schedule.night', { name: week.nightOnCall })}</span></div>
						{/if}
						{#each people(team).filter((p) => shiftsOf(p.userId, day).length || askedOn(p.userId, day) || (p.kind === 'casual' && p.freeDays.includes(week!.days.indexOf(day) + 1))) as p (p.userId)}
							<div class="row" role="row">
								<div role="rowheader">{@render personName(p)}</div>
								<div role="cell" class="cell daytrack">
									{#each c.short as g (g.start)}{@const at = place(g.start, g.end)}<span class="gap" style="--from: {at.start}%; --size: {at.size}%"></span>{/each}
									{#if askedOn(p.userId, day)}{@render leaveBadge(p.userId, day)}
									{:else if !shiftsOf(p.userId, day).length}<span class="quiet">{t('schedule.onCall', { days: freeDays(p) })}</span>
									{:else}{@render bars(shiftsOf(p.userId, day), true)}{/if}
								</div>
								<span role="cell" class="num">{hours(shiftsOf(p.userId, day).reduce((n, s) => n + s.end - s.start, 0))}</span>
							</div>
						{/each}
					{/each}
					<div class="row total" role="row">
						<div role="rowheader" class="name"><strong>{t('schedule.totalDay', { day: weekDay(day) })}</strong></div>
						<span role="cell" class="quiet">{t('schedule.dayTeams', { hk: hours(hk.ifApprovedMinutes), fd: hours(week.cover[day].front_desk.ifApprovedMinutes) })}</span>
						<strong role="cell" class="num">{hours(dayMinutes(day))}</strong>
					</div>
				</div>
			</div>
		{/if}

		<!-- Phone: a day strip, the day's fix, then each team's people for that day. -->
		<div class="phone">
			<div class="strip" role="group" aria-label={t('schedule.days')}>
				{#each week.days as d (d)}
					{@const f = week.fixes.find((x) => x.day === d && x.kind !== 'extra')}
					<button type="button" aria-pressed={day === d} onclick={() => (day = d)}>
						<span>{dayShort(d)}</span><strong>{dayParts(d).number}</strong>
						{#if f}<span class="flag"><span class="dot {tone(f)}"></span><span class="flagtext">{t('schedule.keyShort')}</span></span>{/if}
					</button>
				{/each}
			</div>
			{#if week.fixes.some((f) => f.kind !== 'extra')}<p class="phonekey"><span class="dot danger"></span>{t('schedule.keyShort')}</p>{/if}
			{#each week.fixes.filter((f) => f.day === day) as f (f.team + f.kind)}
				<section class="card">
					<header><strong>{t(`schedule.team.${f.team}`)}, {weekDay(f.day)}</strong><StatusBadge tone={tone(f)}>{t(`schedule.kindFix.${f.kind}`)}</StatusBadge></header>
					<p>{whyText(f)}</p>
					{#if f.suggestion}<Button block disabled={busy} onclick={() => applyFix(f)}>{f.kind === 'extra' ? t('schedule.makeHalf') : t('schedule.fillGap')}</Button>{:else if f.kind === 'short'}<Button block variant="secondary" onclick={() => openShift({ day: f.day, team: f.team })}>{t('schedule.addOpenShift')}</Button>{/if}
				</section>
			{/each}
			{#each TEAMS as team (team)}
				{@const list = people(team).filter((p) => shiftsOf(p.userId, day).length)}
				<section class="teamblock">
				<h2>{t(`schedule.team.${team}`)} ({list.length})</h2>
				<ul class="card list">
					{#each list as p (p.userId)}
						<li>
							<strong>{p.name}</strong>
							{@render bars(shiftsOf(p.userId, day), true)}
							<span class="num">{hours(shiftsOf(p.userId, day).reduce((n, s) => n + s.end - s.start, 0))}</span>
						</li>
					{:else}
						<li class="quiet">{t('schedule.nobody')}</li>
					{/each}
				</ul>
				</section>
			{/each}
			{#if week.nightOnCall}<p class="quiet">{t('schedule.night', { name: week.nightOnCall })}</p>{/if}
			<p class="card totalcard"><strong>{t('schedule.totalDay', { day: weekDay(day) })}</strong><strong>{hours(dayMinutes(day))}</strong></p>
		</div>
	{/if}
{/if}
</div>

<LeavePanel bind:id={leaveId} ondone={load} />

<SidePanel
	title={draft ? (draft.userId ? t('schedule.shiftTitle', { name: nameOf(draft.userId), day: weekDay(draft.day) }) : t('schedule.newShift')) : ''}
	bind:open={panel}
	onclose={() => (draft = null)}
>
	{#snippet meta()}
		{#if draft}<span class="quiet">{draft.id ? t('schedule.shiftNoteEdit') : t('schedule.shiftNoteNew')}</span>{/if}
	{/snippet}
	{#if draft && week}
		<form id="shift-form" onsubmit={saveShift}>
			<PanelSection title={t('schedule.who')}>
				<Select label={t('schedule.person')} options={[{ id: '', label: t('schedule.open') }, ...week.people.map((p) => ({ id: p.userId, label: p.name }))]} bind:value={draft.userId} />
				<Choice label={t('schedule.role')} options={TEAMS.map((x) => ({ id: x, label: t(`schedule.team.${x}`) }))} value={draft.team} onchange={(id) => (draft!.team = id as Team)} />
			</PanelSection>
			<PanelSection title={t('schedule.when')}>
				<Select label={t('schedule.day')} options={week.days.map((d) => ({ id: d, label: weekDay(d) }))} bind:value={draft.day} />
				<FormGrid>
					<Field label={t('schedule.start')} type="time" bind:value={draft.start} error={errors.start} />
					<Field label={t('schedule.end')} type="time" bind:value={draft.end} error={errors.end} />
				</FormGrid>
				{#if preview}
					{@const at = place(minutes(draft.start), minutes(draft.end))}
					<div class="shift wide preview" style="--from: {at.start}%; --size: {at.size}%" aria-hidden="true">
						<span class="time">{span(minutes(draft.start), minutes(draft.end))}, {hours(preview.length)}</span>
						<span class="track"><span class="fill"></span></span>
					</div>
				{/if}
			</PanelSection>
			{#if preview}
				<PanelSection title={t('schedule.effectBefore')}>
					<dl class="facts">
						{#if preview.day}
							<dt>{t('schedule.dayCover', { day: dayShort(draft.day), team: t(`schedule.team.${draft.team}`).toLowerCase() })}</dt>
							<dd>{t('schedule.fromTo', { from: hours(preview.day.from), to: hours(preview.day.to) })} {t('schedule.ofNeedShort', { need: hours(preview.day.need) })}</dd>
						{/if}
						{#if preview.person}
							<dt>{t('schedule.personWeek', { name: preview.person.name })}</dt>
							<dd>{t('schedule.fromTo', { from: hours(preview.person.from), to: hours(preview.person.to) })}</dd>
						{/if}
						<dt>{t('schedule.plannedWeek')}</dt>
						<dd>{t('schedule.fromTo', { from: hours(preview.planned.from), to: hours(preview.planned.to) })}</dd>
						{#if preview.budget}
							<dt>{t('schedule.staffBudget')}</dt>
							<dd>{t('schedule.fromTo', { from: `${preview.budget.from}%`, to: `${preview.budget.to}%` })} {t('schedule.ofNeedShort', { need: hours(week.budgetMinutes) })}</dd>
						{/if}
					</dl>
				</PanelSection>
			{/if}
			{#if draft.id}
				<PanelSection title={t('schedule.otherActions')}>
					<div><Button variant="secondary" disabled={busy} onclick={removeShift}>{t('schedule.removeShift')}</Button></div>
				</PanelSection>
			{/if}
			{#if errors.form}<p class="error" role="alert">{errors.form}</p>{/if}
		</form>
	{/if}
	{#snippet actions()}
		<p class="quiet hint">{t('schedule.saveHint')}</p>
		<Button variant="quiet" onclick={() => (panel = false)}>{t('schedule.cancel')}</Button>
		<Button type="submit" form="shift-form" disabled={busy}>{t('schedule.saveShift')}</Button>
	{/snippet}
</SidePanel>

{#if publishing && week}
	<Dialog title={t('schedule.publishTitle')} open={true} onclose={() => (publishing = false)}>
		<p>{t('schedule.publishBody', { range, n: peopleOnShifts })}</p>
		{#if gaps.length}
			<ul class="warnbox">
				{#each gaps as f (f.day + f.team)}
					{@const c = week.cover[f.day][f.team]}
					<li><span class="dot {tone(f)}"></span>{f.kind === 'leave'
						? t('schedule.stillLeave', { day: weekDay(f.day), hours: hours(c.needMinutes - c.ifApprovedMinutes), name: week.leave.find((l) => l.id === f.leaveId)?.name ?? '' })
						: t('schedule.stillShort', { day: weekDay(f.day), hours: hours(f.minutes), span: `${clock(f.start)}:00 to ${clock(f.end)}:00` })}</li>
				{/each}
			</ul>
		{/if}
		<p class="quiet">{plannedNote}</p>
		{#snippet actions()}
			<Button variant="secondary" onclick={() => (publishing = false)}>{t('schedule.goBack')}</Button>
			<Button disabled={busy} onclick={publish}>{gaps.length ? t('schedule.publishAnyway') : t('schedule.publish')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	.quiet {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	p {
		margin: 0;
	}
	.status {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.fixes {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.fix {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
		padding-inline: var(--pad-control-x);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-full);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-control);
		cursor: pointer;
	}
	.fix[aria-expanded='true'] {
		border-color: var(--color-text);
	}
	.dot {
		inline-size: var(--dot-size);
		block-size: var(--dot-size);
		border-radius: var(--radius-full);
		flex: none;
	}
	.dot.danger {
		background: var(--color-status-danger-dot);
	}
	.dot.warning {
		background: var(--color-status-warning-dot);
	}
	.dot.neutral {
		background: var(--color-status-neutral-dot);
	}
	.dot.success {
		background: var(--color-status-success-dot);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-group);
	}
	.daynav {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-group);
		margin: 0;
		padding: 0;
		list-style: none;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.legend li {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.key {
		inline-size: var(--space-6);
		block-size: var(--meter-height);
		border-radius: var(--radius-full);
	}
	.key.planned {
		background: var(--color-action);
	}
	.key.extra {
		background: var(--color-status-neutral-dot);
	}
	.key.leave {
		background: var(--color-status-warning-bg);
		outline: var(--border-width) dashed var(--color-status-warning-dot);
	}
	.key.short {
		background: var(--color-status-danger-bg);
		outline: var(--border-width) dashed var(--color-status-danger-dot);
	}
	.scroll {
		overflow-x: auto;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.grid {
		display: grid;
		min-inline-size: 100%;
	}
	.grid.week {
		grid-template-columns: var(--price-name-col) repeat(7, minmax(var(--calendar-day-col), 1fr)) auto;
	}
	.grid.oneday {
		grid-template-columns: var(--price-name-col) minmax(0, 1fr) auto;
		min-inline-size: calc(var(--price-name-col) + var(--calendar-day-col) * 6);
	}
	.row {
		display: contents;
	}
	.row > * {
		padding: var(--space-3);
		border-block-end: var(--border-width) solid var(--color-divider);
		min-inline-size: 0;
	}
	.row > :first-child {
		position: sticky;
		inset-inline-start: 0;
		background: var(--color-surface);
		z-index: var(--layer-raised);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.weekhead {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.teamblock {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.phonekey {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.phone .shift.wide .time {
		padding-inline-start: 0;
		margin-inline-start: 0;
	}
	.weekbar {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--gap-tight);
		margin-inline-start: calc(var(--space-3) * -1);
	}
	.head > * {
		background: var(--color-surface-muted);
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.head > :first-child {
		background: var(--color-surface-muted);
	}
	.coverrow > * {
		background: var(--color-surface-muted);
	}
	.coverrow > div[role='cell'] {
		padding-inline: 0; /* the day column is narrow, so the card and its own padding are the whole gutter */
	}
	.coverrow > :first-child {
		background: var(--color-surface-muted);
	}
	.dayhead {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		color: var(--color-text);
	}
	.ticks {
		display: flex;
		justify-content: space-between;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.note > * {
		grid-column: 1 / -1;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.oncall {
		grid-column: 2 / -2;
		align-self: center;
	}
	.total > * {
		background: var(--color-surface-muted);
		border-block-end: 0;
	}
	.total > :first-child {
		background: var(--color-surface-muted);
	}
	.name {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
	}
	.teamname {
		font: var(--font-body-strong);
	}
	.num {
		text-align: end;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.cell {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		position: relative;
	}
	.covercell {
		position: relative;
	}
	.cover {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		inline-size: 100%;
		padding: var(--space-2) var(--space-1);
		border: var(--border-width) solid transparent;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-text);
		font: var(--font-caption);
		text-align: start;
	}
	button.cover {
		border-color: var(--color-border);
		background: var(--color-surface);
		cursor: pointer;
	}
	button.cover[aria-expanded='true'] {
		border-color: var(--color-text);
		border-width: var(--border-width-strong);
	}
	.cover.short .words {
		color: var(--color-status-danger-fg);
		font: var(--font-label);
	}
	.cover.leave .words {
		color: var(--color-status-warning-fg);
		font: var(--font-label);
	}
	.words {
		display: block;
	}
	.words .dot {
		display: inline-block; /* in the text, so only the first line gives up width to it */
		margin-inline-end: var(--space-1);
	}
	.desk .words {
		color: var(--color-status-success-fg);
		font: var(--font-label);
	}
	.popover {
		position: absolute;
		inset-block-start: 0;
		inset-inline-start: calc(100% + var(--space-2));
		z-index: var(--layer-popover);
		inline-size: var(--form-width);
		max-inline-size: 90vw;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		box-shadow: var(--shadow-float);
		font: var(--font-body);
		white-space: normal;
	}
	.popover.flip {
		inset-inline-start: auto;
		inset-inline-end: calc(100% + var(--space-2));
	}
	.popover header,
	.card header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
	}
	.popactions {
		display: flex;
		gap: var(--gap-related);
		padding-block-start: var(--space-2);
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.shift {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		inline-size: 100%;
		min-inline-size: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-label);
		text-align: start;
		cursor: pointer;
	}
	/* The time wraps inside its day cell, so the end is never cut; the bar below shows where the shift falls. */
	.shift .time {
		padding-inline-start: 0;
		max-inline-size: 100%;
	}
	.shift.wide .time {
		padding-inline-start: 0;
		margin-inline-start: var(--from);
	}
	.track {
		position: relative;
		display: block;
		block-size: var(--meter-height);
		border-radius: var(--radius-full);
	}
	.fill {
		position: absolute;
		inset-block: 0;
		inset-inline-start: var(--from);
		inline-size: var(--size);
		border-radius: var(--radius-full);
		background: var(--color-action);
	}
	.shift {
		min-block-size: var(--control-height-compact);
	}
	.leaveask :global(.badge) {
		white-space: normal;
	}
	/* Design system, Screen sizes: controls are 44px below 1024px and 36px above */
	@media not all and (min-width: 1024px) {
		.shift,
		.leaveask {
			min-block-size: var(--control-height);
		}
	}
	@media (min-width: 1024px) {
		.leaveask {
			min-block-size: var(--control-height-compact);
		}
	}
	.shift:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	.preview {
		cursor: default;
	}
	.preview .track {
		background: var(--color-surface-sunken);
	}
	.daytrack {
		min-block-size: var(--control-height);
	}
	.gap {
		position: absolute;
		inset-block: 0;
		inset-inline-start: calc(var(--from) * 1);
		inline-size: var(--size);
		background: var(--color-status-danger-bg);
	}
	.big {
		display: flex;
		justify-content: space-between;
	}
	.leaveask {
		max-inline-size: 100%;
		text-align: start;
		padding: 0;
		border: 0;
		background: transparent;
		cursor: pointer;
		align-self: flex-start;
	}
	.error {
		color: var(--color-status-danger-fg);
	}
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.facts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: var(--gap-related);
		margin: 0;
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	.hint {
		flex-basis: 100%;
	}
	.warnbox {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: var(--space-3);
		list-style: none;
		border-radius: var(--radius-control);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
		font: var(--font-label);
	}
	.warnbox li {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.phone {
		display: none;
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.list {
		padding: 0;
		list-style: none;
		gap: 0;
	}
	.list li {
		padding-inline: var(--space-4);
		display: grid;
		grid-template-columns: var(--label-width) minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--gap-related);
		padding-block: var(--space-3);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.list li:last-child {
		border-block-end: 0;
	}
	.list .track {
		background: var(--color-surface-sunken);
	}
	.totalcard {
		flex-direction: row;
		justify-content: space-between;
		background: var(--color-surface-muted);
	}
	h2 {
		margin: 0;
		font: var(--font-body-strong);
	}
	.strip {
		display: grid;
		grid-template-columns: repeat(7, minmax(var(--control-height), 1fr));
		gap: var(--space-1);
		padding: var(--space-1);
		overflow-x: auto;
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
	}
	.strip button {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		min-block-size: var(--control-height);
		padding-block: var(--space-2);
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-text-muted);
		font: var(--font-label);
		cursor: pointer;
	}
	.strip button[aria-pressed='true'] {
		background: var(--color-surface);
		color: var(--color-text);
	}
	/* seven days will not fit a word each at 320, so the word stays for screen readers and the dot is still there */
	@media (width < 640px) {
		.flagtext {
			position: absolute;
			inline-size: 0;
			block-size: 0;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
		}
	}
	.flag {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font: var(--font-caption);
		color: var(--color-text);
	}
	@media (width < 640px) {
		.wide-only,
		.bar,
		.fixes {
			display: none;
		}
		.phone {
			display: flex;
			flex-direction: column;
			gap: var(--gap-group);
		}
		.popover {
			position: fixed;
			inset-inline: 0;
			inset-block: auto 0;
			inline-size: auto;
			max-inline-size: none;
			border-radius: var(--radius-card) var(--radius-card) 0 0;
		}
	}
</style>
