<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Pack = { country: string; verified: boolean };

	let packs = $state<Pack[]>([]);
	let country = $state('');
	let vat = $state('');
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);

	const name = (c: string) => new Intl.DisplayNames(['en'], { type: 'region' }).of(c) ?? c;
	const verified = $derived(packs.find((p) => p.country === country)?.verified ?? false);
	const vatNumber = $derived(/^\d{1,3}$/.test(vat.trim()) && Number(vat) <= 100 ? Number(vat) : null);
	const options = $derived([
		...(country === '' ? [{ id: '', label: t('rules.choose') }] : []),
		...packs.map((p) => ({ id: p.country, label: p.verified ? name(p.country) : t('rules.unchecked', { name: name(p.country) }) }))
	]);

	function load() {
		message = '';
		api
			.get<{ country: string; vatPercent: number; packs: Pack[] }>('/api/rules')
			.then((r) => ((packs = r.packs), (country = r.country), (vat = String(r.vatPercent)), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	$effect(load);

	async function save(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		try {
			await api.put('/api/rules', { country, vatPercent: vatNumber });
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
		<form class="stack" onsubmit={save}>
			<Select label={t('rules.country')} {options} bind:value={country} />
			{#if country !== '' && !verified}<p class="notice danger" role="alert">{t('rules.unverified', { name: name(country) })}</p>{/if}
			<div class="short"><Field label={t('rules.vat')} inputmode="numeric" bind:value={vat} error={vatNumber === null ? t('rules.vatBad') : undefined} /></div>
			<div><Button type="submit" disabled={busy || !verified || vatNumber === null}>{t('rules.save')}</Button></div>
		</form>
	</Section>
	<Section title={t('rules.checkoutSection')}>
		<p class="muted">{t('rules.checkoutText')}</p>
		<div><Button href="/setup/checkout-rules" variant="secondary">{t('checkoutRules.title')}</Button></div>
	</Section>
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
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
</style>
