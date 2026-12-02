<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import RegistrationFields from '#lib/registration/RegistrationFields.svelte';
	import { emptyRegistration, genericForm } from '#lib/registration/registration.ts';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	const v = $derived(kiosk.visit!);
	const done = $derived(v.done ?? []);
	const adults = $derived(v.adults ?? 1);
	const n = $derived(done.length + 1);
	let value = $state(emptyRegistration());
	let error = $state('');
	let photoBad = $state(false);

	function badPhoto() {
		photoBad = true;
		error = kiosk.t('reg.photoBad');
	}

	async function save(event?: SubmitEvent) {
		event?.preventDefault();
		error = '';
		const r = await kiosk.saveGuest(value, v.form);
		if (r === '') {
			value = emptyRegistration();
			photoBad = false;
		} else if (r.startsWith('missing:')) error = r === 'missing:' ? kiosk.t('guest.kiosk.guests.missing') : kiosk.t('guest.kiosk.guests.missingField', { field: kiosk.t(`reg.${r.slice(8)}`) });
		else if (r !== 'lost') error = kiosk.t('guest.kiosk.error');
	}
</script>

<section data-part="guests" aria-labelledby="k-guests">
	<h1 id="k-guests">{kiosk.t('guest.kiosk.guests.title')} <small>{kiosk.t('guest.kiosk.guests.progress', { done: done.length, total: adults })}</small></h1>
	<ul data-part="guest-list">
		{#each Array.from({ length: adults }, (_, i) => i) as i (i)}
			<li data-state={i < done.length ? 'done' : i === done.length ? 'now' : 'later'}>
				{#if i < done.length}<Icon name="check" /><span>{done[i].firstName}</span><span>{kiosk.t('guest.kiosk.guests.online')}</span>
				{:else}<span>{kiosk.t('guest.kiosk.guests.n', { n: i + 1 })}</span>{#if i === done.length}<span>{kiosk.t('guest.kiosk.guests.fill')}</span>{/if}{/if}
			</li>
		{/each}
	</ul>
	{#if done.length < adults}
		<form data-part="id-form" onsubmit={save} autocomplete="off">
			<h2>{kiosk.t('guest.kiosk.guests.details', { n })}</h2>
			<RegistrationFields bind:value form={v.form ?? genericForm} t={kiosk.t} shared onerror={badPhoto} />
			<p data-part="hint">{kiosk.t('guest.kiosk.guests.cameraHint')} {kiosk.t('guest.kiosk.guests.photoNote')}</p>
			{#if error}<p role="alert" data-part="message">{error}</p>{/if}
			{#if photoBad}<p data-part="message">{kiosk.t('guest.kiosk.guests.photoDesk')}</p>{/if}
			{#if kiosk.lost}<p role="alert" data-part="message">{kiosk.t('guest.kiosk.lost')} <Button variant="secondary" onclick={() => save()}>{kiosk.t('guest.kiosk.retry')}</Button></p>{/if}
			<div data-part="actions"><Button type="submit" disabled={kiosk.busy}>{kiosk.t('guest.kiosk.guests.save', { n })}</Button></div>
		</form>
	{:else}
		<div data-part="actions"><Button onclick={() => kiosk.toSign()}>{kiosk.t('guest.kiosk.guests.continue')}</Button></div>
	{/if}
</section>
