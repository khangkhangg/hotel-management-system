<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import Button from '#lib/ui/Button.svelte';

	type Props = { photos: { src: string; caption: string }[]; start: number; t: (key: string, p?: Record<string, string | number>) => string; onclose: () => void };
	let { photos, start, t, onclose }: Props = $props();
	// svelte-ignore state_referenced_locally
	let i = $state(start);
	const photo = $derived(photos[i]);
</script>

<Dialog title={t('guest.photos')} open wide {onclose}>
	<figure>
		<img src={photo.src} alt={photo.caption} />
		{#if photo.caption}<figcaption>{photo.caption}</figcaption>{/if}
	</figure>
	{#snippet actions()}
		<Button variant="secondary" disabled={i === 0} onclick={() => i--}>{t('guest.previous')}</Button>
		<span class="muted">{t('guest.photoOf', { n: i + 1, total: photos.length })}</span>
		<Button variant="secondary" disabled={i === photos.length - 1} onclick={() => i++}>{t('guest.nextPhoto')}</Button>
	{/snippet}
</Dialog>

<style>
	figure {
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	img {
		inline-size: 100%;
		max-block-size: 60vh;
		object-fit: contain;
	}
	span {
		align-self: center;
	}
</style>
