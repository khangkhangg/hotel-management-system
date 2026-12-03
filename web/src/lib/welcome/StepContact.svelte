<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';

	let c = $state({ address: '', phone: '', email: '', checkIn: '', checkOut: '', mapLink: '' });
	let loaded = $state(false);
	let message = $state('');

	function load() {
		message = '';
		api
			.get<typeof c>('/api/public-contact')
			.then((r) => ((c = { ...c, ...r }), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	export async function save(): Promise<void> {
		await api.put('/api/public-contact', { address: c.address, phone: c.phone, email: c.email, checkIn: c.checkIn, checkOut: c.checkOut, mapLink: c.mapLink });
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.contact')} onretry={load} />
{#if loaded}
	<FormGrid>
		<div class="wide"><Field label={t('welcome.contact.address')} autocomplete="street-address" bind:value={c.address} /></div>
		<Field label={t('welcome.contact.phone')} type="tel" autocomplete="tel" bind:value={c.phone} />
		<Field label={t('welcome.contact.email')} type="email" autocomplete="email" bind:value={c.email} />
		<Field label={t('welcome.contact.checkIn')} type="time" bind:value={c.checkIn} />
		<Field label={t('welcome.contact.checkOut')} type="time" bind:value={c.checkOut} />
		<div class="wide"><Field label={t('welcome.contact.map')} bind:value={c.mapLink} placeholder="10.7769, 106.7009" /></div>
	</FormGrid>
{/if}
