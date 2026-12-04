<script lang="ts">
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n.ts';
	import { detectDevice, stepCount, type Device } from '#lib/install/platform.ts';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';

	type Offer = Event & { prompt: () => Promise<unknown> };

	let device = $state<Device>('desktop');
	let installed = $state(false);
	let unsupported = $state(false);
	let offer = $state<Offer | null>(null);

	onMount(() => {
		device = detectDevice(navigator.userAgent, navigator.maxTouchPoints);
		installed = matchMedia('(display-mode: standalone)').matches || (navigator as { standalone?: boolean }).standalone === true;
		unsupported = !('serviceWorker' in navigator);
		const keep = (e: Event) => {
			e.preventDefault(); // keep the browser's own banner away; the button below opens it
			offer = e as Offer;
		};
		window.addEventListener('beforeinstallprompt', keep);
		return () => window.removeEventListener('beforeinstallprompt', keep);
	});

	const devices = $derived(['ios', 'android', 'desktop'].map((id) => ({ id, label: t(`install.${id}`) })));
	const numbers = $derived(Array.from({ length: stepCount[device] }, (_, i) => i + 1));
	const kiosk = $derived(device === 'ios' ? 'ios' : 'android');

	const install = async () => {
		await offer?.prompt();
		offer = null;
	};
</script>

<svelte:head><title>{t('install.title')} - {t('app.name')}</title></svelte:head>

<main class="install">
	<PageHeader title={t('install.title')} note={t('install.note')}>
		{#snippet secondary()}<Button variant="quiet" href="/">{t('install.back')}</Button>{/snippet}
	</PageHeader>

	{#if unsupported}
		<EmptyState title={t('install.unsupported.title')} text={t('install.unsupported.text')} />
	{:else if installed}
		<EmptyState title={t('install.done.title')} text={t('install.done.text')} />
	{:else}
		<Section title={t('install.device')}>
			<div role="group" aria-label={t('install.device')}>
				<Segmented options={devices} bind:value={device as string} />
			</div>
			<Card>
				{#if offer}
					<p class="lead"><Icon name="check" /> {t('install.ready')}</p>
					<Button icon="plus" onclick={install}>{t('install.button')}</Button>
				{/if}
				<ol>
					{#each numbers as n (n)}<li>{t(`install.steps.${device}.${n}`)}</li>{/each}
				</ol>
			</Card>
		</Section>

		<Section title={t('install.kiosk.title')} note={t('install.kiosk.note')}>
			<Card>
				<ol>
					{#each [1, 2, 3] as n (n)}<li>{t(`install.kiosk.${kiosk}.${n}`)}</li>{/each}
				</ol>
			</Card>
		</Section>
	{/if}
</main>

<style>
	.install {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		box-sizing: border-box;
		max-inline-size: calc(var(--form-width) * 2);
		margin-inline: auto;
		padding: var(--space-6) var(--space-4);
		background: var(--color-page);
		min-block-size: 100dvh;
	}
	ol {
		margin: 0;
		padding-inline-start: var(--space-6);
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		font: var(--font-body);
		overflow-wrap: anywhere;
	}
	.lead {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		margin: 0 0 var(--gap-related);
		color: var(--color-text-muted);
	}
</style>
