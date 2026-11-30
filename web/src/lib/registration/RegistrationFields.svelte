<script lang="ts">
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { genericForm, photoUrl, type Registration, type RegistrationForm } from './registration.ts';

	// The same fields for the desk and for the guest, so each passes its own words. The form says which fields the hotel's country asks for.
	type Props = { value: Registration; t: (key: string, params?: Record<string, string | number>) => string; onerror: (message: string) => void; form?: RegistrationForm };
	let { value = $bindable(), t, onerror, form = genericForm }: Props = $props();

	const sexes = ['', 'female', 'male', 'other'].map((id) => ({ id, label: t(id ? `reg.sex.${id}` : 'reg.choose') }));
	const documents = $derived(form.documents.map((id) => ({ id, label: t(`reg.document.${id}`) })));
	const show = (key: string) => form.fields.includes(key);
	// A needed field carries a star; the note under the form says what it means.
	const label = (key: string) => t(`reg.${key}`) + (form.required.includes(key) ? ' *' : '');

	async function pick(event: Event) {
		const file = (event.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		const url = await photoUrl(file);
		if (url) value.documentPhoto = url;
		else onerror(t('reg.photoBad'));
	}
</script>

<FormGrid>
	<div class="wide"><Field label={label('fullName')} autocomplete="name" bind:value={value.fullName} /></div>
	<Field label={label('dateOfBirth')} type="date" bind:value={value.dateOfBirth} />
	<Select label={label('sex')} options={sexes} bind:value={value.sex} />
	<Field label={label('nationality')} bind:value={value.nationality} />
	<Select label={label('documentType')} options={documents} bind:value={value.documentType} />
	<Field label={label('documentNumber')} bind:value={value.documentNumber} />
	<Field label={label('documentExpiry')} type="date" bind:value={value.documentExpiry} />
	{#if show('visaType')}<Field label={label('visaType')} bind:value={value.visaType} />{/if}
	{#if show('visaExpiry')}<Field label={label('visaExpiry')} type="date" bind:value={value.visaExpiry} />{/if}
	{#if show('entryDate')}<Field label={label('entryDate')} type="date" bind:value={value.entryDate} />{/if}
	{#if show('portOfEntry')}<Field label={label('portOfEntry')} bind:value={value.portOfEntry} />{/if}
	{#if show('purposeOfStay')}<Field label={label('purposeOfStay')} bind:value={value.purposeOfStay} />{/if}
	{#if show('arrivalTime')}<Field label={label('arrivalTime')} type="time" bind:value={value.arrivalTime} />{/if}
	{#if show('requests')}<div class="wide"><Field label={label('requests')} bind:value={value.requests} /></div>{/if}
	<div class="wide photo">
		<label for="reg-photo">{t('reg.photo')}</label>
		<input id="reg-photo" type="file" accept="image/png,image/jpeg" onchange={pick} />
		{#if value.documentPhoto}<small>{t('reg.photoKept')}</small>{/if}
	</div>
	{#if show('signedName')}<div class="wide"><Field label={label('signedName')} bind:value={value.signedName} /></div>{/if}
</FormGrid>
<p class="note">{t('reg.requiredNote')}</p>

<style>
	.photo {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	label {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	small,
	.note {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
</style>
