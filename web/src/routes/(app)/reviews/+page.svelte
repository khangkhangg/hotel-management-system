<script lang="ts">
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import FileButton from '#lib/ui/FileButton.svelte';
	import Card from '#lib/ui/Card.svelte';
	import ClampText from '#lib/ui/ClampText.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { readBookingCsv, type ImportRow } from '#lib/reviews/import.ts';
	import { privateDetail } from '#lib/reviews/reply.ts';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Review = { id: string; rating: number; comment: string; name: string; reply: string; createdAt: string; status: string; source: string; reportedReason: string; replyState: string };

	let reviews = $state<Review[]>([]);
	let replies = $state<Record<string, string>>({});
	let loaded = $state(false);
	let message = $state('');
	let ok = $state('');
	let composing = $state<Record<string, boolean>>({}); // a phone opens the reply box from a button
	let busy = $state(false);
	let noAccess = $state(false);
	let reporting = $state<Review | null>(null);
	let reason = $state('abuse');
	const reasons = ['abuse', 'private_data', 'not_about_stay'];

	async function load() {
		try {
			message = '';
			reviews = await api.get<Review[]>('/api/reviews');
			replies = Object.fromEntries(reviews.map((r) => [r.id, r.reply]));
			loaded = true;
		} catch (e) {
			noAccess = e instanceof ApiError && e.status === 403;
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>) {
		message = ok = '';
		busy = true;
		try {
			await f();
			await load();
			ok = t('reviews.saved');
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const toggle = (r: Review) => run(() => api.post(`/api/reviews/${r.id}/${r.status === 'published' ? 'hide' : 'show'}`));
	const bad = (r: Review) => privateDetail(replies[r.id] ?? '');
	const report = (r: Review) =>
		run(async () => {
			await api.post(`/api/reviews/${r.id}/report`, { reason });
			reporting = null;
		});
	// Import: the file is read in the browser, so the manager sees how many lines will go before sending them.
	let importing = $state(false);
	let file = $state<{ rows: ImportRow[]; bad: number } | null>(null);
	let result = $state<{ imported: number; skipped: { reference: string; reason: string }[] } | null>(null);
	async function pickFile(f: File) {
		result = null;
		file = readBookingCsv(await f.text());
	}
	const importFile = () =>
		run(async () => {
			result = await api.post('/api/reviews/import', { reviews: file?.rows });
		});

	const reply = (r: Review) => run(() => api.post(`/api/reviews/${r.id}/reply`, { text: replies[r.id] ?? '' }));
</script>

<svelte:head><title>{t('reviews.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('reviews.title')} note={t('reviews.note')} />
{#if noAccess}
	<EmptyState title={t('reviews.noAccessTitle')} text={t('reviews.noAccess')}>
		{#snippet action()}<Button href="/today" variant="secondary">{t('reviews.noAccessAction')}</Button>{/snippet}
	</EmptyState>
{:else if message && !loaded}
	<div role="alert">
	<EmptyState title={t('reviews.errorTitle')} text={t('reviews.errorText')}>
		{#snippet action()}<Button variant="secondary" onclick={load}>{t('common.retry')}</Button>{/snippet}
	</EmptyState>
	</div>
{:else}
	{#if !loaded}<SkeletonRows />{/if}
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}
	{#if message && loaded}<p class="notice danger" role="alert">{message}</p>{/if}

{#if loaded}
	<div class="row"><Button variant="secondary" onclick={() => ((importing = true), (file = null), (result = null))}>{t('reviews.import')}</Button></div>
	{#if reviews.length === 0}
		<EmptyState title={t('reviews.emptyTitle')} text={t('reviews.none')}>
			{#snippet action()}<Button href="/setup/automations" variant="secondary">{t('reviews.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<ul class="items">
			{#each reviews as r (r.id)}
				<li class:off={r.status === 'hidden'} class:composing={composing[r.id]}><Card><div class="card">
					<h2>{r.name} · {t('reviews.rating', { rating: r.rating })}{r.status === 'hidden' && !r.reportedReason ? ` · ${t('reviews.hidden')}` : ''}</h2>
				{#if r.reportedReason}<p class="muted" role="status">{t('reviews.reported')}</p>{/if}
					<p class="muted">{formatWhen(r.createdAt)}</p>
					{#if r.comment}<p><ClampText text={r.comment} /></p>{/if}
					{#if r.reply}<p class="said"><ClampText text={r.reply} /></p>{/if}<div class="editor"><Field label={t('reviews.replyLabel')} bind:value={replies[r.id]} rows={3} maxlength={1000} /></div>
					{#if r.source === 'booking_page' && r.status === 'published' && r.reply && replies[r.id] === r.reply}<p class="muted">{t('reviews.replyLive')}</p>{/if}
								{#if bad(r)}<p class="notice danger" role="alert">{t('reviews.blocked', { text: bad(r) })}</p>{/if}
			{#if r.replyState === 'sent'}<p class="muted" role="status">{t('reviews.sent', { source: t(`reviews.source.${r.source}`) })}. {t('reviews.sentNote', { source: t(`reviews.source.${r.source}`) })}</p>{/if}
			<div class="row">
				<span class="opener"><Button variant="secondary" onclick={() => (composing[r.id] = true)}>{t('today.reply')}</Button></span><span class="send"><Button variant="secondary" disabled={busy || !!bad(r)} onclick={() => reply(r)}>{t(r.source === 'booking_page' ? (r.reply ? 'reviews.update' : 'reviews.reply') : 'reviews.send')}</Button></span>
				{#if !r.reportedReason}
					<Button variant="quiet" disabled={busy} onclick={() => toggle(r)}>{r.status === 'published' ? t('reviews.hide') : t('reviews.show')}</Button>
					<Button variant="quiet" disabled={busy} onclick={() => ((reporting = r), (reason = 'abuse'))}>{t('reviews.report')}</Button>
				{/if}
			</div>
				</div></Card></li>
			{/each}
		</ul>
	{/if}
	{/if}
{/if}

<SidePanel title={t('reviews.import')} bind:open={importing}>
	<p class="muted">{t('reviews.importNote')}</p>
	<div class="area"><span>{t('reviews.importFile')}</span><FileButton label={t('reviews.importChoose')} accept=".csv,.txt,text/csv,text/plain" onfile={pickFile} /></div>
	{#if file}
		<p role="status">{file.rows.length ? t('reviews.importReady', { n: file.rows.length }) + (file.bad ? ' ' + t('reviews.importBad', { n: file.bad }) : '') : t('reviews.importNone')}</p>
	{/if}
	{#if result}
		<p role="status">{t('reviews.importDone', { n: result.imported })}</p>
		<ul class="plain">{#each result.skipped as s (s.reference)}<li>{s.reference}: {t(`reviews.import.${s.reason}`)}</li>{/each}</ul>
	{/if}
	{#snippet actions()}<Button disabled={busy || !file?.rows.length || !!result} onclick={importFile}>{t('reviews.importGo')}</Button>{/snippet}
</SidePanel>

<SidePanel title={t('reviews.reportTitle')} open={!!reporting} onclose={() => (reporting = null)}>
	{#if reporting}<p class="muted">{reporting.name} · {t('reviews.rating', { rating: reporting.rating })}</p>{/if}
	<Choice label={t('reviews.reportWhy')} options={reasons.map((id) => ({ id, label: t(`reviews.reason.${id}`) }))} value={reason} onchange={(id) => (reason = id)} />
	<p class="muted">{t('reviews.reportHint')}</p>
	{#snippet actions()}<Button disabled={busy} onclick={() => reporting && report(reporting)}>{t('reviews.reportConfirm')}</Button>{/snippet}
</SidePanel>

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.items {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	li {
		max-inline-size: var(--page-width);
	}
	.off h2 {
		color: var(--color-text-muted);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.area {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.plain {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.opener,
	.said {
		display: none;
	}
	@media (width < 640px) {
		li:not(.composing) .editor,
		li:not(.composing) .send {
			display: none;
		}
		li:not(.composing) .opener {
			display: contents;
		}
		li:not(.composing) .said {
			display: block;
		}
	}
</style>
