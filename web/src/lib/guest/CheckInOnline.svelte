<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { errorText } from './errors.ts';
	import RegistrationFields from '#lib/registration/RegistrationFields.svelte';
	import { emptyRegistration, genericForm, missingField, missingFields, registrationBody, type RegistrationForm } from '#lib/registration/registration.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';

	// The guest's own registration for the stay: the same fields the desk types, sent the day before arrival.
	type Props = { token: string; locale?: string; t: (key: string, params?: Record<string, string | number>) => string; name?: string };
	let { token, locale, t, name = '' }: Props = $props();

	let value = $state(untrack(() => emptyRegistration(name)));
	let status = $state('');
	let people = $state(0);
	let photoDays = $state<number>();
	let adding = $state(false);
	let open = $state(false);
	let busy = $state(false);
	let error = $state('');
	let form = $state<RegistrationForm>(genericForm);
	let tried = $state(false);
	// Marks follow the typing, so a field stops being red once it is filled.
	const invalid = $derived(tried ? missingFields(value, form) : []);

	const load = () => api.get<{ status: string; people: number; photoDays: number; form: RegistrationForm }>(`/api/manage/${token}/registration`)
		.then((r) => { status = r.status; people = r.people; photoDays = r.photoDays; form = r.form ?? genericForm; }, () => {});

	$effect(() => {
		load();
	});

	function addPerson() {
		value = emptyRegistration();
		error = '';
		adding = true;
		tried = false;
	}

	// The error shows beside Send, so the focus goes to the first required field that is still empty.
	const firstEmpty = () => [...document.querySelectorAll<HTMLInputElement | HTMLSelectElement>('#checkin-form input, #checkin-form select')].find((i) => !i.value && (i.closest('fieldset')?.querySelector('legend') ?? i.labels?.[0])?.textContent?.trim().endsWith('*'));

	async function send(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		tried = true;
		if (missingField(value, form)) { error = t(form.country ? 'reg.missingMarked' : 'manage.checkin.missing'); await tick(); firstEmpty()?.focus(); return; }
		busy = true;
		try {
			await api.put(`/api/manage/${token}/registration`, registrationBody(value));
			status = 'received';
			await load();
			open = false;
			adding = false;
		} catch (e) {
			error = e instanceof ApiError ? e.code === 'missing_field' ? t('reg.missingMarked') : errorText(t, e.code) : t('guest.error.generic');
		}
		busy = false;
	}
</script>

<button type="button" class="row" onclick={() => (open = true)}>
	<span class="text"><strong>{t('manage.checkin.title')}</strong><span class="muted">{t('manage.checkin.hint')}</span></span>
	{#if status}<StatusChip tone="info" text={t(`manage.checkin.state.${status}`)} />{:else}<span class="muted">{t('manage.checkin.state.none')}</span>{/if}
	<Icon name="right" />
</button>

<Dialog title={t('manage.checkin.title')} bind:open full closeLabel={t('guest.close')}>
	{#if open}
		<form id="checkin-form" class="stack" onsubmit={send}>
			<p class="muted">{t('manage.checkin.intro')}</p>
			{#if status === 'verified'}<p role="status">{t('manage.checkin.verified')}</p>{:else if status === 'received'}<p role="status">{t('manage.checkin.received')}</p>{/if}
			{#if people}<p>{t('manage.checkin.people', { count: people })}</p>{/if}
			{#if photoDays !== undefined}<p class="muted">{t('manage.checkin.photoDays', { days: photoDays })}</p>{/if}
			<RegistrationFields grouped bind:value {t} {form} {locale} {invalid} onerror={(m) => (error = m)} />
			{#if people && !adding}<Button variant="quiet" block onclick={addPerson}>{t('manage.checkin.add')}</Button>{/if}
			</form>
	{/if}
	{#snippet actions()}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
				<Button type="submit" form="checkin-form" block disabled={busy}>{t('manage.checkin.send')}</Button>
	{/snippet}
</Dialog>

<style>
	.row { display: flex; align-items: center; gap: var(--gap-group); inline-size: 100%; min-block-size: var(--control-height); padding: var(--space-3); background: none; border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); font: inherit; color: inherit; text-align: start; cursor: pointer; }
	.text { display: flex; flex-direction: column; flex: 1; }
	p { margin: 0; font: var(--font-body); }
	.stack { display: flex; flex-direction: column; gap: var(--space-4); max-inline-size: var(--manage-width); margin-inline: auto; }
	.muted { color: var(--color-text-muted); }
	.error { color: var(--color-status-danger-fg); }
</style>
