<script lang="ts">
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { photoUrl, type Registration } from './registration.ts';

	// The same fields for the desk and for the guest, so each passes its own words.
	type Props = { value: Registration; t: (key: string, params?: Record<string, string | number>) => string; onerror: (message: string) => void };
	let { value = $bindable(), t, onerror }: Props = $props();

	const sexes = ['', 'female', 'male', 'other'].map((id) => ({ id, label: t(id ? `reg.sex.${id}` : 'reg.choose') }));
	const documents = ['passport', 'id_card', 'other'].map((id) => ({ id, label: t(`reg.document.${id}`) }));

	async function pick(event: Event) {
		const file = (event.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		const url = await photoUrl(file);
		if (url) value.documentPhoto = url;
		else onerror(t('reg.photoBad'));
	}
</script>

<FormGrid>
	<div class="wide"><Field label={t('reg.fullName')} autocomplete="name" bind:value={value.fullName} /></div>
	<Field label={t('reg.dateOfBirth')} type="date" bind:value={value.dateOfBirth} />
	<Select label={t('reg.sex')} options={sexes} bind:value={value.sex} />
	<Field label={t('reg.nationality')} bind:value={value.nationality} />
	<Select label={t('reg.documentType')} options={documents} bind:value={value.documentType} />
	<Field label={t('reg.documentNumber')} bind:value={value.documentNumber} />
	<Field label={t('reg.documentExpiry')} type="date" bind:value={value.documentExpiry} />
	<Field label={t('reg.visaType')} bind:value={value.visaType} />
	<Field label={t('reg.visaExpiry')} type="date" bind:value={value.visaExpiry} />
	<Field label={t('reg.entryDate')} type="date" bind:value={value.entryDate} />
	<Field label={t('reg.portOfEntry')} bind:value={value.portOfEntry} />
	<Field label={t('reg.purposeOfStay')} bind:value={value.purposeOfStay} />
	<Field label={t('reg.arrivalTime')} type="time" bind:value={value.arrivalTime} />
	<div class="wide"><Field label={t('reg.requests')} bind:value={value.requests} /></div>
	<div class="wide photo">
		<label for="reg-photo">{t('reg.photo')}</label>
		<input id="reg-photo" type="file" accept="image/png,image/jpeg" onchange={pick} />
		{#if value.documentPhoto}<small>{t('reg.photoKept')}</small>{/if}
	</div>
	<div class="wide"><Field label={t('reg.signedName')} bind:value={value.signedName} /></div>
</FormGrid>

<style>
	.photo { display: flex; flex-direction: column; gap: var(--gap-tight); }
	label { font: var(--font-label); color: var(--color-text-subtle); }
	small { font: var(--font-caption); color: var(--color-text-muted); }
</style>
