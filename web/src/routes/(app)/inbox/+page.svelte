<script lang="ts">
	import { formatTime } from '#lib/format.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { actionText, alertText } from '#lib/alerts/alertText.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import { t } from '#lib/i18n.ts';
	import { buildInbox, notHidden, inView, kindCounts, notesOf, ownersOf, pastTargetOf, workKey, type AlertRow, type ChangeRequest, type Item, type Kind, type Owner, type Review, type Thread, type View } from '#lib/inbox/inbox.ts';
	import { session } from '#lib/session.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import { formatWait } from '#lib/today/today.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Select from '#lib/ui/Select.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Message = { sender: 'guest' | 'staff'; body: string; createdAt: string };
	type Booking = { code: string; status: string; rooms: { from: string; to: string }[] };

	let items = $state<Item[]>([]);
	let loaded = $state(false);
	let updated = $state('');
	// Taking and sending need the network, so they wait until the connection is back.
	const off = $derived(!connection.online);
	let failure = $state('');
	let kind = $state<'all' | Kind>('all');
	let view = $state<View>('all');
	let owners = $state<Record<string, Owner>>({});
	let people = $state<{ id: string; name: string }[]>([]);
	let giveTo = $state('');
	let giveNote = $state('');
	let sendKind = $state('');
	let late = $state<Set<string>>(new Set());
	let notes = $state<Record<string, { note: string; draft: string }>>({});
	let closeWhy = $state('');
	const me = $derived(session.current?.user.id ?? '');
	let open = $state<Item | null>(null);
	let panelOpen = $state(false);
	let message = $state('');
	let messages = $state<Message[]>([]);
	let booking = $state<Booking | null>(null);
	let reply = $state('');
	let issue = $state('');
	let busy = $state(false);
	let unsent = $state<'' | 'held' | 'lost'>(''); // why the last reply did not go out
	let refundFor = $state<string | null>(null);
	let now = $state(Date.now());

	const counts = $derived(kindCounts(items));
	const shown = $derived(items.filter((i) => (kind === 'all' || i.kind === kind) && inView(i, owners, me, view)));
	const lockedBy = $derived(open && owners[workKey(open)]?.id !== me ? (owners[workKey(open)] ?? null) : null);
	const mine = $derived(!!open && owners[workKey(open)]?.id === me);
	const canAssign = $derived(['owner', 'manager'].includes(session.effectiveRole ?? ''));
	const views = $derived((['all', 'mine', 'waiting'] as const).map((id) => ({ id, label: t(`inbox.view.${id}`, { n: items.filter((i) => inView(i, owners, me, id)).length }) })));
	const options = $derived((['all', 'message', 'review', 'request', 'alert'] as const).map((id) => ({ id, label: t(`inbox.kind.${id}`, { n: counts[id] }) })));
	const tones = { message: 'info', review: 'neutral', request: 'warning', alert: 'danger' } as const;

	const wait = (at: string) => t('inbox.waiting', { wait: formatWait(Math.max(1, Math.floor((now - new Date(at).getTime()) / 60000))) });
	const firstName = (full: string) => full.split(' ')[0] || full;

	async function load() {
		// A role that may not see one of the sources still sees the rest.
		const [th, rv, al, rq, tm] = await Promise.allSettled([
			api.get<Thread[]>('/api/messages'),
			// Only the owner and the manager read reviews; asking as anyone else is refused and shows in the console.
			['owner', 'manager'].includes(session.effectiveRole ?? '') ? api.get<Review[]>('/api/reviews') : Promise.resolve<Review[]>([]),
			api.get<AlertRow[]>('/api/alerts'),
			api.get<ChangeRequest[]>('/api/change-requests'),
			// Who holds what; without it every item reads as waiting.
			api.get<{ groups: Parameters<typeof ownersOf>[0]; hidden?: string[]; today?: { id: string; name: string; status: string }[] }>('/api/team/now')
		]);
		owners = tm.status === 'fulfilled' ? ownersOf(tm.value.groups) : {};
		late = tm.status === 'fulfilled' ? pastTargetOf(tm.value.groups) : new Set();
		notes = tm.status === 'fulfilled' ? notesOf(tm.value.groups) : {};
		const hidden = tm.status === 'fulfilled' ? (tm.value.hidden ?? []) : [];
		people = tm.status === 'fulfilled' ? (tm.value.today ?? []).filter((m) => m.status === 'on_shift') : [];
		const ok = <T,>(r: PromiseSettledResult<T[]>) => (r.status === 'fulfilled' ? r.value : []);
		if ([th, al, rq].every((r) => r.status === 'rejected')) failure = errorText((th as PromiseRejectedResult).reason);
		else failure = '';
		items = notHidden(buildInbox({ threads: ok(th), reviews: ok(rv), alerts: ok(al), requests: ok(rq) }), hidden);
		loaded = true;
		updated = formatTime(new Date(), session.timeZone);
		now = Date.now();
	}

	$effect(() => {
		load().then(() => {
			// A link from Today or a bell opens the thread of that stay.
			const want = page.url.searchParams.get('reservation');
			const hit = want && !open ? items.find((i) => i.kind === 'message' && i.data.reservationId === want) : undefined;
			if (hit) select(hit);
		});
		const timer = setInterval(load, 20_000);
		return () => clearInterval(timer);
	});

	async function select(item: Item) {
		open = item;
		panelOpen = true;
		message = '';
		unsent = '';
		reply = owners[workKey(item)]?.id === me ? (notes[workKey(item)]?.draft ?? '') : '';
		issue = '';
		giveTo = '';
		giveNote = '';
		sendKind = '';
		closeWhy = '';
		booking = null;
		messages = [];
		if (item.kind !== 'message') return;
		try {
			[messages, booking] = await Promise.all([api.get<Message[]>(`/api/reservations/${item.data.reservationId}/messages`), api.get<Booking>(`/api/reservations/${item.data.reservationId}`).catch(() => null)]);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	/** Fills a template with the guest's first name and the dates of the stay. */
	function fill(id: string) {
		if (!open) return;
		const name = firstName(open.kind === 'message' ? open.data.guest : open.kind === 'review' ? open.data.name : '');
		const stay = booking?.rooms[0];
		reply = t(`inbox.template.${id}.text`, { name, from: stay ? formatDay(stay.from) : '', to: stay ? formatDay(stay.to) : '' });
	}

	async function act(run: () => Promise<unknown>, done: string, close = false) {
		busy = true;
		message = '';
		try {
			await run();
			toasts.show(done);
			if (close) panelOpen = false;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const claim = (x: Item, action: 'claim' | 'release' | 'take-over', done: string) => act(() => api.post(`/api/team/items/${workKey(x).split('/')[0]}/${workKey(x).split('/')[1]}/${action}`, {}), done);
	const send = (x: Item, action: string, body: unknown, done: string) => act(() => api.post(`/api/team/items/${workKey(x)}/${action}`, body), done, true);
	// The server holds a reply when the thread has more messages than the sender read.
	async function sendReply(x: Thread) {
		const path = `/api/reservations/${x.reservationId}/messages`;
		busy = true;
		message = '';
		try {
			await api.post(path, { body: reply, seen: messages.length });
			unsent = '';
			toasts.show(t('inbox.sent'));
			panelOpen = false;
			await load();
		} catch (e) {
			if (e instanceof ApiError && (e.code === 'wrote_again' || e.code === 'already_replied')) {
				unsent = 'held';
				messages = await api.get<Message[]>(path).catch(() => messages);
				message = t(`inbox.held.${e.code}`);
			} else {
				unsent = e instanceof ApiError ? '' : 'lost';
				message = e instanceof ApiError ? errorText(e) : t('inbox.notSent');
			}
		} finally {
			busy = false;
		}
	}
	const replyReview = (x: Review) => act(() => api.post(`/api/reviews/${x.id}/reply`, { text: reply }), t('inbox.replySaved'), true);
	/** The stored texts staff may send by hand from a booking; the API refuses the rest. */
	const savedKinds = ['booking_confirmation', 'room_ready', 'review_request'];
	const sendSaved = (x: Thread) => act(() => api.post(`/api/reservations/${x.reservationId}/send-template`, { kind: sendKind }).then(() => (sendKind = '')), t('inbox.savedSent'));
	const snoozeItems = $derived(
		open
			? late.has(workKey(open))
				? [{ label: t('inbox.snooze'), disabled: true, hint: t('inbox.snoozePast'), onclick: () => {} }]
				: [30, 60].map((m) => ({ label: t(`inbox.snooze${m}`), disabled: off || busy || !!lockedBy, hint: '', onclick: () => open && send(open, 'snooze', { minutes: m }, t('inbox.snoozed')) }))
			: []
	);
	const createIssue =(x: Thread) => act(() => api.post(`/api/reservations/${x.reservationId}/issues`, { description: issue }).then(() => (issue = '')), t('inbox.issueCreated'));
	const decide = (x: ChangeRequest, path: 'approve' | 'decline') => act(() => api.post(`/api/change-requests/${x.id}/${path}`), t(path === 'approve' ? 'inbox.request.approved' : 'inbox.request.declined'), true);
	const alertRun = (x: AlertRow, verb: 'apply' | 'dismiss' | 'snooze') => act(() => api.post(`/api/alerts/${x.id}/${verb}`, verb === 'snooze' ? { hours: 3 } : undefined), t('inbox.done'), true);

	const titleOf = (i: Item) => (i.kind === 'message' ? `${i.data.guest} · ${i.data.code}` : i.kind === 'review' ? i.data.name : i.kind === 'request' ? `${i.data.guest} · ${i.data.code}` : alertText(i.data));
	const lineOf = (i: Item) =>
		i.kind === 'message'
			? i.data.last
			: i.kind === 'review'
				? `${t('reviews.rating', { rating: i.data.rating })}${i.data.comment ? ': ' + i.data.comment : ''}`
				: i.kind === 'request'
					? `${t('common.dayRange', { from: formatDay(i.data.oldFrom), to: formatDay(i.data.oldTo) })} → ${t('common.dayRange', { from: formatDay(i.data.from), to: formatDay(i.data.to) })}`
					: (i.data.action ? actionText(i.data) : '');
</script>

<svelte:head><title>{t('inbox.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('inbox.title')} note={t('inbox.note')} />

{#if off}
	<p class="notice" role="status">{t('inbox.offline', { time: updated })}</p>
{/if}
{#if failure}
	<p class="notice danger" role="alert">{t('inbox.loadFailed', { reason: failure })} <Button variant="quiet" onclick={load}>{t('common.retry')}</Button></p>
{/if}

{#if !loaded}
	<SkeletonRows rows={4} />
{:else}
	<Segmented options={views} bind:value={view} />
		<div class="filter" role="group" aria-label={t('inbox.filter')}>
		{#each options as o (o.id)}<button type="button" aria-pressed={kind === o.id} onclick={() => (kind = o.id)}>{o.label}</button>{/each}
	</div>
	{#if shown.length === 0}
		<EmptyState title={t('inbox.emptyTitle')} text={kind === 'all' ? t('inbox.emptyAll') : t('inbox.emptyKind')}>
			{#snippet action()}{#if kind !== 'all'}<Button variant="secondary" onclick={() => (kind = 'all')}>{t('inbox.showAll')}</Button>{:else}<Button variant="secondary" href="/today">{t('inbox.emptyAction')}</Button>{/if}{/snippet}
		</EmptyState>
	{:else}
		<ul class="items" aria-label={t('inbox.list')}>
			{#each shown as item (item.key)}
				<li>
					<button type="button" class:on={open?.key === item.key && panelOpen} aria-pressed={open?.key === item.key && panelOpen} onclick={() => select(item)}>
						<span class="top"><strong>{titleOf(item)}</strong><span class="when">{wait(item.at)}</span></span>
						<span class="said">{lineOf(item)}</span>
						<span class="badges"><StatusBadge tone={tones[item.kind]}>{t(`inbox.badge.${item.kind}`)}</StatusBadge>
							{#if owners[workKey(item)]}<span class="muted">{t('inbox.takenBy', { name: owners[workKey(item)].name })}</span>{/if}</span>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
{/if}

<SidePanel title={open ? titleOf(open) : ''} bind:open={panelOpen} onclose={() => (open = null)}>
	{#snippet meta()}
		{#if open}<span class="muted">{wait(open.at)}</span>{/if}
{/snippet}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if open && mine && notes[workKey(open)]?.note}<p class="notice" role="status">{t('inbox.givenNote', { note: notes[workKey(open)].note })}</p>{/if}

	{#if open}
		<div class="row">
			{#if lockedBy}
				<p class="notice" role="status">{t('inbox.takenByOther', { name: lockedBy.name })}</p>
				{#if canAssign}<Button variant="secondary" disabled={off || busy} onclick={() => open && claim(open, 'take-over', t('team.takenOver'))}>{t('team.takeOver')}</Button>{/if}
			{:else if mine}
				<Button variant="quiet" disabled={off || busy} onclick={() => open && claim(open, 'release', t('inbox.given'))}>{t('inbox.give')}</Button>
			{:else}
				<Button variant="secondary" disabled={off || busy} onclick={() => open && claim(open, 'claim', t('team.takenOver'))}>{t('inbox.take')}</Button>
			{/if}
				
				{#if canAssign && people.length > 0}
					<Select label={t('inbox.giveTo')} options={[{ id: '', label: t('inbox.pickPerson') }, ...people.map((m) => ({ id: m.id, label: m.name }))]} bind:value={giveTo} />
					<label class="area"><span>{t('inbox.giveNote')}</span><textarea rows="2" maxlength="300" bind:value={giveNote}></textarea></label>
					<Button variant="secondary" disabled={off || busy || !giveTo} onclick={() => open && send(open, 'assign', { userId: giveTo, note: giveNote, draft: reply }, t('inbox.assigned'))}>{t('inbox.giveTo')}</Button>
				{/if}
		</div>
	{/if}

	{#if open?.kind === 'message'}
		<ul class="thread">
			{#each messages as m, i (i)}
				<li class={m.sender}><span class="from"><strong>{m.sender === 'guest' ? t('messages.guest') : t('messages.hotel')}</strong></span><p>{m.body}</p></li>
			{/each}
		</ul>
	{:else if open?.kind === 'review'}
		<p><strong>{t('reviews.rating', { rating: open.data.rating })}</strong>, {open.data.name}</p>
		<p>{open.data.comment || '—'}</p>
	{:else if open?.kind === 'request'}
		<dl class="facts">
			<dt>{t('inbox.request.now')}</dt><dd>{t('common.dayRange', { from: formatDay(open.data.oldFrom), to: formatDay(open.data.oldTo) })}</dd>
			<dt>{t('inbox.request.asked')}</dt><dd>{t('common.dayRange', { from: formatDay(open.data.from), to: formatDay(open.data.to) })}</dd>
			{#if open.data.note}<dt>{t('inbox.request.note')}</dt><dd>{open.data.note}</dd>{/if}
		</dl>
		<p class="muted">{t('inbox.request.effect')}</p>
	{:else if open?.kind === 'alert'}
		<p>{alertText(open.data)}</p>
		{#if open.data.action?.changes?.length}
			<p class="muted">{t('inbox.alert.willDo')}</p>
			<ul class="plain">{#each open.data.action.changes as c (c)}<li>{c}</li>{/each}</ul>
		{/if}
	{/if}

	{#if open?.kind === 'message' || open?.kind === 'review'}
		<form id="reply-form" class="reply" onsubmit={(e) => { e.preventDefault(); if (open?.kind === 'message') sendReply(open.data); else if (open?.kind === 'review') replyReview(open.data); }}>
			<div class="templates" role="group" aria-label={t('inbox.templates')}>
				<span class="muted">{t('inbox.templates')}</span>
				<div class="row">{#each open.kind === 'message' ? ['received', 'early', 'sorry'] : ['reviewThanks', 'reviewSorry'] as id (id)}
					<Button type="button" variant="secondary" onclick={() => fill(id)}>{t(`inbox.template.${id}`)}</Button>
				{/each}</div>
			</div>
			<label class="area"><span>{t('inbox.reply')}</span><textarea rows="4" maxlength={open.kind === 'review' ? 1000 : 2000} bind:value={reply}></textarea></label>
			<small class="muted">{open.kind === 'message' ? t('inbox.sendReplyNote') : t('inbox.replyReviewNote')}</small>
		</form>
	{/if}

	{#if open?.kind === 'message'}
		<section class="other" aria-label={t('inbox.otherActions')}>
			<h3>{t('inbox.otherActions')}</h3>
			<div class="row">
				<Select label={t('inbox.savedLabel')} options={[{ id: '', label: t('inbox.savedPick') }, ...savedKinds.map((k) => ({ id: k, label: t(`msgs.kind.${k}`) }))]} bind:value={sendKind} />
				<Button variant="secondary" disabled={off || busy || !!lockedBy || !sendKind} onclick={() => open?.kind === 'message' && sendSaved(open.data)}>{t('inbox.savedSend')}</Button>
			</div>
			<small class="muted">{t('inbox.savedNote')}</small>
			<label class="area"><span>{t('inbox.issueLabel')}</span><textarea rows="2" maxlength="1000" bind:value={issue}></textarea></label>
			<small class="muted">{t('inbox.issueNote', { code: open.data.code })}</small>
			<div class="row">
				<Button variant="secondary" disabled={off || busy || !!lockedBy || !issue.trim()} onclick={() => open?.kind === 'message' && createIssue(open.data)}>{t('inbox.createIssue')}</Button>
				<Button variant="secondary" onclick={() => { refundFor = open?.kind === 'message' ? open.data.reservationId : null; panelOpen = false; }}>{t('inbox.offerRefund')}</Button>
				<Button variant="quiet" href={`/calendar?reservation=${open.data.reservationId}`}>{t('inbox.openBooking')}</Button>
			</div>
			<small class="muted">{t('inbox.refundNote')}</small>
		</section>
	{:else if open?.kind === 'request'}
		<section class="other" aria-label={t('inbox.otherActions')}>
			<h3>{t('inbox.otherActions')}</h3>
			<small class="muted">{t('inbox.request.declineNote')}</small>
			<div><Button variant="secondary" disabled={off || busy || !!lockedBy} onclick={() => open?.kind === 'request' && decide(open.data, 'decline')}>{t('inbox.request.decline')}</Button></div>
		</section>
	{:else if open?.kind === 'alert'}
		<section class="other" aria-label={t('inbox.otherActions')}>
			<h3>{t('inbox.otherActions')}</h3>
			<div class="row">
				<Button variant="quiet" disabled={off || busy || !!lockedBy} onclick={() => open?.kind === 'alert' && alertRun(open.data, 'snooze')}>{t('inbox.alert.snooze')}</Button>
				<Button variant="quiet" disabled={off || busy || !!lockedBy} onclick={() => open?.kind === 'alert' && alertRun(open.data, 'dismiss')}>{t('inbox.alert.dismiss')}</Button>
			</div>
		</section>
	{/if}

		{#if open && open.kind !== 'alert'}
		<section class="other" aria-label={t('inbox.closeItem')}>
			<div class="row">
				<MoreMenu label={t('inbox.more')} items={snoozeItems} below />
				<Select label={t('inbox.closeWhy')} options={[{ id: '', label: t('inbox.closeReason') }, ...['phone', 'in_person', 'not_needed', 'spam'].map((r) => ({ id: r, label: t('inbox.closeReason.' + r) }))]} bind:value={closeWhy} />
				<Button variant="secondary" disabled={off || busy || !!lockedBy || !closeWhy} onclick={() => open && send(open, 'close', { reason: closeWhy }, t('inbox.closed'))}>{t('inbox.closeItem')}</Button>
							</div>
		</section>
	{/if}
	{#snippet actions()}
		{#if open?.kind === 'message'}
			<Button type="submit" form="reply-form" disabled={off || busy || !!lockedBy || !reply.trim()}>{unsent === 'held' ? t('inbox.sendAnyway') : unsent === 'lost' ? t('inbox.sendAgain') : t('inbox.sendReply', { name: firstName(open.data.guest) })}</Button>
		{:else if open?.kind === 'review'}
			<Button type="submit" form="reply-form" disabled={off || busy || !!lockedBy || !reply.trim()}>{t('inbox.replyReview')}</Button>
		{:else if open?.kind === 'request'}
			<Button disabled={off || busy || !!lockedBy} onclick={() => open?.kind === 'request' && decide(open.data, 'approve')}>{t('inbox.request.approve')}</Button>
		{:else if open?.kind === 'alert'}
			{#if open.data.action?.kind === 'open'}
				<Button onclick={() => goto(String(open?.kind === 'alert' ? (open.data.action?.params?.path ?? '/') : '/'))}>{actionText(open.data)}</Button>
			{:else if open.data.action}
				<Button disabled={off || busy || !!lockedBy} onclick={() => open?.kind === 'alert' && alertRun(open.data, 'apply')}>{actionText(open.data)}</Button>
			{/if}
		{/if}
	{/snippet}
</SidePanel>

<ReservationPanel id={refundFor} startTab="money" onclose={() => (refundFor = null)} onchange={load} />

<style>
	.filter {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		margin-block-end: var(--gap-group);
	}
	.filter button {
		min-block-size: var(--row-height);
		padding-inline: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-full);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-label);
		cursor: pointer;
	}
	.filter button[aria-pressed='true'] {
		font-weight: var(--font-weight-semibold);
		border-color: var(--color-action);
		background: var(--color-action-wash);
	}
	/* one row on a phone, words wrap inside a chip so none sits off screen; the padding leaves room for the focus ring */
	@media (width < 640px) {
		.filter {
			flex-wrap: nowrap;
			overflow-x: auto;
			padding: var(--space-1);
		}
		.filter button {
			min-inline-size: 0;
			flex: 1 1 auto;
			padding-inline: var(--space-1);
		}
	}
	.filter button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.items,
	.thread,
	.plain {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.items button {
		inline-size: 100%;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
		padding: var(--space-3);
		min-block-size: var(--row-height);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	.items button.on {
		border-color: var(--color-action);
	}
	@media (hover: hover) {
		.items button:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.items button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.top {
		inline-size: 100%;
		display: flex;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.when,
	.muted {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.when {
		flex: none;
	}
	.said {
		max-inline-size: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--color-text-muted);
	}
	.thread li {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-3);
		border-radius: var(--radius-card);
		background: var(--color-surface-muted);
	}
	.thread li.staff {
		background: var(--color-action-wash);
	}
	p {
		margin: 0;
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-2) var(--gap-group);
		margin: 0;
	}
	.facts dt {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.facts dd {
		margin: 0;
	}
	.reply,
	.other {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin-block-start: var(--gap-group);
	}
	.other h3 {
		margin: 0;
		font: var(--font-label);
	}
	.templates {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.row .area {
		flex-basis: 100%;
	}
	.area {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	textarea {
		inline-size: 100%;
		box-sizing: border-box;
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		font: var(--font-input);
		color: var(--color-text);
		background: var(--color-surface);
		resize: vertical;
	}
	textarea:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
</style>
