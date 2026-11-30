<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import RegistrationFields from '#lib/registration/RegistrationFields.svelte';
	import { emptyRegistration, genericForm, missingField, registrationBody, type RegistrationForm } from '#lib/registration/registration.ts';
	import Button from '#lib/ui/Button.svelte';

	// The guest's own registration for the stay: the same fields the desk types, sent the day before arrival.
	type Props = { token: string; t: (key: string, params?: Record<string, string | number>) => string };
	let { token, t }: Props = $props();

	let value = $state(emptyRegistration());
	let status = $state('');
	let busy = $state(false);
	let error = $state('');
	let form = $state<RegistrationForm>(genericForm);

	$effect(() => {
		api.get<{ status: string; form: RegistrationForm }>(`/api/manage/${token}/registration`).then((r) => { status = r.status; form = r.form ?? genericForm; }, () => {});
	});

	async function send(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		if (missingField(value, form)) { error = t(form.country ? 'reg.missingMarked' : 'manage.checkin.missing'); return; }
		busy = true;
		try {
			await api.put(`/api/manage/${token}/registration`, registrationBody(value));
			status = 'received';
		} catch (e) {
			error = e instanceof ApiError ? t(e.code === 'missing_field' ? 'reg.missingMarked' : `guest.error.${e.code}`) : t('guest.error.generic');
		}
		busy = false;
	}
</script>

<section class="stack" aria-label={t('manage.checkin.title')}>
	<h2>{t('manage.checkin.title')}</h2>
	{#if status === 'verified'}
		<p role="status">{t('manage.checkin.verified')}</p>
	{:else}
		{#if status === 'received'}<p role="status">{t('manage.checkin.received')}</p>{/if}
		<form class="stack" onsubmit={send}>
			<p class="muted">{t('manage.checkin.intro')}</p>
			<RegistrationFields bind:value {form} {t} onerror={(m) => (error = m)} />
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div><Button type="submit" disabled={busy}>{t('manage.checkin.send')}</Button></div>
		</form>
	{/if}
</section>

<style>
	h2 { margin: 0; font: var(--font-heading); }
	p { margin: 0; font: var(--font-body); }
	.stack { display: flex; flex-direction: column; gap: var(--space-4); }
	.muted { color: var(--color-text-muted); }
	.error { color: var(--color-status-danger-fg); }
</style>
