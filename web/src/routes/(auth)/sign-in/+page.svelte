<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { demoRoles, roleIcon, startDemo, type DemoRole } from '#lib/demo.ts';
	import { t, has, locale, locales, setLocale } from '#lib/i18n.ts';
	import { roleName } from '#lib/nav.ts';
	import { destination, pendingEmail, type NextStep } from '#lib/signin-steps.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Select from '#lib/ui/Select.svelte';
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
	let demoOpen = $state(false);
	const languages = locales.map((l) => ({ id: l.code, label: l.name }));
	const features = [
		{ icon: 'calendar', n: 1 },
		{ icon: 'bed', n: 2 },
		{ icon: 'tag', n: 3 },
		{ icon: 'globe', n: 4 }
	] as const;
	const board = ['101', '102', '103', '104'];
	let demoError = $state('');
	onMount(async () => (roles = await demoRoles()));

	async function tryRole(role: DemoRole['role']) {
		starting = true;
		demoError = '';
		try {
			await goto(await startDemo(role));
		} catch (e) {
			demoError = e instanceof ApiError && e.status === 429 && e.retryAfter ? t('signIn.demoSlowed', { minutes: Math.ceil(e.retryAfter / 60) }) : t('signIn.demoFailed');
		} finally {
			starting = false;
		}
	}
</script>

<svelte:head><title>{t('signIn.title')} · {t('app.name')}</title></svelte:head>

<div class="shell">
	<aside class="brand-panel">
		<p class="brand"><span class="mark"><Icon name="building" /></span> {t('app.name')}</p>
		<h2 class="promise">{t('signIn.brandLine')}</h2>
		<ul class="points">
			{#each features as f (f.n)}
				<li>
					<span class="tile"><Icon name={f.icon} /></span>
					<span>
						<strong>{t(`signIn.feat${f.n}Title`)}</strong>
						<span class="sub">{t(`signIn.feat${f.n}Text`)}</span>
					</span>
				</li>
			{/each}
		</ul>
		<div class="board" aria-hidden="true">
			<div class="days"><span></span><span class="today"></span><span></span><span></span><span></span><span></span><span></span></div>
			{#each board as room, i (room)}
				<div class="row">
					<span class="room">{room}</span>
					<span class="bar b{i + 1}"></span>
					<span class="bar c{i + 1}"></span>
				</div>
			{/each}
			<div class="phone">
				<span><Icon name="check" /><i></i></span>
				<span><Icon name="check" /><i></i></span>
				<span class="open"><Icon name="bed" /><i></i></span>
			</div>
		</div>
		<p class="more">{t('signIn.moreLine')}</p>
	</aside>

	<div class="paths">
		<div class="lang"><Select label={t('shell.language')} value={locale} options={languages} onchange={setLocale} /></div>
		<div class="column">
			<form class="stack" aria-label={t('signIn.heading')} onsubmit={submit}>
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

			{#if roles.length > 0}
				<div class="demo">
					<p class="hint">{t('signIn.demoHint')}</p>
					<Button variant="secondary" icon="users" onclick={() => (demoOpen = true)}>{t('signIn.demoTitle')}</Button>
				</div>
			{/if}
		</div>
	</div>
</div>

{#if roles.length > 0}
	<Dialog bind:open={demoOpen} title={t('signIn.demoTitle')} wide closeLabel={t('common.close')}>
		<p class="note">{t('signIn.demoNote')}</p>
		<p class="note">{t('shell.demoBanner')}</p>
		{#if starting}<p class="note" role="status">{t('signIn.demoStarting')}</p>{/if}
				{#if demoError}<p class="notice danger" role="alert">{demoError}</p>{/if}
		<ul class="roles">
			{#each roles as r (r.role)}
				<li class="role">
					<span class="mark"><Icon name={roleIcon(r.role)} /></span>
					<span class="name">{roleName(r.role)}</span>
					<span class="about">{has(`signIn.about.${r.role}`) ? t(`signIn.about.${r.role}`) : r.description}</span>
					<Button variant="secondary" disabled={starting} onclick={() => tryRole(r.role)}>{t('signIn.demoTry', { role: roleName(r.role) })}</Button>
				</li>
			{/each}
		</ul>
	</Dialog>
{/if}

<style>
	.shell {
		display: grid;
		grid-template-rows: auto 1fr;
		min-block-size: 100dvh;
		background: var(--color-surface);
	}
	.brand-panel {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		padding: var(--pad-page-compact);
		background: var(--brand-ink);
		color: var(--color-text-inverse);
	}
	.brand {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		margin: 0;
		font: var(--font-heading);
	}
	.mark {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-control);
		background: var(--brand);
		color: var(--color-action-text);
	}
	.promise {
		margin: 0;
		font: var(--font-title);
		color: var(--brand-tint);
	}
	.points,
	.board,
	.more {
		display: none;
	}
	.paths {
		display: flex;
		flex-direction: column;
		padding: var(--pad-page-compact);
		background: var(--color-surface);
	}
	.lang {
		align-self: flex-end;
		inline-size: calc(var(--form-width) / 2);
		max-inline-size: 100%;
	}
	.column {
		flex: 1;
		inline-size: 100%;
		max-inline-size: var(--form-width);
		margin-inline: auto;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: var(--gap-section);
		padding-block: var(--space-6);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.stack-tight {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.head h1 {
		margin: 0;
		font: var(--font-display);
		color: var(--color-text);
	}
	.note {
		margin: var(--gap-tight) 0 0;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.or {
		margin: 0;
		text-align: center;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.demo {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface-muted);
	}
	.hint {
		flex: 1;
		min-inline-size: var(--field-min);
		margin: 0;
		font: var(--font-body);
		color: var(--color-text-subtle);
	}
	.roles {
		display: grid;
		gap: var(--gap-group);
		margin: var(--gap-group) 0 0;
		padding: 0;
		list-style: none;
	}
	.role {
		display: grid;
		grid-template-columns: auto 1fr;
		align-items: center;
		gap: var(--gap-related) var(--gap-group);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.role .mark {
		grid-row: span 2;
		background: var(--color-action-wash);
		color: var(--color-action-ink);
	}
	.role .name {
		font: var(--font-body-strong);
		color: var(--color-text);
	}
	.role .about {
		grid-column: 2;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.role :global(.button) {
		grid-column: 1 / -1;
	}
	@media (min-width: 640px) {
		.brand-panel,
		.paths {
			padding: var(--pad-page);
		}
		.roles {
			gap: var(--gap-related);
		}
		.role {
			grid-template-columns: auto 1fr auto;
		}
		.role .mark {
			grid-row: span 2;
		}
		.role :global(.button) {
			grid-column: 3;
			grid-row: 1 / span 2;
		}
	}
	@media (min-width: 1024px) {
		.shell {
			grid-template-rows: none;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.brand-panel {
			justify-content: center;
			align-items: center;
			gap: var(--gap-section);
			padding: var(--space-8);
		}
		.brand-panel > * {
			inline-size: 100%;
			max-inline-size: calc(var(--form-width) * 1.25);
		}
		.brand {
			font: var(--font-display);
		}
		.promise {
			font: var(--font-display);
		}
		.points {
			display: grid;
			gap: var(--gap-group);
			margin: 0;
			padding: 0;
			list-style: none;
		}
		.points li {
			display: flex;
			align-items: flex-start;
			gap: var(--gap-group);
		}
		.tile {
			display: inline-flex;
			flex: none;
			align-items: center;
			justify-content: center;
			inline-size: var(--control-height);
			block-size: var(--control-height);
			border-radius: var(--radius-control);
			background: var(--brand-strong);
			color: var(--color-text-inverse);
		}
		.points strong {
			display: block;
			font: var(--font-body-strong);
		}
		.sub {
			font: var(--font-body);
			color: var(--brand-tint);
		}
		.board {
			position: relative;
			display: grid;
			gap: var(--gap-related);
			padding: var(--pad-card);
			border-radius: var(--radius-card);
			background: var(--color-surface);
			color: var(--color-text);
		}
		.days,
		.row {
			display: grid;
			grid-template-columns: var(--space-8) repeat(6, 1fr);
			align-items: center;
			gap: var(--gap-tight);
			min-block-size: var(--space-6);
		}
		.days {
			min-block-size: var(--gap-group);
		}
		.days span {
			block-size: var(--bar-height);
			border-radius: var(--radius-full);
			background: var(--color-border);
		}
		.days .today {
			grid-column: 3;
			background: var(--brand);
		}
		.room {
			font: var(--font-caption);
			color: var(--color-text-muted);
		}
		.bar {
			block-size: var(--space-6);
			border-radius: var(--radius-control);
			grid-row: 1;
		}
		.b1 { grid-column: 2 / span 3; background: var(--color-status-success-bg); border: var(--border-width) solid var(--color-status-success-border); }
		.b2 { grid-column: 3 / span 4; background: var(--color-status-info-bg); border: var(--border-width) solid var(--color-status-info-border); }
		.b3 { grid-column: 2 / span 2; background: var(--color-status-warning-bg); border: var(--border-width) solid var(--color-status-warning-border); }
		.b4 { grid-column: 4 / span 3; background: var(--color-status-success-bg); border: var(--border-width) solid var(--color-status-success-border); }
		.c1 { grid-column: 6 / span 1; background: var(--color-status-neutral-bg); }
		.c2 { display: none; }
		.c3 { grid-column: 4 / span 3; background: var(--color-status-info-bg); border: var(--border-width) solid var(--color-status-info-border); }
		.c4 { display: none; }
		.phone {
			position: absolute;
			inset-block-end: calc(var(--space-6) * -1);
			inset-inline-end: calc(var(--space-6) * -1);
			display: grid;
			gap: var(--gap-related);
			inline-size: calc(var(--form-width) / 2);
			padding: var(--pad-card);
			border: var(--border-width) solid var(--color-border);
			border-radius: var(--radius-card);
			background: var(--color-surface);
			box-shadow: var(--shadow-float);
			color: var(--color-status-success-fg);
		}
		.phone span {
			display: flex;
			align-items: center;
			gap: var(--gap-related);
		}
		.phone i {
			flex: 1;
			block-size: var(--bar-height);
			border-radius: var(--radius-full);
			background: var(--color-border);
		}
		.phone .open {
			color: var(--color-status-warning-fg);
		}
		.more {
			display: block;
			margin: var(--gap-group) 0 0;
			font: var(--font-body);
			color: var(--brand-tint);
		}
	}
</style>
