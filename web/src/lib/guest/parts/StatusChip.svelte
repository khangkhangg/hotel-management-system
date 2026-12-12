<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';

	type Props = { tone: 'error' | 'offline' | 'warning' | 'info'; text?: string; children?: Snippet; compact?: boolean };
	let { tone, text, children, compact = false }: Props = $props();
	const icons: Record<Props['tone'], IconName> = { error: 'alert', offline: 'offline', warning: 'clock', info: 'check' };
</script>

<div class="chip {tone}" class:compact data-part="status" data-tone={tone} role={tone === 'error' || tone === 'warning' ? 'alert' : 'status'}>
	<Icon name={icons[tone]} />
	<div class="words">
		{#if text}<p>{text}</p>{/if}
		{@render children?.()}
	</div>
</div>

<style>
	.chip {
		display: flex;
		align-items: flex-start;
		gap: var(--gap-related);
		padding: var(--space-3);
		border-radius: var(--radius-control);
		font: var(--font-body);
	}
	.chip.compact {
		display: inline-flex;
		align-items: center;
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius-full);
	}
	.words {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-related);
		min-inline-size: 0;
	}
	.error {
		background: var(--color-status-danger-bg);
		color: var(--color-status-danger-fg);
	}
	.offline,
	.warning {
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	.info {
		background: var(--color-status-neutral-bg);
		color: var(--color-status-neutral-fg);
	}
</style>
