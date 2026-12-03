<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t, locale } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Pack = { country: string };
	const property = $derived(session.properties.find((p) => p.id === session.activeProperty));
	let packs = $state<Pack[]>([]);
	let name = $state('');
	let country = $state('');
	let vat = $state('');
	let loaded = $state(false);
	let message = $state('');

	const label = (c: string) => new Intl.DisplayNames([locale], { type: 'region' }).of(c) ?? c;
	const options = $derived([
		{ id: '', label: t('rules.choose') },
		...packs
			.map((p) => ({ id: p.country, label: label(p.country) }))
			.sort((a, b) => a.label.localeCompare(b.label, 'en'))
	]);

	function load() {
		message = '';
		api
			.get<{ country: string; vatPercent: number; packs: Pack[] }>('/api/rules')
			.then((r) => {
				name = property?.name ?? '';
				packs = r.packs;
				country = r.country;
				vat = r.country ? String(r.vatPercent) : ''; // tax is never pre-filled before the owner chose a country
				loaded = true;
			})
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	/** Saves the hotel name, country and tax. Throws with words the owner can read. */
	export async function save(): Promise<void> {
		const percent = /^\d{1,3}$/.test(vat.trim()) ? Number(vat) : null;
		if (!name.trim()) throw new Error(t('welcome.basics.needName'));
		if (!country) throw new Error(t('welcome.basics.needCountry'));
		if (percent === null || percent > 100) throw new Error(t('rules.vatBad'));
		if (name.trim() !== property?.name) await api.put('/api/site/name', { name: name.trim() });
		await api.put('/api/rules', { country, vatPercent: percent });
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.basics')} onretry={load} />
{#if loaded}
	<FormGrid>
		<Field label={t('welcome.basics.name')} bind:value={name} autocomplete="organization" />
		<Select label={t('rules.country')} {options} bind:value={country} />
		<Field label={t('rules.vat')} inputmode="numeric" bind:value={vat} unit="%" />
	</FormGrid>
	{#if property}<p class="muted">{t('welcome.basics.confirm', { zone: property.timeZone, currency: property.currency })}</p>{/if}
{/if}

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
