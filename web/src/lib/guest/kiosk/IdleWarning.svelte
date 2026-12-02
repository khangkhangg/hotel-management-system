<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { resetAfter } from './idle.ts';

	type Props = { t: (key: string, params?: Record<string, string | number>) => string; onmore: () => void; onnow: () => void };
	let { t, onmore, onnow }: Props = $props();
	let seconds = $state(resetAfter / 1000);
	let more = $state<HTMLElement>();

	$effect(() => {
		more?.querySelector('button')?.focus();
		const tick = setInterval(() => (seconds = Math.max(0, seconds - 1)), 1000);
		return () => clearInterval(tick);
	});
</script>

<div data-part="idle" role="alertdialog" aria-modal="true" aria-labelledby="k-idle-title" aria-describedby="k-idle-body">
	<h2 id="k-idle-title">{t('guest.kiosk.idle.title')}</h2>
	<p data-part="countdown"><bdi>{seconds}</bdi></p>
	<p id="k-idle-body">{t('guest.kiosk.idle.body', { seconds })}</p>
	<div data-part="actions">
		<Button variant="quiet" icon="close" onclick={onnow}>{t('guest.kiosk.idle.now')}</Button>
		<span bind:this={more}><Button onclick={onmore}>{t('guest.kiosk.idle.more')}</Button></span>
	</div>
</div>
