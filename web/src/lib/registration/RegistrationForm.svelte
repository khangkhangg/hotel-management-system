<script lang="ts">
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import RegistrationFields from './RegistrationFields.svelte';
	import { emptyRegistration, missingField, genericForm, registrationBody, type Registration, type RegistrationForm } from './registration.ts';

	// The Documents tab of the stay panel: the desk scans or types the passport details. The panel's footer button submits this form.
	type Props = { id: string; guestName: string; onsaved: () => void };
	let { id, guestName, onsaved }: Props = $props();

	let value = $state<Registration>(emptyRegistration());
	let status = $state('');
	let message = $state('');
	let form = $state<RegistrationForm>(genericForm);

	$effect(() => {
		api.get<RegistrationForm>('/api/registration/form').then((f) => (form = f), () => {});
	});

	$effect(() => {
		value = emptyRegistration(guestName);
		status = '';
		api.get<Registration & { status: string }>(`/api/reservations/${id}/registration`).then(
			(r) => { value = { ...emptyRegistration(), ...r }; status = r.status; },
			(e) => { if (!(e instanceof ApiError && e.status === 404)) message = errorText(e); }
		);
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		if (missingField(value, form)) { message = t(form.country ? 'reg.missingMarked' : 'registration.missing'); return; }
		try {
			await api.put(`/api/reservations/${id}/registration`, registrationBody(value));
			status = 'verified';
			toasts.show(t('registration.saved'));
			onsaved();
		} catch (e) { message = errorText(e); }
	}
</script>

<PanelSection title={t('registration.title')}>
	<p class="status">
		<StatusBadge tone={status === 'verified' ? 'success' : status ? 'warning' : 'neutral'}>{status ? t(`registration.status.${status}`) : t('registration.status.none')}</StatusBadge>
	</p>
	<form id="registration-form" onsubmit={save}>
		<RegistrationFields bind:value {form} {t} onerror={(m) => (message = m)} />
	</form>
	{#if message}<p class="error" role="alert">{message}</p>{/if}
</PanelSection>

<style>
	p { margin: 0; }
	.error { color: var(--color-status-danger-fg); font: var(--font-caption); }
</style>
