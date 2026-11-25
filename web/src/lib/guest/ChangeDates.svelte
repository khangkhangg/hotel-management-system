<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';

	type Props = {
		token: string;
		from: string;
		to: string;
		pending: { from: string; to: string } | null;
		t: (key: string, params?: Record<string, string | number>) => string;
		onsent: () => void;
	};
	let { token, from, to, pending, t, onsent }: Props = $props();

	let newFrom = $state('');
	let newTo = $state('');
	let note = $state('');
	let busy = $state(false);
	let error = $state('');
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
			onsent();
		} catch (e) {
			error = e instanceof ApiError ? t(`guest.error.${e.code}`) : t('guest.error.generic');
		}
		busy = false;
	}
</script>

<section class="stack" aria-label={t('manage.dates.title')}>
	<h2>{t('manage.dates.title')}</h2>
	{#if pending}
		<p role="status">{t('manage.dates.waiting', { from: pending.from, to: pending.to })}</p>
	{:else}
		<form class="stack" onsubmit={send}>
			<p class="muted">{t('manage.dates.intro')}</p>
			<div class="row">
				<Field label={t('manage.dates.from')} type="date" bind:value={newFrom} />
				<Field label={t('manage.dates.to')} type="date" bind:value={newTo} />
			</div>
			<label class="area"><span>{t('manage.dates.note')}</span><textarea rows="2" maxlength="1000" bind:value={note}></textarea></label>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div><Button type="submit" disabled={busy || !newFrom || !newTo}>{t('manage.dates.send')}</Button></div>
		</form>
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
