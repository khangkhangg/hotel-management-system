<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import DishEditor from '#lib/meals/DishEditor.svelte';
	import { allergenText, type Dish, type Ingredient } from '#lib/meals/dishes.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';

	let dishes = $state<Dish[]>([]);
	let ingredients = $state<Ingredient[]>([]);
	let allergens = $state<string[]>([]);
	let costShown = $state(false);
	let loaded = $state(false);
	let message = $state('');
	let q = $state('');
	let open = $state<{ dish: Dish | null } | null>(null);

	const edits = $derived(['owner', 'manager', 'kitchen'].includes(session.effectiveRole ?? ''));
	const rows = $derived(dishes.filter((d) => d.name.toLocaleLowerCase('en').includes(q.trim().toLocaleLowerCase('en'))));

	async function load() {
		try {
			message = '';
			const [list, items] = await Promise.all([
				api.get<{ dishes: Dish[]; allergens: string[]; costShown: boolean }>('/api/meals/dishes'),
				api.get<Ingredient[]>('/api/meals/ingredients')
			]);
			({ dishes, allergens, costShown } = list);
			ingredients = items;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	type Col = { id: string; label: string; value: (d: Dish) => string; priority: 'main' | 'status' | 'detail' | 'extra'; align?: 'end' };
	const columns = $derived<Col[]>([
		{ id: 'name', label: t('meals.dishes.dish'), value: (d) => (d.inUse ? d.name : `${d.name} (${t('meals.dishes.off')})`), priority: 'main' },
		{ id: 'allergens', label: t('meals.dish.allergens'), value: allergenText, priority: 'detail' },
		{ id: 'ingredients', label: t('meals.dishes.ingredients'), value: (d) => String(d.lines.length), priority: 'extra', align: 'end' },
		...(costShown
			? [{ id: 'cost', label: t('meals.dishes.cost'), value: (d: Dish) => (d.cost === undefined ? t('meals.dish.noPrice') : formatMoney(d.cost, session.currency)), priority: 'status' as const, align: 'end' as const }]
			: [])
	]);

	function close(reload: boolean) {
		open = null;
		if (reload) loaded = false;
		load();
	}
</script>

<svelte:head><title>{t('meals.dishes.title')} · {t('app.name')}</title></svelte:head>

{#if open}
	<DishEditor dish={open.dish} {dishes} {ingredients} {allergens} {costShown} onclose={() => close(false)} onsaved={() => close(true)} />
{:else}
	<PageHeader title={t('meals.dishes.title')} note={costShown ? t('meals.dishes.note') : undefined}>
		{#snippet primary()}{#if edits}<Button icon="plus" disabled={!loaded} onclick={() => (open = { dish: null })}>{t('meals.dish.new')}</Button>{/if}{/snippet}
	</PageHeader>
	<LoadState {loaded} {message} what={t('meals.dishes.title')} onretry={load} />
	{#if loaded}
		{#if dishes.length}
			<Section title={t('meals.dishes.count', { n: rows.length })}>
				{#snippet actions()}<SearchBox label={t('meals.dishes.search')} bind:value={q} />{/snippet}
				{#snippet children()}
					<DataTable flush label={t('meals.dishes.title')} {rows} {columns} rowKey={(d) => d.id} onopen={edits ? (d) => (open = { dish: d }) : undefined}>
						{#snippet cell(d, c)}{#if c.id === 'cost'}<strong>{c.value(d)}</strong>{:else}{c.value(d)}{/if}{/snippet}
				{#snippet empty()}<EmptyState title={t('meals.dishes.noMatch', { q })} text="" />{/snippet}
					</DataTable>
				{/snippet}
			</Section>
		{:else}
			<EmptyState title={t('meals.dishes.first')} text={t('meals.dishes.emptyText')} />
		{/if}
	{/if}
{/if}
