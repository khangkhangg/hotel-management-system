<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import { errorText } from './errors.ts';
	import Button from '#lib/ui/Button.svelte';
	import DateSheet from './parts/DateSheet.svelte';
	import { guestDay } from './monthly.ts';

	type Props = {
		token: string;
		from: string;
		locale: string;
		to: string;
		pending: { from: string; to: string } | null;
		t: (key: string, params?: Record<string, string | number>) => string;
		onsent: () => void;
	};
	let { token, from, to, pending, locale, t, onsent }: Props = $props();

	let newFrom = $state('');
	let newTo = $state('');
	let picking = $state(false);
	let note = $state('');
	let busy = $state(false);
	let error = $state('');
	// The request just sent, shown as waiting at once, before the page has loaded it back.
	let sent = $state<{ from: string; to: string } | null>(null);
	const waiting = $derived(pending ?? sent);
	$effect(() => {
		newFrom ||= from;
		newTo ||= to;
	});

	async function send(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			await api.post(`/api/manage/${token}/change-request`, { from: newFrom, to: newTo, note });
			sent = { from: newFrom, to: newTo };
			onsent();
		} catch (e) {
			error = e instanceof ApiError ? errorText(t, e.code) : t('guest.error.generic');
		}
		busy = false;
	}
</script>

<section class="stack" aria-label={t('manage.dates.title')}>
	{#if waiting}
		<p role="status">{t('manage.dates.waiting', { from: guestDay(waiting.from, locale), to: guestDay(waiting.to, locale) })}</p>
	{:else}
		<form class="stack" onsubmit={send}>
			<p class="muted">{t('manage.dates.intro')}</p>
			<div class="row">
				<Button type="button" variant="secondary" onclick={() => (picking = true)}>{t('manage.dates.from')}: <bdi>{newFrom ? guestDay(newFrom, locale) : ""}</bdi></Button>
				<Button type="button" variant="secondary" onclick={() => (picking = true)}>{t('manage.dates.to')}: <bdi>{newTo ? guestDay(newTo, locale) : ""}</bdi></Button>
			</div>
			<label class="area"><span>{t('manage.dates.note')}</span><textarea rows="2" maxlength="1000" bind:value={note}></textarea></label>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div><Button type="submit" disabled={busy || !newFrom || !newTo}>{t('manage.dates.send')}</Button></div>
		</form>
		<DateSheet bind:open={picking} from={newFrom} to={newTo} {locale} {t} onchange={(f, e) => ([newFrom, newTo] = [f, e])} />
	{/if}
</section>

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
		font: var(--font-body);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.error {
		color: var(--color-status-danger-fg);
	}
	.area {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	textarea {
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
	}
	textarea:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
</style>
