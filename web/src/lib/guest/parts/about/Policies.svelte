<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.siteText('policies')}
	<h3>{b.t('guest.policies')}</h3>
	<p class="text" dir="auto">{b.siteText('policies')}</p>
	{#if b.machine('policies')}<p class="muted">{b.t('guest.machine')}</p>{/if}
{/if}
