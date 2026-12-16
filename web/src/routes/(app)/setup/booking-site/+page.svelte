<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { locales } from '#lib/guest/locale.ts';

	type Kind = { kind: string; enabled: boolean; holdHours: string; bankDetails: string; depositPercent: string; available: boolean };

	let kinds = $state<Kind[]>([]);
	let message = $state('');
	let slug = $state('');
	let loaded = $state(false);
	let saved = $state('');

	type Photo = { id: string; caption: string; cover: boolean };
	type Site = { slug: string; theme?: string; texts: Record<string, unknown>; auto: Record<string, string[]>; photos: Photo[] };
	type Legal = { name: string; taxCode: string; address: string; vatPercent: number; phone: string; email: string };
	let site = $state<Site>({ slug: '', texts: {}, auto: {}, photos: [] });
	let legal = $state<Legal>({ name: '', taxCode: '', address: '', vatPercent: 0, phone: '', email: '' });
	let panel = $state<'' | 'legal' | 'footer' | 'cover'>('');
	let open = $state(false);
	let form = $state({ name: '', taxCode: '', address: '', phone: '', email: '' });
	let busy = $state(false);
	const drafts = $derived(locales.filter((l) => (site.auto[l.code] ?? []).length > 0));
	const cover = $derived(site.photos.find((p) => p.cover));

	function show(which: 'legal' | 'footer' | 'cover') {
		form = { name: legal.name, taxCode: legal.taxCode, address: legal.address, phone: legal.phone, email: legal.email };
		panel = which;
		open = true;
	}

	async function savePanel(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		message = '';
		try {
			if (panel === 'legal') {
				await api.put('/api/invoice-settings', { legalName: form.name.trim(), taxCode: form.taxCode.trim(), address: form.address.trim(), vatPercent: legal.vatPercent });
				legal = { ...legal, name: form.name.trim(), taxCode: form.taxCode.trim(), address: form.address.trim() };
			} else {
				await api.put('/api/public-contact', { phone: form.phone.trim(), email: form.email.trim() });
				legal = { ...legal, phone: form.phone.trim(), email: form.email.trim() };
			}
			open = false;
			toasts.show(t('site.panelSaved'));
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function chooseCover(p: Photo) {
		try {
			await api.put(`/api/site/photos/${p.id}/cover`);
			site.photos = site.photos.map((x) => ({ ...x, cover: x.id === p.id }));
			open = false;
			toasts.show(t('site.panelSaved'));
		} catch (e) {
			message = errorText(e);
		}
	}

	async function load() {
		try {
			message = '';
			kinds = (await api.get<(Omit<Kind, 'holdHours' | 'depositPercent'> & { holdHours: number; depositPercent: number })[]>('/api/payment-types')).map((k) => ({ ...k, holdHours: String(k.holdHours), depositPercent: String(k.depositPercent ?? 0) }));
			site = await api.get<Site>('/api/site');
			slug = site.slug;
			legal = (await api.get<{ legal: Legal }>(`/api/public/${slug}`)).legal;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function save(k: Kind) {
		message = '';
		saved = '';
		try {
			await api.put(`/api/payment-types/${k.kind}`, { enabled: k.enabled, holdHours: +k.holdHours || 0, bankDetails: k.bankDetails, depositPercent: +k.depositPercent || 0 });
			saved = k.kind;
		} catch (e) {
			message = errorText(e);
			await load();
		}
	}
</script>

<svelte:head><title>{t('site.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('site.title')} note={t('site.note')}>
{#snippet primary()}{#if slug}<Button variant="secondary" href={`/book/${slug}`}>{t('siteContent.preview')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('site.title')} onretry={load} rows={3} shape="cards" />

{#if loaded}
<section class="card">
<h2>{t('site.guestsSee')}</h2>
<p class="muted">{t('site.guestsSeeNote')}</p>
<ul class="facts">
<li>
<div><strong>{t('theme.line', { name: t(`theme.name.${site.theme}`) })}</strong></div>
<Button variant="secondary" href="/setup/branding">{t('theme.change')}</Button>
</li>
<li>
<div><strong>{t('site.cover')}</strong><span class="muted">{cover ? cover.caption || t('site.coverChosen') : t(site.photos.length ? 'site.coverNone' : 'site.coverNeedsPhoto')}</span></div>
<Button variant="secondary" disabled={!site.photos.length} onclick={() => show('cover')}>{t('site.coverEdit')}</Button></li>
<li>
<div><strong>{t('site.legal')}</strong><span class="muted">{legal.name ? `${legal.name} · ${legal.taxCode}` : t('site.legalNone')}</span></div>
<Button variant="secondary" onclick={() => show('legal')}>{t('site.legalEdit')}</Button>
</li>
<li>
<div><strong>{t('site.footer')}</strong><span class="muted" dir="ltr">{[legal.phone, legal.email].filter(Boolean).join(' · ') || t('site.footerNone')}</span></div>
<Button variant="secondary" onclick={() => show('footer')}>{t('site.footerEdit')}</Button>
</li>
</ul>
{#if drafts.length}
<p class="notice" role="note">{t('site.drafts', { languages: drafts.map((l) => l.name).join(', ') })} <Button variant="quiet" href="/setup/site-content">{t('site.draftsCheck')}</Button></p>
{/if}
</section>
{/if}

<ul class="types">
	{#each kinds as k (k.kind)}
		<li class="type">
			<h2>{t(`site.kind.${k.kind}`)}</h2>
			<p class="muted">{t(`site.kind.${k.kind}Note`)}</p>
			<Checkbox label={t('site.offer')} bind:checked={k.enabled} disabled={!k.available && !k.enabled} describedby={k.available ? undefined : `off-${k.kind}`} />
			{#if !k.available}<p class="muted" id="off-{k.kind}">{t('site.cardOff')}</p>{/if}
			{#if k.kind === 'bank_transfer'}
				<Field label={t('site.holdHours')} inputmode="numeric" unit={t('unit.hours')} bind:value={k.holdHours} />
				<Field label={t('site.bankDetails')} bind:value={k.bankDetails} rows={4} maxlength={1000} />
				<Field label={t('site.depositPercent')} inputmode="numeric" unit={t('unit.percent')} bind:value={k.depositPercent} />
			{/if}
			<div class="row">
				<Button onclick={() => save(k)}>{t('common.save')}</Button>
				{#if saved === k.kind}<span role="status" class="muted">{t('site.saved')}</span>{/if}
			</div>
		</li>
	{/each}
</ul>

<SidePanel title={panel === 'legal' ? t('site.legalTitle') : panel === 'footer' ? t('site.footerTitle') : t('site.coverTitle')} bind:open>
{#if panel === 'cover'}
<p class="muted">{t('site.coverHelp')}</p>
			<p><a href="/setup/site-content">{t('site.coverAdd')}</a></p>
<ul class="photos">
{#each site.photos as p (p.id)}
<li><button type="button" class="photo" aria-pressed={p.cover} onclick={() => chooseCover(p)}>
<img src={`/api/public/${slug}/photos/${p.id}`} alt="" loading="lazy" />
<span>{p.caption || t('site.noCaption')}</span>
</button></li>
{/each}
</ul>
{:else}
<form id="site-form" class="stack" onsubmit={savePanel}>
{#if panel === 'legal'}
<p class="muted">{t('site.legalHelp')}</p>
<Field label={t('site.legalName')} bind:value={form.name} />
<Field label={t('site.taxCode')} bind:value={form.taxCode} />
<Field label={t('site.address')} bind:value={form.address} />
{:else}
<p class="muted">{t('site.footerHelp')}</p>
<Field label={t('site.phone')} type="tel" bind:value={form.phone} />
<Field label={t('site.email')} type="email" bind:value={form.email} />
{/if}
</form>
{/if}
{#snippet actions()}{#if panel !== 'cover'}<Button type="submit" form="site-form" disabled={busy}>{t('common.save')}</Button>{/if}{/snippet}
</SidePanel>

<style>
	.card { display: flex; flex-direction: column; gap: var(--gap-related); max-inline-size: var(--page-width); margin-block-end: var(--gap-related); padding: var(--space-4); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); font: var(--font-body); }
	.facts, .photos { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
	.facts li { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--gap-related); }
	.facts li > :global(:last-child) { min-inline-size: var(--field-min); margin-inline-start: auto; }
	.facts li div { display: flex; flex-direction: column; min-inline-size: 0; overflow-wrap: anywhere; }
	.stack { display: flex; flex-direction: column; gap: var(--gap-related); }
	.photo { display: grid; grid-template-columns: 1fr 2fr; align-items: center; gap: var(--gap-related); inline-size: 100%; padding: var(--space-2); text-align: start; border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font: var(--font-body); cursor: pointer; }
	.photo[aria-pressed='true'] { border-color: var(--color-ink); box-shadow: 0 0 0 var(--border-width) var(--color-ink); }
	.photo img { display: block; inline-size: 100%; aspect-ratio: 3 / 2; object-fit: cover; border-radius: var(--radius-md); }
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.types {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--card-min), 1fr));
		gap: var(--gap-related);
	}
	.type {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.row {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
</style>
