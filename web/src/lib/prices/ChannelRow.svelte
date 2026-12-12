<script lang="ts">
	// The booking-site row: whether the last run worked and, when it did not, the error and the one action that mends it.
	import { api, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { has, t } from '#lib/i18n.ts';
	import { logText } from '#lib/synclog.ts';
	import Button from '#lib/ui/Button.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Status = { connected: boolean; provider: string; state: 'never' | 'ok' | 'error' | 'off'; at: string | null; message: string; fix: string };
	type Props = { problemsOnly?: boolean };
	let { problemsOnly = false }: Props = $props();

	let status = $state<Status | null>(null);
	let name = $state('');
	let busy = $state(false);
	let message = $state('');

	// Where each kind of failure is mended.
	const where: Record<string, string> = { credentials: '/setup/channels#channel-step2', mapping: '/setup/channels#channel-step3', price: '/prices/rates' };
	const tone = { ok: 'success', error: 'danger', off: 'neutral', never: 'neutral' } as const;

	async function load() {
		try {
			const [s, p] = await Promise.all([api.get<Status>('/api/channel/status'), api.get<{ id: string; name: string }[]>('/api/channel/providers')]);
			status = s;
			const key = `channels.provider.${s.provider}`;
			name = has(key) ? t(key) : (p.find((x) => x.id === s.provider)?.name ?? s.provider);
		} catch {
			status = null; // a role that may not see channels sees no row
		}
	}
	$effect(() => {
		load();
	});

	async function retry() {
		busy = true;
		message = '';
		try {
			await api.post('/api/channel/sync', {});
			toasts.show(t('channelFix.retried'));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

{#if status && status.connected && (!problemsOnly || status.state === 'error')}
	<section class="row" class:bad={status.state === 'error'} aria-label={t('channelFix.title')}>
		<div class="head">
			<strong>{name}</strong>
			<StatusBadge tone={tone[status.state]}>{t(`channelFix.${status.state}`)}</StatusBadge>
			{#if status.at}<span class="muted">{t('channelFix.last', { when: formatWhen(status.at) })}</span>{/if}
		</div>
		{#if status.state === 'error'}
			<p class="problem" role="alert">{logText(status.message)}</p>
			<p class="muted">{t('channelFix.waiting')}</p>
			{#if message}<p class="problem" role="alert">{message}</p>{/if}
			<div>
				{#if status.fix === 'retry'}
					<Button variant="secondary" disabled={busy} onclick={retry}>{t('channelFix.fix.retry')}</Button>
				{:else}
					<Button variant="secondary" href={where[status.fix]}>{t(`channelFix.fix.${status.fix}`)}</Button>
				{/if}
			</div>
		{/if}
	</section>
{/if}

<style>
	.row {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.bad {
		border-color: var(--color-status-danger-border);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	p {
		margin: 0;
	}
	.problem {
		color: var(--color-status-danger-fg);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
