<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.info.reviews.count > 0}
	<h3>{b.t('guest.reviews')}</h3>
	<p><strong>{b.t('guest.reviewRating', { rating: b.info.reviews.average })}</strong> · {b.t('guest.reviewsCount', { count: b.info.reviews.count })}</p>
	<ul class="plain">
		{#each b.info.reviews.recent as r (r.createdAt + r.name)}
			<li>
				<strong>{r.name}</strong> <span class="muted">{b.t('guest.reviewRating', { rating: r.rating })}</span>
				{#if r.comment}<p class="text">{r.comment}</p>{/if}
				{#if r.reply}<p class="text muted">{r.reply}</p>{/if}
			</li>
		{/each}
	</ul>
{/if}
