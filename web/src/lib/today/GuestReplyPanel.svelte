<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	// The desk answers a waiting guest where the desk works. One line is a quick reply; a long answer goes to Inbox.
	type Message = { sender: 'guest' | 'staff'; body: string; createdAt: string };
	let { reservationId, guest, onclose, onsent }: { reservationId: string; guest: string; onclose: () => void; onsent?: () => void } = $props();

	let messages = $state<Message[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let reply = $state('');
	let busy = $state(false);

	async function load() {
		try {
			messages = await api.get<Message[]>(`/api/reservations/${reservationId}/messages`);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		void reservationId;
		load();
	});

	async function send() {
		busy = true;
		try {
			await api.post(`/api/reservations/${reservationId}/messages`, { body: reply.trim() });
			reply = '';
			toasts.show(t('inbox.sent'));
			await load();
			onsent?.();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<SidePanel title={t('today.messageTitle', { guest })} open {onclose}>
	{#if !loaded}
		<LoadState {loaded} {message} what={t('today.messageTitle', { guest })} onretry={load} />
	{:else}
		<ul class="thread" aria-label={t('today.messageThread')}>
			{#each messages as m}
				<li class={m.sender}><span class="from">{m.sender === 'guest' ? t('messages.guest') : t('messages.hotel')} <span class="when">{formatWhen(m.createdAt)}</span></span><p>{m.body}</p></li>
			{/each}
		</ul>
		{#if message}<p class="fail" role="alert">{message}</p>{/if}
		<Field label={t('inbox.reply')} bind:value={reply} />
		<p class="muted">{t('inbox.sendReplyNote')} <a href="/inbox?reservation={encodeURIComponent(reservationId)}">{t('today.messageLong')}</a></p>
	{/if}
	{#snippet actions()}
		<Button disabled={busy || !reply.trim()} onclick={send}>{t('inbox.sendReply', { name: guest })}</Button>
	{/snippet}
</SidePanel>

<style>
	.thread { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
	.thread li { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-3); border-radius: var(--radius-card); background: var(--color-surface); border: var(--border-width) solid var(--color-border); }
	.thread li.staff { background: var(--color-status-info-bg); }
	.thread p { margin: 0; overflow-wrap: anywhere; }
	.from { font: var(--font-label); }
	.when, .muted { color: var(--color-text-muted); font: var(--font-caption); }
	.muted { margin: 0; }
	.fail { margin: 0; color: var(--color-status-danger-fg); }
</style>
