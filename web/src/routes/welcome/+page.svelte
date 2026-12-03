<script lang="ts">
	import { onMount, type Component } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import { nextStep, prevStep, startAt, stepIds, stepNumber, type Progress, type StepId } from '#lib/welcome/steps.ts';
	import StepBasics from '#lib/welcome/StepBasics.svelte';
	import StepContact from '#lib/welcome/StepContact.svelte';
	import StepContent from '#lib/welcome/StepContent.svelte';
	import StepGoLive from '#lib/welcome/StepGoLive.svelte';
	import StepPayments from '#lib/welcome/StepPayments.svelte';
	import StepPreview from '#lib/welcome/StepPreview.svelte';
	import StepPrices from '#lib/welcome/StepPrices.svelte';
	import StepRooms from '#lib/welcome/StepRooms.svelte';

	// One screen per step. Each step loads and saves through the same APIs as its full Setup screen.
	const screens: Record<StepId, Component<any>> = { basics: StepBasics, rooms: StepRooms, prices: StepPrices, payments: StepPayments, contact: StepContact, content: StepContent, preview: StepPreview, golive: StepGoLive };

	let progress = $state<Progress | null>(null);
	let step = $state<StepId>('basics');
	let cur = $state<any>(); // the step on screen; every step has save()
	let busy = $state(false);
	let message = $state('');
	let problem = $state('');
	const Screen = $derived(screens[step]);
	const last = $derived(step === stepIds[stepIds.length - 1]);

	async function load() {
		message = '';
		try {
			if (!session.current) await session.load();
			if (session.role !== 'owner') return void goto('/', { replaceState: true });
			progress = await api.get<Progress>('/api/onboarding');
			step = startAt(page.url.searchParams.get('step'), progress.step);
		} catch (e) {
			if ((e as { status?: number }).status === 401) return void goto('/sign-in');
			message = errorText(e);
		}
	}
	onMount(load);

	/** Saves where the owner is, then shows that step. The server keeps it, so the wizard resumes after a reload. */
	async function move(to: StepId, skipped: StepId[]) {
		await api.put('/api/onboarding', { step: to, skipped });
		step = to;
		if (progress) progress.skipped = skipped;
	}

	async function run(work: () => Promise<void>) {
		busy = true;
		problem = '';
		try {
			await work();
		} catch (e) {
			problem = e instanceof Error && !('status' in e) ? e.message : errorText(e);
		} finally {
			busy = false;
		}
	}

	const without = (id: StepId) => (progress?.skipped ?? []).filter((s) => s !== id);
	const goOn = () =>
		run(async () => {
			await cur?.save();
			if (last) {
				await api.put('/api/onboarding', { done: true });
				return void goto('/setup');
			}
			await move(nextStep(step), without(step));
		});
	const skip = () => run(() => move(nextStep(step), [...without(step), step]));
	const back = () => run(() => move(prevStep(step), progress?.skipped ?? []));
	const jump = (id: StepId) => run(() => move(id, progress?.skipped ?? []));
	const leave = () =>
		run(async () => {
			await api.put('/api/onboarding', { done: true });
			await goto('/setup');
		});
</script>

<svelte:head><title>{t('welcome.title')} · {t('app.name')}</title><meta name="robots" content="noindex,nofollow" /></svelte:head>

<main class="welcome">
	<header>
		<p class="brand">{t('app.name')}</p>
		<Button variant="quiet" onclick={leave} disabled={busy}>{t('welcome.leave')}</Button>
	</header>
	<LoadState loaded={!!progress} {message} what={t('welcome.title')} onretry={load} rows={4} />
	{#if progress}
		<section class="step">
			<p id="welcome-progress" class="muted">{t('welcome.progress', { n: stepNumber(step), total: stepIds.length })}</p>
			<div class="bar" role="progressbar" aria-labelledby="welcome-progress" aria-valuemin={0} aria-valuemax={stepIds.length} aria-valuenow={stepNumber(step)}>
				<span style:--share={stepNumber(step) / stepIds.length}></span>
			</div>
			<h1>{t(`welcome.step.${step}`)}</h1>
			<p class="muted">{t(`welcome.note.${step}`)}</p>
			{#key step}
				<Screen bind:this={cur} skipped={progress.skipped} goto={jump} />
			{/key}
			{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
			<div class="actions">
				{#if step !== stepIds[0]}<Button variant="quiet" onclick={back} disabled={busy}>{t('welcome.back')}</Button>{/if}
				{#if !last}<Button variant="secondary" onclick={skip} disabled={busy}>{t('welcome.skip')}</Button>{/if}
				<Button onclick={goOn} disabled={busy}>{last ? t('welcome.finish') : t('welcome.next')}</Button>
			</div>
		</section>
	{/if}
</main>

<style>
	.welcome {
		min-block-size: 100dvh;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--gap-section);
		padding: var(--space-6) var(--space-4);
		background: var(--color-page);
	}
	header,
	.step {
		inline-size: 100%;
		max-inline-size: var(--form-width);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.brand {
		margin: 0;
		font: var(--font-title);
		color: var(--color-text);
	}
	.step {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-6);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	h1 {
		margin: 0;
		font: var(--font-heading);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	.bar {
		block-size: var(--space-2);
		border-radius: var(--radius-full);
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.bar span {
		--share: 0; /* the page sets the real share inline */
		display: block;
		block-size: 100%;
		inline-size: calc(var(--share) * 100%);
		background: var(--color-status-success-dot);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--gap-related);
	}
</style>
