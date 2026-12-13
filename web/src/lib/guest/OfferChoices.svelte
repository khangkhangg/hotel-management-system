<script lang="ts">
	import { allergenLine, chosenDish, mealWhen, slotKey, type Offer } from '#lib/guest/offers.ts';

	type Props = {
		offer: Offer;
		persons: number;
		locale: string;
		t: (key: string, params?: Record<string, string | number>) => string;
		picked: Record<string, string>;
		answers: Record<number, string[]>;
		consent: boolean;
	};
	let { offer, persons, locale, t, picked = $bindable(), answers = $bindable(), consent = $bindable() }: Props = $props();

	// An empty list is the answer "No allergies". A guest with no answer has no entry.
	function answer(person: number, code: string, on: boolean) {
		const rest = (answers[person] ?? []).filter((a) => a !== code);
		const list = code === '' ? [] : on ? [...rest, code] : rest;
		const next = { ...answers, [person]: list };
		if (!on && !list.length) delete next[person];
		answers = next;
	}
</script>

{#each offer.meals as meal, i (meal.packageId + meal.date)}
	{#each meal.choices as choice, j (j)}
		{#each { length: choice.count } as _, n (n)}
			<fieldset>
				<legend>{t(meal.perPerson ? 'guest.offer.guestDish' : 'guest.offer.dish', { n: n + 1 })}{t('guest.comma')}{mealWhen(meal, locale, t)}</legend>
				{#each choice.dishes as dish (dish.id)}
					<label class="choice">
						<input
							type="radio"
							name={`dish-${slotKey(i, j, n)}`}
							checked={chosenDish(picked, slotKey(i, j, n), choice.dishes) === dish.id}
							onchange={() => (picked = { ...picked, [slotKey(i, j, n)]: dish.id })}
						/>
						<span><strong>{dish.name}</strong><br /><span class="muted">{allergenLine(dish, locale, t)}</span></span>
					</label>
				{/each}
			</fieldset>
		{/each}
	{/each}
{/each}
{#each { length: persons } as _, p (p)}
	<fieldset>
		<legend>{t('guest.offer.allergies', { n: p + 1 })}</legend>
		<div class="list">
			<label><input type="checkbox" checked={answers[p + 1]?.length === 0} onchange={(e) => answer(p + 1, '', e.currentTarget.checked)} /> {t('guest.offer.noAllergy')}</label>
			{#each offer.allergens as code (code)}
				<label><input type="checkbox" checked={answers[p + 1]?.includes(code) ?? false} onchange={(e) => answer(p + 1, code, e.currentTarget.checked)} /> {t(`guest.allergen.${code}`)}</label>
			{/each}
		</div>
	</fieldset>
{/each}
<label class="choice">
	<input type="checkbox" bind:checked={consent} />
	<span>{t('guest.offer.consent')}<br /><span class="muted">{t('guest.offer.consentNote')}</span></span>
</label>

<style>
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	legend {
		padding: 0;
		margin-block-end: var(--gap-related);
		font: var(--font-body-strong);
	}
	.choice {
		display: flex;
		gap: var(--gap-related);
		align-items: flex-start;
		min-block-size: var(--control-height);
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	.list {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-group);
	}
	.list label {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
