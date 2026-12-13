<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import { plainDates } from '../monthly.ts';

	// The price lines of a stay. A week or more of nights folds into one line, so the total stays on screen.
	let { b, lines }: { b: Booking; lines: { description: string; amount: number }[] } = $props();
	const nights = $derived(lines.filter((l) => /night of \d/.test(l.description)));
	const fold = $derived(nights.length >= 7);
</script>

{#snippet line(l: { description: string; amount: number })}<li class="line"><span>{b.extraName(plainDates(l.description, b.locale))}</span><bdi>{b.money(l.amount)}</bdi></li>{/snippet}

<ul class="plain">
	{#if fold}
		<li><details data-part="nights"><summary>{b.t('guest.nights', { count: nights.length })} · <bdi>{b.money(nights.reduce((sum, l) => sum + l.amount, 0))}</bdi></summary>
			<ul class="plain">{#each nights as l, i (i)}{@render line(l)}{/each}</ul>
		</details></li>
	{/if}
	{#each fold ? lines.filter((l) => !nights.includes(l)) : lines as l, i (i)}{@render line(l)}{/each}
</ul>
