<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { demoRoles, roleIcon, startDemo, type DemoRole } from '#lib/demo.ts';
	import { t, has } from '#lib/i18n.ts';
	import { destination, pendingEmail, type NextStep } from '#lib/signin-steps.ts';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';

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

	let roles = $state<DemoRole[]>([]);
	let starting = $state(false);
	let demoError = $state('');
	onMount(async () => (roles = await demoRoles()));

	async function tryRole(role: DemoRole['role']) {
		starting = true;
		demoError = '';
		try {
			await goto(await startDemo(role));
		} catch {
			demoError = t('signIn.demoFailed');
		} finally {
			starting = false;
		}
	}
</script>

<svelte:head><title>{t('signIn.title')} · {t('app.name')}</title></svelte:head>

<div class="shell">
	<aside class="brand-panel">
		<p class="brand"><Icon name="building" /> {t('app.name')}</p>
		<p class="line">{t('signIn.brandLine')}</p>
		<ul class="points">
			<li><Icon name="calendar" /> {t('signIn.point1')}</li>
			<li><Icon name="users" /> {t('signIn.point2')}</li>
			<li><Icon name="tablet" /> {t('signIn.point3')}</li>
		</ul>
	</aside>

	<div class="paths" class:has-demo={roles.length > 0}>
		<Card label={t('signIn.heading')}>
			<form class="stack" onsubmit={submit}>
				<div class="head">
					<h1>{t('signIn.heading')}</h1>
					<p class="note">{t('signIn.headingNote')}</p>
				</div>
				{#if expired}<p class="notice" role="status">{t('signIn.expired')}</p>{/if}
				{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
				{#if offline}<Button variant="secondary" block onclick={() => submit(new SubmitEvent('submit'))}>{t('signIn.retry')}</Button>{/if}
				<Field label={t('signIn.email')} type="email" autocomplete="username" bind:value={email} />
				<Field label={t('signIn.password')} type="password" autocomplete="current-password" bind:value={password} reveal />
				<Button type="submit" block disabled={busy || wait > 0}>{t('signIn.button')}</Button>
				<div class="stack-tight">
					<p class="or">{t('signIn.or')}</p>
					<Button variant="secondary" block href="/api/sign-in/google/start">{t('signIn.google')}</Button>
					<Button variant="quiet" block href="/reset">{t('signIn.forgot')}</Button>
					<Button variant="quiet" block href="/sign-up">{t('signIn.start')}</Button>
				</div>
			</form>
		</Card>

		{#if roles.length > 0}
			<section class="demo" aria-labelledby="demo-title">
				<h2 id="demo-title">{t('signIn.demoTitle')}</h2>
				<p class="note">{t('signIn.demoNote')}</p>
				{#if demoError}<p class="notice danger" role="alert">{demoError}</p>{/if}
				<ul class="roles">
					{#each roles as r (r.role)}
						<li class="role">
							<span class="mark"><Icon name={roleIcon(r.role)} /></span>
							<span class="name">{r.label}</span>
							<span class="about">{r.description}</span>
							<Button variant="secondary" disabled={starting} onclick={() => tryRole(r.role)}>{t('signIn.demoTry', { role: r.label })}</Button>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	</div>
</div>

<style>
	.shell {
		display: grid;
		min-block-size: 100dvh;
	}
	.brand-panel {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		padding: var(--pad-page-compact);
		background: var(--color-surface-sunken);
		border-block-end: var(--border-width) solid var(--color-border);
		color: var(--color-text);
	}
	.brand {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		margin: 0;
		font: var(--font-title);
	}
	.line {
		margin: 0;
		font: var(--font-heading);
	}
	.points {
		display: none;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: 0;
		list-style: none;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.points li {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.paths {
		display: grid;
		align-content: start;
		gap: var(--gap-section);
		padding: var(--pad-page-compact);
		background: var(--color-page);
	}
	.head h1 {
		margin: 0;
		font: var(--font-heading);
		color: var(--color-text);
	}
	.note {
		margin: var(--gap-tight) 0 0;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.demo h2 {
		margin: 0;
		font: var(--font-heading);
		color: var(--color-text);
	}
	.roles {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(calc(var(--form-width) / 2), 1fr));
		gap: var(--gap-group);
		margin: var(--gap-group) 0 0;
		padding: 0;
		list-style: none;
	}
	.role {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-related);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.role .about {
		flex: 1;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.mark {
		display: inline-flex;
		padding: var(--gap-related);
		border-radius: var(--radius-control);
		background: var(--color-surface-sunken);
		color: var(--color-text);
	}
	.name {
		font: var(--font-body-strong);
		color: var(--color-text);
	}
	.or {
		margin: 0;
		text-align: center;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	@media (min-width: 640px) {
		.paths,
		.brand-panel {
			padding: var(--pad-page);
		}
	}
	@media (min-width: 1024px) {
		.shell {
			grid-template-columns: calc(var(--form-width) * 0.85) minmax(0, 1fr);
		}
		.brand-panel {
			padding: var(--space-8);
			border-block-end: 0;
			border-inline-end: var(--border-width) solid var(--color-border);
		}
		.points {
			display: flex;
		}
		.paths {
			padding: var(--space-8);
		}
		.paths.has-demo {
			grid-template-columns: minmax(0, var(--form-width)) minmax(0, 1fr);
			align-items: start;
		}
	}
</style>
