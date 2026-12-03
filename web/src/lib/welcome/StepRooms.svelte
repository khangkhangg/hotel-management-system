<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { roomNumbers } from './steps.ts';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Select from '#lib/ui/Select.svelte';

	// Templates: the name and how many guests the room takes. Photos and details come later, in Rooms.
	const templates: Record<string, { baseGuests: number; maxGuests: number }> = { double: { baseGuests: 2, maxGuests: 2 }, twin: { baseGuests: 2, maxGuests: 2 }, family: { baseGuests: 4, maxGuests: 4 } };
	let template = $state('double');
	let count = $state('');
	let first = $state('101');
	let have = $state(0);
	let loaded = $state(false);
	let message = $state('');

	const options = $derived(Object.keys(templates).map((id) => ({ id, label: t(`welcome.rooms.${id}`) })));

	function load() {
		message = '';
		api
			.get<unknown[]>('/api/rooms')
			.then((r) => ((have = r.length), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	/** Makes one room type from the template and the rooms of it, numbered from the first number. An empty count adds nothing. */
	export async function save(): Promise<void> {
		if (count.trim() === '') {
			if (have === 0) throw new Error(t('welcome.rooms.needCount'));
			return;
		}
		const n = /^\d{1,2}$/.test(count.trim()) ? Number(count) : 0;
		const start = /^\d{1,5}$/.test(first.trim()) ? Number(first) : -1;
		if (n < 1 || n > 50 || start < 0) throw new Error(t('welcome.rooms.bad'));
		const made = await api.post<{ id: string }>('/api/room-types', { name: t(`welcome.rooms.${template}`), ...templates[template] });
		for (const number of roomNumbers(start, n)) await api.post('/api/rooms', { roomTypeId: made.id, number, floor: 1 });
		have += n;
		count = '';
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.rooms')} onretry={load} />
{#if loaded}
	<p class="muted" role="status">{have === 0 ? t('welcome.rooms.none') : t('welcome.rooms.have', { n: have })}</p>
	<FormGrid>
		<Select label={t('welcome.rooms.kind')} {options} bind:value={template} />
		<Field label={t('welcome.rooms.count')} inputmode="numeric" bind:value={count} />
		<Field label={t('welcome.rooms.first')} inputmode="numeric" bind:value={first} />
	</FormGrid>
{/if}

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
