<script lang="ts">
	import { session } from '#lib/session.svelte.ts';
	import { dateFormat, formatTime } from '#lib/format.ts';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import type { Alert } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { actionText, alertText } from './alertText.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	// settled: lets a screen hold its content back until the alerts have answered (or failed), so nothing jumps when they arrive.
	let { onchange, audience = 'all', title, exclude = [], elsewhere = 0, onScreen = 0, settled = $bindable(false), hideWhenEmpty = false, refresh = 0 }: { refresh?: number; onchange?: () => void; audience?: 'all' | 'decisions'; title?: string; exclude?: string[]; elsewhere?: number; onScreen?: number; settled?: boolean; hideWhenEmpty?: boolean } = $props();
	let loaded = $state(false);
	let alerts = $state<Alert[]>([]);
	// The owner's list holds only what needs a decision. The team's chores are one line.
	// A screen that already shows some kinds of alert as its own rows leaves them out here.
	const wanted = $derived(alerts.filter((a) => !exclude.includes(a.checkKind)));
	const shown = $derived(audience === 'decisions' ? wanted.filter((a) => a.targetRole === 'owner' || a.targetRole === 'manager') : wanted);
	const others = $derived(wanted.length - shown.length);
	let lastRun = $state<string | null>(null);
	let message = $state('');
	let confirming = $state<Alert | null>(null);
	let confirmOpen = $state(false);

	const tones = { urgent: 'danger', warning: 'warning', info: 'info' } as const;
	const words = { urgent: t('attention.urgent'), warning: t('attention.needsAction'), info: t('attention.info') } as const;

	async function load() {
		try {
			alerts = await api.get<Alert[]>('/api/alerts');
			lastRun = (await api.get<{ lastRun: string | null }>('/api/alerts/status')).lastRun;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		} finally {
			settled = true;
		}
	}

	$effect(() => { if (refresh) void load(); }); // the screen bumps this after a booking changes

	onMount(() => {
		load();
		const timer = setInterval(load, 20_000);
		return () => clearInterval(timer);
	});

	async function run(path: string, body?: unknown) {
		message = '';
		try {
			const done = confirming?.action?.changes?.[0];
			await api.post(path, body);
			confirmOpen = false;
			if (done) toasts.show(done);
			await load();
			onchange?.(); // the screen around the panel shows the same bookings, so it reloads too
		} catch (e) {
			message = errorText(e);
		}
	}

	function choose(a: Alert) {
		if (a.action?.kind === 'open') goto(String(a.action.params?.path ?? '/'));
		else {
			confirming = a;
			confirmOpen = true;
		}
	}
	const time = (iso: string) => formatTime(new Date(iso), session.timeZone);
</script>

{#if !(hideWhenEmpty && loaded && shown.length === 0 && elsewhere === 0)}
<section class="panel" aria-label={t('attention.title')}>
	<h2>{title ?? t('attention.title')}</h2>
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}

	{#if loaded && shown.length === 0 && elsewhere > 0}
		<p class="muted"><a href="/today">{t(elsewhere === 1 ? 'attention.elsewhere.one' : 'attention.elsewhere', { count: elsewhere })}</a></p>
	{:else if loaded && shown.length === 0}
		<p class="muted">{t(onScreen ? 'attention.noneMore' : title ? 'attention.noDecisions' : 'attention.none')}{lastRun ? ` ${t('attention.checked', { time: time(lastRun) })}` : ''}</p>
	{:else}
		<ul>
			{#each shown as a (a.id)}
				<li class={a.severity}>
					<p class="what"><StatusBadge tone={tones[a.severity]}>{words[a.severity]}</StatusBadge><span class="text">{alertText(a)}</span></p>
					<p class="row">
						{#if a.action}<Button variant={a.action.label === 'Mark as no-show' ? 'danger' : 'secondary'} onclick={() => choose(a)}>{actionText(a)}</Button>{/if}
						<Button variant="quiet" onclick={() => run(`/api/alerts/${a.id}/snooze`, { hours: 3 })}>{t('attention.snooze')}</Button>
						<Button variant="quiet" onclick={() => run(`/api/alerts/${a.id}/dismiss`)}>{t('attention.dismiss')}</Button>
					</p>
				</li>
			{/each}
		</ul>
	{/if}
	{#if others}<p class="muted">{t(others === 1 ? 'attention.withTeam.one' : 'attention.withTeam', { n: others })}</p>{/if}
</section>
{/if}

<Dialog title={confirming ? actionText(confirming) : ''} bind:open={confirmOpen}>
	<p class="muted">{t('attention.willDo')}</p>
	<ul class="changes">
		{#each confirming?.action?.changes ?? [] as c (c)}<li>{c}</li>{/each}
	</ul>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (confirmOpen = false)}>{t('common.cancel')}</Button>
		<Button onclick={() => confirming && run(`/api/alerts/${confirming.id}/apply`)}>{(confirming && actionText(confirming)) || t('attention.apply')}</Button>
	{/snippet}
</Dialog>

<style>
	.panel {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.panel > ul > li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.panel > ul > li + li {
		padding-block-start: var(--space-3);
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.text {
		font: var(--font-body);
		color: var(--color-text);
	}
	.what {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.changes li {
		font: var(--font-body);
	}
	/* On a phone the action takes its own line, so Dismiss never drops alone below it. */
	@media (width < 640px) {
		.row {
			flex-basis: 100%;
		}
		.row > :global(*) {
			flex: 1 1 0;
		}
		.row > :global(:first-child:nth-last-child(3)) {
			flex: 1 0 100%;
		}
	}
</style>
