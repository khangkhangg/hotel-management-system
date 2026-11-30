<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { maskEmail } from '#lib/signin-steps.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';

	const currencies = ['USD', 'VND', 'EUR', 'GBP', 'JPY', 'THB', 'SGD', 'AUD'].map((id) => ({ id, label: id }));
	const zones = ['UTC', ...Intl.supportedValuesOf('timeZone').filter((z) => z !== 'UTC')].map((id) => ({ id, label: id }));
	let hotel = $state('');
	let email = $state('');
	let timeZone = $state('UTC');
	let currency = $state('USD');
	let message = $state('');
	let busy = $state(false);
	let sentTo = $state('');

	// The browser knows where the person is, which is almost always where the hotel is.
	onMount(() => (timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'));

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		message = '';
		try {
			await api.post('/api/sign-up', { hotel, email, timeZone, currency });
			sentTo = email;
		} catch (e) {
			message = errorText(e); // everything typed stays, so it can be fixed
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('signUp.title')} · {t('app.name')}</title></svelte:head>

{#if sentTo}
	<PageHeader title={t('signUp.sent')} note={t('signUp.sentNote', { email: maskEmail(sentTo) })} />
	<Button variant="quiet" block href="/sign-in">{t('back.toSignIn')}</Button>
{:else}
	<PageHeader title={t('signUp.title')} note={t('signUp.note')} />
	<form class="stack" onsubmit={submit}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<Field label={t('signUp.hotel')} autocomplete="organization" bind:value={hotel} />
		<Field label={t('signUp.email')} type="email" autocomplete="email" bind:value={email} />
		<Select label={t('signUp.timeZone')} options={zones} bind:value={timeZone} />
		<Select label={t('signUp.currency')} options={currencies} bind:value={currency} />
		<Button type="submit" block disabled={busy}>{t('signUp.button')}</Button>
	</form>
	<Button variant="quiet" block href="/sign-in">{t('back.toSignIn')}</Button>
{/if}
