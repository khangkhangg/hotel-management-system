<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	let code = $state('');
	let lastName = $state('');
	const submit = (event: SubmitEvent) => {
		event.preventDefault();
		kiosk.find(code, lastName);
	};
</script>

<section data-part="find" aria-labelledby="k-find">
	<h1 id="k-find">{kiosk.t('guest.kiosk.find.title')}</h1>
	<form data-part="form" onsubmit={submit} autocomplete="off">
		<Field label={kiosk.t('guest.kiosk.find.code')} bind:value={code} autocomplete="off" />
		<p data-part="hint">{kiosk.t('guest.kiosk.find.codeHint')}</p>
		<Field label={kiosk.t('guest.kiosk.find.lastName')} bind:value={lastName} autocomplete="off" />
		<p data-part="hint">{kiosk.t('guest.kiosk.find.lastNameHint')}</p>
		{#if kiosk.message}<p role="alert" data-part="message">{kiosk.t(kiosk.message)}</p>{/if}
		<div data-part="actions">
			<Button type="submit" disabled={kiosk.busy || !code.trim() || !lastName.trim()}>{kiosk.t('guest.kiosk.find.submit')}</Button>
			<span>{kiosk.t('guest.kiosk.find.noCode')}</span>
			<Button variant="secondary" onclick={() => kiosk.help()}>{kiosk.t('guest.kiosk.askDesk')}</Button>
		</div>
	</form>
	{#if kiosk.lost}<p role="alert" data-part="message">{kiosk.t('guest.kiosk.lost')} <Button variant="secondary" onclick={() => kiosk.find(code, lastName)}>{kiosk.t('guest.kiosk.retry')}</Button></p>{/if}
</section>
