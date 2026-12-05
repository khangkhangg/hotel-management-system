<script lang="ts">
	import { onDestroy, untrack } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney, groupedAmount, parseMoney } from '#lib/booking/money.ts';
	import { t, locale } from '#lib/i18n.ts';
	import { shrinkPhoto } from '#lib/photo.ts';
	import { allergenLabel, amountUnit, toAmount, toQuantity, type Dish, type Ingredient } from '#lib/meals/dishes.ts';
	import IngredientFields, { type Draft } from '#lib/meals/IngredientFields.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { offered } from '#lib/guest/locale.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Props = { dish: Dish | null; dishes: Dish[]; ingredients: Ingredient[]; allergens: string[]; costShown: boolean; onclose: () => void; onsaved: () => void };
	let { dish, dishes, ingredients, allergens, costShown, onclose, onsaved }: Props = $props();

	// The editor edits a copy, so a reload of the list behind it changes nothing typed here.
	const start = untrack(() => dish);
	let id = start?.id ?? '';
	let known = $state(untrack(() => [...ingredients]));
	let name = $state(start?.name ?? '');
	let names = $state<Record<string, string>>({ ...start?.names });
	const language = new Intl.DisplayNames(locale, { type: 'language' });
	let inUse = $state(start?.inUse ?? true);
	let lines = $state((start?.lines ?? []).map((l) => ({ ingredientId: l.ingredientId, amount: toAmount(l.quantity, l.unit) })));
	let picked = $state<string[]>([...(start?.allergens ?? [])]);
	let none = $state(!!start?.allergensRecorded && !start.allergens.length);
	let photo = $state<File | null>(null);
	let photoUrl = $state('');
	let message = $state('');
	let saving = $state(false);

	if (start?.hasPhoto) {
		api.get<Blob>(`/api/meals/dishes/${start.id}/photo`).then(
			(blob) => (photoUrl = URL.createObjectURL(blob)),
			(e) => (message = errorText(e))
		);
	}
	onDestroy(() => photoUrl && URL.revokeObjectURL(photoUrl));

	const currency = $derived(session.currency);
	const money = (n: number) => formatMoney(n, currency);
	const rows = $derived(lines.map((line) => ({ line, item: known.find((i) => i.id === line.ingredientId)! })));
	const priced = $derived(costShown && rows.every((r) => r.item.unitCost !== undefined));
	const total = $derived(Math.round(rows.reduce((sum, r) => sum + (r.item.unitCost ?? 0) * toQuantity(r.line.amount, r.item.unit), 0) / 1000));
	const summary = $derived(
		priced ? t('meals.dish.summary', { n: lines.length, cost: money(total) }) : t('meals.dish.count', { n: lines.length })
	);
	const choices = $derived([...new Set([...allergens, ...picked])]);

	function remove(at: number, label: string) {
		const [gone] = lines.splice(at, 1);
		toasts.show(t('meals.dish.removed', { name: label }), { undo: { label: t('meals.dish.undo'), run: () => lines.splice(at, 0, gone) } });
	}

	// Adding an ingredient: find one, or create it.
	let adding = $state(false);
	let search = $state('');
	const blank = (): Draft => ({ kind: 'food', unit: 'kg', pack: '', cost: '', grade: 'A', qualityNote: '' });
	let draft = $state<Draft>(blank());
	const wanted = $derived(search.trim());
	const matches = $derived(
		known.filter((i) => !lines.some((l) => l.ingredientId === i.id) && i.name.toLocaleLowerCase('en').includes(wanted.toLocaleLowerCase('en'))).slice(0, 8)
	);
	const exists = $derived(known.some((i) => i.name.toLocaleLowerCase('en') === wanted.toLocaleLowerCase('en')));

	function add(ingredientId: string) {
		lines.push({ ingredientId, amount: '' });
		adding = false;
		search = '';
	}

	// Typed fields as the server takes them, or null when a number cannot be read.
	function fields(d: Draft) {
		const packSize = Math.round(Number(d.pack.replace(',', '.')) * 1000);
		const unitCost = costShown && d.cost.trim() ? parseMoney(d.cost, currency) : undefined;
		if (!(packSize > 0) || unitCost === null) return null;
		return { packSize, ...(unitCost === undefined ? {} : { unitCost }), grade: d.grade, qualityNote: d.qualityNote };
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		const typed = fields(draft);
		if (!typed || (costShown && typed.unitCost === undefined)) {
			message = t('meals.ingredient.bad');
			return;
		}
		const body = { name: wanted, kind: draft.kind, unit: draft.unit, ...typed };
		try {
			const made = await api.post<{ id: string }>('/api/meals/ingredients', body);
			known.push({ id: made.id, ...body });
			add(made.id);
			draft = blank();
		} catch (e) {
			message = errorText(e);
		}
	}

	// Changing an ingredient changes every dish that uses it.
	let editing = $state<Ingredient | null>(null);
	let editOpen = $state(false);
	let change = $state<Draft>(blank());
	let changeMessage = $state('');

	function edit(item: Ingredient) {
		editing = item;
		change = {
			kind: item.kind,
			unit: item.unit,
			pack: String(item.packSize / 1000),
			cost: item.unitCost === undefined ? '' : groupedAmount(item.unitCost, currency),
			grade: item.grade,
			qualityNote: item.qualityNote
		};
		changeMessage = '';
		editOpen = true;
	}
	const affected = $derived(
		editing && fields(change)?.unitCost !== undefined && fields(change)!.unitCost !== editing.unitCost
			? dishes.filter((d) => d.lines.some((l) => l.ingredientId === editing!.id)).map((d) => d.name)
			: []
	);

	async function saveIngredient(event: SubmitEvent) {
		event.preventDefault();
		const typed = fields(change);
		if (!typed) {
			changeMessage = t('meals.ingredient.bad');
			return;
		}
		try {
			await api.patch(`/api/meals/ingredients/${editing!.id}`, typed);
			Object.assign(known.find((i) => i.id === editing!.id)!, typed);
			editOpen = false;
		} catch (e) {
			changeMessage = errorText(e);
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		saving = true;
		const body = {
			name,
			names: $state.snapshot(names),
			inUse,
			allergensRecorded: none || picked.length > 0,
			allergens: $state.snapshot(picked),
			lines: lines.map((l) => ({ ingredientId: l.ingredientId, quantity: toQuantity(l.amount, known.find((i) => i.id === l.ingredientId)!.unit) }))
		};
		try {
			if (id) await api.patch(`/api/meals/dishes/${id}`, body);
			else id = (await api.post<{ id: string }>('/api/meals/dishes', body)).id;
			if (photo) await api.post(`/api/meals/dishes/${id}/photo`, await shrinkPhoto(photo));
			onsaved();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<nav class="crumb" aria-label={t('meals.dishes.title')}>
	<Button variant="quiet" onclick={onclose}>{t('meals.dishes.title')}</Button>
	<span aria-hidden="true">/</span>
	<h1>{start?.name ?? t('meals.dish.new')}</h1>
</nav>

<form id="dish" class="stack" onsubmit={save}>
	<div class="top">
		{#if photoUrl}<img src={photoUrl} alt={name} />{/if}
		<label class="photo">{t('meals.dish.photo')}<input type="file" accept="image/png,image/jpeg,image/webp" onchange={(e) => (photo = e.currentTarget.files?.[0] ?? null)} /></label>
		<div class="name"><Field label={t('meals.dish.name')} bind:value={name} /></div>
		<Switch label={t('meals.dish.inUse')} checked={inUse} on={t('meals.dish.inUse')} off={t('meals.dishes.off')} onchange={(v) => (inUse = v)} />
	</div>
	<details>
		<summary>{t('meals.dish.names')}</summary>
		<div class="names">
			{#each offered().filter((l) => l.code !== 'en') as l (l.code)}<Field label={language.of(l.code) ?? l.code} bind:value={() => names[l.code] ?? '', (v) => (names[l.code] = v)} />{/each}
		</div>
	</details>
</form>

<Section title={t('meals.dish.ingredients')}>
	{#snippet children()}
		<ul>
			{#each rows as { line, item }, i (line.ingredientId)}
				<li>
					<div class="what">
						<Button variant="quiet" onclick={() => edit(item)}>{item.name}</Button>
						<small>{item.qualityNote}</small>
					</div>
					<div class="amount">
						<Field label={`${item.name}, ${amountUnit(item.unit)}`} inputmode="decimal" bind:value={line.amount} />
					</div>
					<span>{item.grade ? t('meals.dish.grade', { grade: item.grade }) : ''}</span>
					<span class="cost">
						{#if costShown && item.unitCost !== undefined}
							<b>{money(Math.round((item.unitCost * toQuantity(line.amount, item.unit)) / 1000))}</b>
							<small>{t('meals.dish.per', { cost: money(item.unitCost), unit: t(`meals.unit.${item.unit}`) })}</small>
						{:else if costShown}
							<small>{t('meals.dish.noPrice')}</small>
						{/if}
					</span>
					<Button variant="quiet" icon="close" iconOnly onclick={() => remove(i, item.name)}>{t('meals.dish.remove', { name: item.name })}</Button>
				</li>
			{/each}
		</ul>
		{#if adding}
			<SearchBox label={t('meals.dish.find')} delay={0} focus bind:value={search} />
			<div class="matches">
				{#each matches as match (match.id)}<Button variant="secondary" onclick={() => add(match.id)}>{match.name}</Button>{/each}
			</div>
			{#if wanted && !exists}
				<form class="create" onsubmit={create}>
					<p>{t('meals.dish.noMatch', { name: wanted })}</p>
					<IngredientFields bind:draft {costShown} fresh />
					<Button type="submit" variant="secondary">{t('meals.dish.create')}</Button>
				</form>
			{/if}
		{:else}
			<div><Button variant="secondary" icon="plus" onclick={() => (adding = true)}>{t('meals.dish.add')}</Button></div>
		{/if}
	{/snippet}
</Section>

<Section title={t('meals.dish.allergens')}>
	{#snippet children()}
		<fieldset>
			<legend>{t('meals.dish.contains')}</legend>
			{#each choices as code (code)}
				<Checkbox
					label={allergenLabel(code)}
					bind:checked={() => picked.includes(code), (on) => {
						picked = on ? [...picked, code] : picked.filter((c) => c !== code);
						if (on) none = false;
					}}
				/>
			{/each}
			<Checkbox
				label={t('meals.dishes.none')}
				bind:checked={() => none, (on) => {
					none = on;
					if (on) picked = [];
				}}
			/>
		</fieldset>
		{#if !none && !picked.length}<p>{t('meals.dish.unrecorded')}</p>{/if}
		<p class="muted">{t('meals.dish.professional')}</p>
	{/snippet}
</Section>

{#if message}<p class="error" role="alert">{message}</p>{/if}
<footer>
	<span>{summary}{#if !name.trim()}{' '}{t('meals.dish.needName')}{/if}</span>
	<Button variant="quiet" onclick={onclose}>{t('common.cancel')}</Button>
	<Button type="submit" form="dish" disabled={saving || !name.trim()}>{t('meals.dish.save')}</Button>
</footer>

<Dialog title={editing?.name ?? ''} bind:open={editOpen}>
	{#snippet children()}
		{#if editOpen}
			<form id="ingredient" class="stack" onsubmit={saveIngredient}>
				<IngredientFields bind:draft={change} {costShown} />
				{#if affected.length}<p role="status">{t('meals.ingredient.affects', { n: affected.length, names: affected.join(', ') })}</p>{/if}
				{#if changeMessage}<p class="error" role="alert">{changeMessage}</p>{/if}
			</form>
		{/if}
	{/snippet}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (editOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="ingredient">{t('meals.ingredient.save')}</Button>
	{/snippet}
</Dialog>

<style>
	.crumb,
	.top,
	.matches,
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	h1 {
		margin: 0;
		font: var(--font-heading);
		overflow-wrap: anywhere;
	}
	summary {
		min-block-size: var(--control-height);
		align-content: center;
		cursor: pointer;
	}
	.names {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
	}
	.name {
		flex: 1 1 var(--field-min);
	}
	img {
		inline-size: var(--field-min);
		border-radius: var(--radius-card);
	}
	.photo {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		font: var(--font-label);
	}
	.photo input {
		min-block-size: var(--control-height);
		max-inline-size: 100%;
	}
	.stack,
	.create {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) auto minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--gap-related);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	@media (width < 640px) {
		li {
			grid-template-columns: minmax(0, 1fr) auto auto auto;
		}
		.what {
			grid-column: 1 / -1;
		}
	}
	.what,
	.cost {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		overflow-wrap: anywhere;
	}
	small,
	.muted {
		color: var(--color-text-muted);
	}
	/* the note lines up with the ingredient name, which sits inside a button's padding */
	.what small {
		padding-inline-start: var(--pad-control-x);
	}
	fieldset {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-group);
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
	}
	p {
		margin: 0;
	}
	.error {
		color: var(--color-status-danger-fg);
	}
	footer {
		justify-content: flex-end;
	}
	footer span {
		margin-inline-end: auto;
	}
	/* Form rule 6: on a phone the Save bar stays in view above the bottom bar */
	@media (width < 640px) {
		footer {
			position: sticky;
			inset-block-end: calc(var(--bottom-bar-height) + env(safe-area-inset-bottom));
			padding-block: var(--space-2);
			background: var(--color-page);
		}
	}
</style>
