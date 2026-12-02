<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.policyItems.length}
	<h3>{b.t('guest.policies')}</h3>
	<dl>
		{#each b.policyItems as [field, text] (field)}
			<div><dt>{b.t(`guest.policy.${field}`)}</dt><dd dir="auto">{text}</dd></div>
		{/each}
	</dl>
	{#if b.policyItems.some(([field]) => b.machine(field))}<p class="muted">{b.t('guest.machine')}</p>{/if}
	{#if b.policyItems.some(([field]) => b.untranslated(field))}<p class="muted">{b.t('guest.notTranslated')}</p>{/if}
{/if}

<style>
	dl,
	dd {
		margin: 0;
	}
	dt {
		font-weight: 600;
	}
	dd {
		margin-block-end: var(--space-2);
	}
</style>
