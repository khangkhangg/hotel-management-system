<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { formatWait } from '#lib/today/today.ts';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Thread = { reservationId: string; code: string; guest: string; last: string; lastSender: string; lastAt: string; unread: number };
	type Message = { sender: 'guest' | 'staff'; body: string; createdAt: string };
	type Booking = { code: string; status: string; rooms: { from: string; to: string; roomTypeName: string }[] };

	let threads = $state<Thread[]>([]);
	let open = $state<Thread | null>(null);
	let panelOpen = $state(false);
	let messages = $state<Message[]>([]);
	let booking = $state<Booking | null>(null);
	let text = $state('');
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);

	// A guest whose last message has no answer waits, whether or not anyone has read it. The one waiting longest comes first.
	const waiting = (th: Thread) => th.lastSender === 'guest';
	const sorted = $derived(
		[...threads].sort((a, b) => (waiting(a) === waiting(b) ? (waiting(a) ? a.lastAt.localeCompare(b.lastAt) : b.lastAt.localeCompare(a.lastAt)) : waiting(a) ? -1 : 1))
	);

	async function load() {
		try {
			threads = await api.get<Thread[]>('/api/messages');
			loaded = true;
			// A link from the front desk's lists opens that guest's thread.
			const want = page.url.searchParams.get('reservation');
			const th = want && !open ? threads.find((x) => x.reservationId === want) : undefined;
			if (th) await select(th);
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function select(th: Thread) {
		open = th;
		panelOpen = true;
		message = '';
		booking = null;
		try {
			[messages, booking] = await Promise.all([api.get<Message[]>(`/api/reservations/${th.reservationId}/messages`), api.get<Booking>(`/api/reservations/${th.reservationId}`).catch(() => null)]);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function send(event: SubmitEvent) {
		event.preventDefault();
		if (!open || !text.trim()) return;
		busy = true;
		message = '';
		try {
			await api.post(`/api/reservations/${open.reservationId}/messages`, { body: text });
			text = '';
			messages = await api.get<Message[]>(`/api/reservations/${open.reservationId}/messages`);
			toasts.show(t('messages.sent'));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
	const sendOnCtrlEnter = (e: KeyboardEvent) => {
		if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) (e.currentTarget as HTMLTextAreaElement).form?.requestSubmit();
	};
</script>

<svelte:head><title>{t('messages.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('messages.title')} note={t('messages.note')} />
{#if message && !panelOpen}<p class="notice danger" role="alert">{message}</p>{/if}

{#if loaded}
	{#if threads.length === 0}
		<p class="muted">{t('messages.none')}</p>
	{:else}
		<ul class="threads" aria-label={t('messages.title')}>
			{#each sorted as th (th.reservationId)}
				<li>
					<button type="button" class:on={open?.reservationId === th.reservationId} aria-pressed={open?.reservationId === th.reservationId} onclick={() => select(th)}>
						<span class="top"><strong>{th.guest} · {th.code}</strong><span class="when">{waiting(th) ? t('messages.waiting', { wait: formatWait(Math.max(0, Math.floor((Date.now() - new Date(th.lastAt).getTime()) / 60000))) }) : formatWhen(th.lastAt)}</span></span>
						<span class="said">{th.last}</span>
						{#if waiting(th)}<span><StatusBadge tone="warning">{t('messages.needsReply')}</StatusBadge></span>{/if}
					</button>
				</li>
			{/each}
		</ul>
	{/if}
{/if}

<SidePanel title={open?.guest ?? t('messages.title')} bind:open={panelOpen} onclose={() => (open = null)}>
	{#snippet meta()}
		{#if open}
			<span class="muted">{open.code}</span>
			{#if booking?.rooms[0]}<span class="muted">{formatDay(booking.rooms[0].from)} to {formatDay(booking.rooms[0].to)}</span>{/if}
			<a href="/calendar?reservation={open.reservationId}">{t('messages.openBooking')}</a>
		{/if}
	{/snippet}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	<ul class="thread">
		{#each messages as m, i (i)}
			<li class={m.sender}>
				<span class="from"><strong>{m.sender === 'guest' ? t('messages.guest') : t('messages.hotel')}</strong> <span class="muted">{formatWhen(m.createdAt)}</span></span>
				<p>{m.body}</p>
			</li>
		{/each}
	</ul>
	<form id="reply-form" onsubmit={send}>
		<label class="area"><span>{t('messages.reply')}</span><textarea rows="4" maxlength="2000" bind:value={text} onkeydown={sendOnCtrlEnter}></textarea></label>
	</form>
	{#snippet actions()}
		<small>{t('messages.sendHint')}</small>
		<Button type="submit" form="reply-form" disabled={busy || !text.trim()}>{t('messages.send')}</Button>
	{/snippet}
</SidePanel>

<style>
	p {
		margin: 0;
	}
	.threads,
	.thread {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: var(--page-width);
	}
	.threads button {
		inline-size: 100%;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	.threads button.on {
		border-color: var(--color-action);
	}
	.top {
		inline-size: 100%;
		display: flex;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.when {
		flex: none;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.said {
		max-inline-size: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--color-text-muted);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.from {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
	}
	a {
		color: var(--color-action-ink);
	}
	@media (hover: hover) {
		.threads button:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.threads button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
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
	#reply-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding-block-start: var(--gap-group);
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
