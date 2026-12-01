<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import RoomContentPanel, { type Room } from './RoomContentPanel.svelte';

	let { slug }: { slug: string } = $props();

	let rooms = $state<Room[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let query = $state('');
	let editing = $state<Room | null>(null);
	let open = $state(false);
	let opened = $state(0);
	let saved = $state('');

	// Rooms without a photo come first, and the order stays put while a panel is open.
	async function load() {
		try {
			message = '';
			const list = await api.get<Room[]>('/api/site/rooms');
			rooms = [...list].sort((a, b) => Math.min(a.photos.length, 1) - Math.min(b.photos.length, 1));
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	const shown = $derived(rooms.filter((r) => r.name.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase())));
	const facts = (r: Room) => [r.beds, r.sizeM2 ? `${r.sizeM2} m²` : ''].filter(Boolean).join(', ');
	const photoCount = (r: Room) => t(r.photos.length === 1 ? 'roomContent.photoCount.one' : 'roomContent.photoCount.other', { count: r.photos.length });
	const written = (r: Room) => t('roomContent.languages', { count: Object.values(r.descriptions).filter(Boolean).length });
	const columns = [
		{ id: 'name', label: t('roomContent.title'), priority: 'main' as const, value: (r: Room) => r.name },
		{ id: 'photos', label: t('siteContent.photos'), priority: 'status' as const, value: photoCount },
		{ id: 'languages', label: t('roomContent.description'), value: written },
		{ id: 'edit', label: t('roomContent.edit'), hideLabel: true, align: 'end' as const, value: () => '' }
	];

	function edit(r: Room) {
		editing = r;
		saved = '';
		opened++;
		open = true;
	}
</script>

<div class="wide">
<Section title={t('roomContent.title')}>
	<p class="muted">{t('roomContent.intro')} <a href="/setup/rules">{t('roomContent.rulesLink')}</a></p>
	<LoadState {loaded} {message} what={t('roomContent.title')} onretry={load} />
	{#if loaded && !rooms.length}
		<EmptyState title={t('roomContent.noTypes')}>
			{#snippet action()}<Button href="/rooms">{t('roomContent.addType')}</Button>{/snippet}
		</EmptyState>
	{:else if loaded}
		{#if rooms.length >= 10}<SearchBox label={t('roomContent.search')} bind:value={query} />{/if}
		<DataTable label={t('roomContent.title')} rows={shown} {columns} rowKey={(r) => r.id} marked={saved}>
			{#snippet empty()}<p class="muted">{t('roomContent.noMatch')}</p>{/snippet}
			{#snippet cell(r, column)}
				{#if column.id === 'name'}
					<span class="room">
						{#if r.photos.length}
							<img class="thumb" src={`/api/public/${slug}/photos/${r.photos[0].id}?w=400`} alt="" loading="lazy" />
						{:else}
							<span class="thumb none">{t('roomContent.noPhoto')}</span>
						{/if}
						<span class="name"><strong>{r.name}</strong><span class="muted">{facts(r)}</span></span>
					</span>
				{:else if column.id === 'edit'}
					<Button variant="secondary" onclick={() => edit(r)}>
						<span aria-hidden="true">{t('roomContent.edit')}</span><span class="visually-hidden">{t('roomContent.editName', { name: r.name })}</span>
					</Button>
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
		</DataTable>
	{/if}
</Section>
</div>

{#if editing}
	{#key opened}
		<RoomContentPanel room={editing} {slug} bind:open onsaved={() => ((saved = editing!.id), toasts.show(t('roomContent.saved')))} />
	{/key}
{/if}

<style>
	.wide {
		max-inline-size: var(--page-width);
	}
	p {
		margin: 0;
	}
	.muted {
		color: var(--color-text-muted);
	}
	.room {
		display: flex;
		align-items: center;
		gap: var(--gap-group);
		padding-block: var(--space-1);
	}
	.name {
		display: flex;
		flex-direction: column;
		font: var(--font-body);
	}
	.name strong {
		font: var(--font-body-strong);
	}
	.thumb {
		flex: none;
		inline-size: calc(var(--space-8) * 2);
		aspect-ratio: 3 / 2;
		object-fit: cover;
		border-radius: var(--radius-control);
	}
	.none {
		display: grid;
		place-items: center;
		background: var(--color-surface-sunken);
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
