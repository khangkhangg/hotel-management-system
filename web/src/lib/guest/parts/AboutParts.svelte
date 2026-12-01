<script module lang="ts">
	// Themes that want their own order take the parts one by one.
	import Amenities from './about/Amenities.svelte';
	import Description from './about/Description.svelte';
	import Gallery from './about/Gallery.svelte';
	import Policies from './about/Policies.svelte';
	import Reviews from './about/Reviews.svelte';

	export { Amenities, Description, Gallery, Policies, Reviews };
</script>

<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const any = $derived(!!(b.siteText('tagline') || b.siteText('description') || b.siteText('policies') || b.info.site.amenities.length || b.info.site.photos.length || b.info.reviews.count));
</script>

{#if any}
	<section class="stack" data-part="about" aria-label={b.t('guest.about')}>
		<Description {b} />
		<Gallery {b} />
		<Amenities {b} />
		<Reviews {b} />
		<Policies {b} />
	</section>
{/if}
