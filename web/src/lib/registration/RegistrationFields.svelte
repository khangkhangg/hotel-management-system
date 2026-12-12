<script lang="ts">
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Select from '#lib/ui/Select.svelte';
	import DateField from './DateField.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import { genericForm, photoUrl, type Registration, type RegistrationForm } from './registration.ts';

	// The same fields for the desk and for the guest, so each passes its own words. The form says which fields the hotel's country asks for.
	type Props = { value: Registration; t: (key: string, params?: Record<string, string | number>) => string; onerror: (message: string) => void; form?: RegistrationForm; shared?: boolean; locale?: string; grouped?: boolean; invalid?: string[] };
	let { value = $bindable(), t, onerror, form = genericForm, shared = false, locale, grouped = false, invalid = [] }: Props = $props();

	const sexes = ['', 'female', 'male', 'other'].map((id) => ({ id, label: t(id ? `reg.sex.${id}` : 'reg.choose') }));
	const documents = $derived(form.documents.map((id) => ({ id, label: t(`reg.document.${id}`) })));
	const show = (key: string) => form.fields.includes(key) && !(shared && ['signedName', 'arrivalTime', 'requests'].includes(key));
	// A needed field carries a star; the note under the form says what it means.
	// With a locale the date is three selects in the guest's language; without one the browser's own date box.
	const year = new Date().getFullYear();
	const range = (key: string): [number, number] => (key === 'dateOfBirth' ? [year, year - 110] : key === 'entryDate' ? [year - 1, year + 1] : [year, year + 20]);
	const label = (key: string) => t(`reg.${key}`) + (form.required.includes(key) ? ' *' : '');

	const err = (key: string) => (invalid.includes(key) ? t('reg.fieldMissing') : undefined);

	async function pick(file: File) {
		const url = await photoUrl(file);
		if (url) value.documentPhoto = url;
		else onerror(t('reg.photoBad'));
	}
</script>

<div class="sections">
<svelte:element this={grouped ? 'fieldset' : 'div'} class="group">{#if grouped}<legend>{t('reg.group.you')}</legend>{/if}
<FormGrid>
	<div class="wide"><Field label={label('fullName')} error={err('fullName')} autocomplete={shared ? 'off' : 'name'} bind:value={value.fullName} /></div>
	{#if locale}<DateField label={label('dateOfBirth')} error={err('dateOfBirth')} {locale} {t} from={range('dateOfBirth')[0]} to={range('dateOfBirth')[1]} bind:value={value.dateOfBirth} />{:else}<Field autocomplete={shared ? 'off' : undefined} label={label('dateOfBirth')} error={err('dateOfBirth')} type="date" bind:value={value.dateOfBirth} />{/if}
	<Select label={label('sex')} error={err('sex')} options={sexes} bind:value={value.sex} />
	<Field autocomplete={shared ? 'off' : undefined} label={label('nationality')} error={err('nationality')} bind:value={value.nationality} />
</FormGrid>
</svelte:element>
<svelte:element this={grouped ? 'fieldset' : 'div'} class="group">{#if grouped}<legend>{t('reg.group.document')}</legend>{/if}
<FormGrid>
	<Select label={label('documentType')} error={err('documentType')} options={documents} bind:value={value.documentType} />
	<Field autocomplete={shared ? 'off' : undefined} label={label('documentNumber')} error={err('documentNumber')} bind:value={value.documentNumber} />
	{#if locale}<DateField label={label('documentExpiry')} error={err('documentExpiry')} {locale} {t} from={range('documentExpiry')[0]} to={range('documentExpiry')[1]} bind:value={value.documentExpiry} />{:else}<Field autocomplete={shared ? 'off' : undefined} label={label('documentExpiry')} error={err('documentExpiry')} type="date" bind:value={value.documentExpiry} />{/if}
	{#if show('visaType')}<Field autocomplete={shared ? 'off' : undefined} label={label('visaType')} error={err('visaType')} bind:value={value.visaType} />{/if}
	{#if show('visaExpiry')}{#if locale}<DateField label={label('visaExpiry')} error={err('visaExpiry')} {locale} {t} from={range('visaExpiry')[0]} to={range('visaExpiry')[1]} bind:value={value.visaExpiry} />{:else}<Field autocomplete={shared ? 'off' : undefined} label={label('visaExpiry')} error={err('visaExpiry')} type="date" bind:value={value.visaExpiry} />{/if}{/if}
	<div class="wide photo">
		<FileButton label={t('reg.photo')} accept="image/png,image/jpeg" capture={shared ? 'environment' : undefined} onfile={pick} />
		{#if value.documentPhoto}<small>{t('reg.photoKept')}</small>{/if}
	</div>
</FormGrid>
</svelte:element>
<svelte:element this={grouped ? 'fieldset' : 'div'} class="group">{#if grouped}<legend>{t('reg.group.stay')}</legend>{/if}
<FormGrid>
	{#if show('entryDate')}{#if locale}<DateField label={label('entryDate')} error={err('entryDate')} {locale} {t} from={range('entryDate')[0]} to={range('entryDate')[1]} bind:value={value.entryDate} />{:else}<Field autocomplete={shared ? 'off' : undefined} label={label('entryDate')} error={err('entryDate')} type="date" bind:value={value.entryDate} />{/if}{/if}
	{#if show('portOfEntry')}<Field autocomplete={shared ? 'off' : undefined} label={label('portOfEntry')} error={err('portOfEntry')} bind:value={value.portOfEntry} />{/if}
	{#if show('purposeOfStay')}<Field autocomplete={shared ? 'off' : undefined} label={label('purposeOfStay')} error={err('purposeOfStay')} bind:value={value.purposeOfStay} />{/if}
	{#if show('arrivalTime')}<Field autocomplete={shared ? 'off' : undefined} label={label('arrivalTime')} error={err('arrivalTime')} type="time" bind:value={value.arrivalTime} />{/if}
	{#if show('requests')}<div class="wide"><Field autocomplete={shared ? 'off' : undefined} label={label('requests')} error={err('requests')} bind:value={value.requests} /></div>{/if}
	{#if show('signedName')}<div class="wide"><Field autocomplete={shared ? 'off' : undefined} label={label('signedName')} error={err('signedName')} bind:value={value.signedName} /></div>{/if}
</FormGrid>
</svelte:element>
</div>
<p class="note">{t('reg.requiredNote')}</p>

<style>
	.sections {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.group {
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		padding: 0;
		margin-block-end: var(--space-2);
		font: var(--font-body-strong);
	}
	.photo {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	small,
	.note {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
</style>
