<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { t, has } from '#lib/i18n.ts';
	import { destination, pendingEmail, type NextStep } from '#lib/signin-steps.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	const fromGoogle = page.url.searchParams.get('error') ?? '';
	let email = $state('');
	let password = $state('');
	let message = $state(has(`error.${fromGoogle}`) ? t(`error.${fromGoogle}`) : '');
	let busy = $state(false);
	let offline = $state(false);
	let wait = $state(0);
	const expired = page.url.searchParams.has('expired');

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		message = '';
		offline = false;
		try {
			const step = await api.post<NextStep>('/api/sign-in', { email, password });
			pendingEmail.set(email);
			await goto(destination(step));
		} catch (e) {
			if (e instanceof TypeError || !navigator.onLine) {
				offline = true;
				message = t('signIn.offline');
				return;
			}
			if (e instanceof ApiError && e.status === 429 && e.retryAfter) {
				message = t('signIn.slowed', { seconds: e.retryAfter });
				wait = e.retryAfter;
				const timer = setInterval(() => {
					if (--wait <= 0) clearInterval(timer);
				}, 1000);
				return;
			}
			message = errorText(e); // the email stays in the field so it can be fixed
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('signIn.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('signIn.title')} note={t('signIn.note')} />

<form class="stack" onsubmit={submit}>
	{#if expired}<p class="notice" role="status">{t('signIn.expired')}</p>{/if}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if offline}<Button variant="secondary" block onclick={() => submit(new SubmitEvent('submit'))}>{t('signIn.retry')}</Button>{/if}
	<Field label={t('signIn.email')} type="email" autocomplete="username" bind:value={email} />
	<Field label={t('signIn.password')} type="password" autocomplete="current-password" bind:value={password} reveal />
	<Button type="submit" block disabled={busy || wait > 0}>{t('signIn.button')}</Button>
</form>

<div class="stack-tight">
	<p class="or">{t('signIn.or')}</p>
	<Button variant="secondary" block href="/api/sign-in/google/start">{t('signIn.google')}</Button>
	<Button variant="quiet" block href="/reset">{t('signIn.forgot')}</Button>
	<Button variant="quiet" block href="/sign-up">{t('signIn.start')}</Button>
</div>

<style>
	.or {
		margin: 0;
		text-align: center;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
