<script lang="ts" module>
	export type Draft = { kind: string; unit: string; pack: string; cost: string; grade: string; qualityNote: string };
</script>

<script lang="ts">
	import { currencySymbol, liveAmount } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';

	// The unit is fixed once recipes count in it, so only a new ingredient chooses one.
	let { draft = $bindable(), costShown, fresh = false }: { draft: Draft; costShown: boolean; fresh?: boolean } = $props();
</script>

{#if fresh}
	<Select label={t('meals.ingredient.kind')} options={['food', 'other'].map((id) => ({ id, label: t(`meals.ingredient.kind.${id}`) }))} bind:value={draft.kind} />
	<Select label={t('meals.ingredient.unit')} options={['kg', 'l', 'each'].map((id) => ({ id, label: t(`meals.unit.${id}`) }))} bind:value={draft.unit} />
{/if}
<Field label={t('meals.ingredient.pack')} inputmode="decimal" bind:value={draft.pack} />
{#if costShown}<Field label={t('meals.ingredient.cost', { unit: t(`meals.unit.${draft.unit}`) })} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={draft.cost} />{/if}
<Select label={t('meals.ingredient.grade')} options={['', 'A', 'B'].map((id) => ({ id, label: id || t('meals.ingredient.noGrade') }))} bind:value={draft.grade} />
<Field label={t('meals.ingredient.note')} bind:value={draft.qualityNote} />
