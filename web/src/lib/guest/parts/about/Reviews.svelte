<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.info.reviews.count > 0}
	<h3>{b.t('guest.reviews')}</h3>
	<p><strong>{b.t('guest.reviewRating', { rating: b.info.reviews.average })}</strong> · {b.t('guest.reviewsCount', { count: b.info.reviews.count })}</p>
	<ul class="plain">
		{#each b.info.reviews.recent as r (r.createdAt + r.name)}
			<li>
				<strong>{r.name}</strong>
				<span class="stars" role="img" aria-label={b.t('guest.reviewRating', { rating: r.rating })}>
					{#each [1, 2, 3, 4, 5] as n (n)}<span class:on={n <= r.rating}><Icon name="star" /></span>{/each}
				</span>
				{#if r.comment}<p class="text" dir="auto">{r.comment}</p>{/if}
				{#if r.reply}<p class="text muted" dir="auto"><em>{b.t('guest.hotelReply')}.</em> <bdi>{r.reply}</bdi></p>{/if}
			</li>
		{/each}
	</ul>
{/if}

<style>
	.stars {
		display: inline-flex;
		gap: var(--space-1);
		color: var(--color-text);
	}
	.stars span {
		display: inline-flex;
		opacity: 0.35;
	}
	.stars .on {
		opacity: 1;
	}
	.stars .on :global(svg) {
		fill: currentColor;
	}
</style>
