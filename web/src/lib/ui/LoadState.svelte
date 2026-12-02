<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Button from './Button.svelte';
	import SkeletonRows from './SkeletonRows.svelte';

	// What a screen shows before its data is here: rows while loading, then what failed and a retry,
	// or, once loaded, the error of the last action. The screen loads again from `onretry`, which clears `message`.
	let { loaded, message, what, onretry, rows = 3, shape = 'rows' }: { loaded: boolean; message: string; what: string; onretry: () => void; rows?: number; shape?: 'rows' | 'table' | 'form' | 'cards' } = $props();
</script>

{#if loaded}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
{:else if message}
	<p class="notice danger" role="alert">{t('common.loadFailed', { what: what.toLowerCase(), reason: message })} <Button variant="quiet" onclick={onretry}>{t('common.retry')}</Button></p>
{:else if rows}
	<SkeletonRows {rows} {shape} />
{/if}
