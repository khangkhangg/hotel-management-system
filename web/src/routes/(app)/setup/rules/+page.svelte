<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t, locale } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { formatWhen } from '#lib/format.ts';

	type Ask = { id: string; note: string; status: 'open' | 'done' | 'declined'; askedBy: string; createdAt: string };
	const isOwner = $derived(session.effectiveRole === 'owner');
	let asks = $state<Ask[]>([]);
	let askOpen = $state(false);
	let note = $state('');
	let shown = $state<Ask | null>(null);
	let shownOpen = $state(false);
	const tone = { open: 'info', done: 'success', declined: 'neutral' } as const;

	const loadAsks = () => api.get<Ask[]>('/api/rules/requests').then((r) => (asks = r)).catch((e) => (message = errorText(e)));

	async function sendAsk(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		try {
			await api.post('/api/rules/requests', { note: note.trim() });
			note = '';
			askOpen = false;
			toasts.show(t('rules.askSent'));
			await loadAsks();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function answer(status: 'done' | 'declined') {
		busy = true;
		try {
			await api.put(`/api/rules/requests/${shown!.id}`, { status });
			shownOpen = false;
			toasts.show(t(status === 'done' ? 'rules.askMarkedDone' : 'rules.askMarkedDeclined'));
			await loadAsks();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	type Pack = { country: string; verified: boolean };

	let packs = $state<Pack[]>([]);
	let country = $state('');
	let vat = $state('');
	let region = $state('');
	let savedRegion = '';
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);

	const name = (c: string) => new Intl.DisplayNames([locale], { type: 'region' }).of(c) ?? c;
	const verified = $derived(packs.find((p) => p.country === country)?.verified ?? false);
	const vatNumber = $derived(/^\d{1,3}$/.test(vat.trim()) && Number(vat) <= 100 ? Number(vat) : null);
	const options = $derived([
		...(country === '' ? [{ id: '', label: t('rules.choose') }] : []),
		...packs
			.filter((p, i, all) => all.findIndex((q) => name(q.country) === name(p.country)) === i)
				.map((p) => ({ id: p.country, label: name(p.country) }))
			.sort((a, b) => a.label.localeCompare(b.label, 'en'))
	]);

	function load() {
		message = '';
		api
			.get<{ country: string; vatPercent: number; region?: string; packs: Pack[] }>('/api/rules')
			.then((r) => ((packs = r.packs), (country = r.country), (vat = String(r.vatPercent)), (region = savedRegion = r.region ?? ''), (loaded = true)))
			.then(loadAsks)
			.catch((e) => (message = errorText(e)));
	}
	$effect(load);

	async function save(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		try {
			await api.put('/api/rules', { country, vatPercent: vatNumber, ...(region !== savedRegion && { region }) });
			savedRegion = region;
			toasts.show(t('rules.saved'));
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('rules.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('rules.title')} note={t('rules.note')} />

<LoadState {loaded} {message} what={t('rules.title')} onretry={load} />

{#if loaded}
	<Section title={t('rules.countrySection')}>
		{#if country !== '' && !verified}<p class="muted" role="status">{t('rules.unverified', { name: name(country) })}</p>{/if}
		{#if !isOwner}
<div class="stack">
<p class="muted">{t('rules.readOnly')}</p>
<p><strong>{country ? name(country) : t('rules.notSet')}</strong>{#if country} · {t('rules.vatShown', { percent: vat })}{/if}</p>
<div><Button onclick={() => (askOpen = true)}>{t('rules.ask')}</Button></div>
</div>
{:else}
<form class="stack" onsubmit={save}>
			<Select label={t('rules.country')} {options} bind:value={country} />
			<div class="short"><Field label={t('rules.region')} bind:value={region} /></div>
			<div class="short"><Field label={t('rules.vat')} inputmode="numeric" unit={t('unit.percent')} bind:value={vat} error={vatNumber === null ? t('rules.vatBad') : undefined} /></div>
			<div class="save"><Button type="submit" reason={country === '' ? t('rules.choose') : undefined} disabled={busy || country === '' || vatNumber === null}>{t('rules.save')}</Button></div>
		</form>
{/if}
	</Section>
{#if asks.length}
	<Section title={t('rules.asksSection')}>
{#if asks.length}
<ul class="asks">
{#each asks as a (a.id)}
<li><button type="button" class="ask" onclick={() => ((shown = a), (shownOpen = true))}>
<span class="note">{a.note}</span>
<span class="muted">{a.askedBy} · {formatWhen(a.createdAt, session.timeZone || undefined)}</span>
<StatusBadge tone={tone[a.status]}>{t(`rules.status.${a.status}`)}</StatusBadge>
</button></li>
{/each}
</ul>{/if}
</Section>
{/if}
<Section title={t('rules.checkoutSection')}>
		<p class="muted">{t('rules.checkoutText')}</p>
		<div><Button href="/setup/checkout-rules" variant="secondary">{t('checkoutRules.title')}</Button></div>
	</Section>
{/if}

<SidePanel title={t('rules.ask')} bind:open={askOpen} dirty={note.trim() !== ''}>
<form id="ask-form" class="stack" onsubmit={sendAsk}>
<label class="area"><span>{t('rules.askLabel')}</span><textarea rows="5" maxlength="500" bind:value={note}></textarea></label>
</form>
{#snippet actions()}<Button type="submit" form="ask-form" disabled={busy || note.trim() === ''}>{t('rules.askSend')}</Button>{/snippet}
</SidePanel>

{#if shown}
<SidePanel title={t('rules.askTitle', { name: shown.askedBy })} bind:open={shownOpen}>
<div class="stack">
<p>{shown.note}</p>
<p class="muted">{formatWhen(shown.createdAt, session.timeZone || undefined)}</p>
<div><StatusBadge tone={tone[shown.status]}>{t(`rules.status.${shown.status}`)}</StatusBadge></div>
</div>
{#snippet actions()}
{#if isOwner && shown!.status === 'open'}
<Button variant="quiet" disabled={busy} onclick={() => answer('declined')}>{t('rules.askDecline')}</Button>
<Button disabled={busy} onclick={() => answer('done')}>{t('rules.askDone')}</Button>
{/if}
{/snippet}
</SidePanel>
{/if}

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.short {
		max-inline-size: var(--field-min);
	}
	.asks { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-2); }
	.ask { display: grid; grid-template-columns: 1fr auto; gap: var(--space-1) var(--gap-related); inline-size: 100%; text-align: start; padding: var(--space-3); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font: var(--font-body); cursor: pointer; min-block-size: var(--control-height); }
	.ask .note { grid-column: 1 / -1; }
	.area { display: flex; flex-direction: column; gap: var(--space-1); font: var(--font-label); }
	textarea { padding: var(--space-2) var(--space-3); border: var(--border-width) solid var(--color-border-input); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font: var(--font-body); }
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	@media (width < 640px) {
		.save :global(.reasoned) {
			display: flex;
		}
		.save :global(.button) {
			inline-size: 100%;
		}
	}
</style>
