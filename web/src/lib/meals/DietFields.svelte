<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import { allergenLabel } from '#lib/meals/dishes.ts';
	import type { DietDraft } from '#lib/meals/diet.ts';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';

	let { people, allergens }: { people: DietDraft[]; allergens: string[] } = $props();
</script>

{#each people as p (p.person)}
	<fieldset>
		<legend>{t('meals.diet.guest', { n: p.person })}</legend>
		<Segmented options={['not_asked', 'none', 'allergens'].map((s) => ({ id: s, label: t(`meals.diet.${s}`) }))} bind:value={p.status} />
		{#if p.status === 'allergens'}
			<div class="choices">{#each allergens as code (code)}<Checkbox label={allergenLabel(code)} bind:checked={p.picked[code]} />{/each}</div>
		{/if}
	</fieldset>
{/each}

<style>
	fieldset {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		min-inline-size: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
	.choices {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-related);
	}
</style>
