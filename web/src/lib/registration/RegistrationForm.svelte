<script lang="ts">
	import { untrack } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Select from '#lib/ui/Select.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import RegistrationFields from './RegistrationFields.svelte';
	import { emptyRegistration, missingField, genericForm, registrationBody, type Registration, type RegistrationForm } from './registration.ts';

	// The Documents tab of the stay panel: the desk scans or types the passport details. The panel's footer button submits this form.
	type Props = { id: string; guestName: string; onsaved: () => void };
	let { id, guestName, onsaved }: Props = $props();

	type Person = Registration & { id: string; status: string };

	let value = $state<Registration>(emptyRegistration());
	let people = $state<Person[]>([]);
	let selected = $state(''); // an empty id is a new person
	let message = $state('');
	let removing = $state(false);
	// The fields wait for the record, because the record replaces what is in them.
	let loaded = $state(false);
	let form = $state<RegistrationForm>(genericForm);
	const person = $derived(people.find((p) => p.id === selected));
	const status = $derived(person?.status ?? '');

	$effect(() => {
		api.get<RegistrationForm>('/api/registration/form').then((f) => (form = f), () => {});
	});

	function pick(next: string) {
		selected = next;
		message = '';
		const p = people.find((x) => x.id === next);
		// The booker's name only helps with the first person.
		value = p ? { ...emptyRegistration(), ...p } : emptyRegistration(people.length ? '' : guestName);
	}

	async function load(of: string, number = '') {
		const r = await api.get<{ people: Person[] }>(`/api/reservations/${of}/registration`);
		if (of !== id) return;
		people = r.people;
		loaded = true;
		pick((people.find((p) => p.documentNumber.toUpperCase() === number.trim().toUpperCase()) ?? people[0])?.id ?? '');
	}

	$effect(() => {
		const of = id;
		untrack(() => {
			people = [];
			loaded = false;
			pick('');
			load(of).catch((e) => (message = errorText(e)));
		});
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		if (missingField(value, form)) { message = t(form.country ? 'reg.missingMarked' : 'registration.missing'); return; }
		try {
			await api.put(`/api/reservations/${id}/registration`, { ...registrationBody(value), ...(selected && { id: selected }) });
			await load(id, value.documentNumber);
			toasts.show(t('registration.saved'));
			onsaved();
		} catch (e) { message = errorText(e); }
	}

	async function remove() {
		removing = false;
		try {
			await api.delete(`/api/reservations/${id}/registration?person=${selected}`);
			await load(id);
			toasts.show(t('registration.removed'));
			onsaved();
		} catch (e) { message = errorText(e); }
	}
</script>

<PanelSection title={t('registration.title')}>
	<p class="status">
		<StatusBadge tone={status === 'verified' ? 'success' : status ? 'warning' : 'neutral'}>{status ? t(`registration.status.${status}`) : t('registration.status.none')}</StatusBadge>
	</p>
	<LoadState {loaded} message={loaded ? '' : message} what={t('registration.title')} onretry={() => { message = ''; load(id).catch((e) => (message = errorText(e))); }} shape="form" />
	{#if loaded}
		{#if people.length}
			<Select label={t('registration.person')} options={[...people.map((p) => ({ id: p.id, label: p.fullName })), { id: '', label: t('registration.addPerson') }]} value={selected} onchange={pick} />
		{/if}
		<form id="registration-form" onsubmit={save}>
			<RegistrationFields bind:value {form} {t} onerror={(m) => (message = m)} />
		</form>
	{/if}
	{#if loaded && message}<p class="error" role="alert">{message}</p>{/if}
	{#if person}<div><Button variant="quiet" onclick={() => (removing = true)}>{t('registration.remove')}</Button></div>{/if}
</PanelSection>

<Dialog title={t('registration.removeTitle', { name: person?.fullName ?? '' })} bind:open={removing}>
	<p>{t('registration.removeBody')}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (removing = false)}>{t('common.cancel')}</Button>
		<Button onclick={remove}>{t('registration.remove')}</Button>
	{/snippet}
</Dialog>

<style>
	p { margin: 0; }
	.error { color: var(--color-status-danger-fg); font: var(--font-caption); }
</style>
