<script lang="ts">
	import type { Cover } from './types.ts';

	// One line per needed person across 06 to 22: planned, waiting on leave, short, or more than needed.
	// The words under the lines carry the same facts, so the lines are hidden from screen readers.
	let { cover }: { cover: Cover } = $props();

	const lines = $derived.by(() => {
		const n = Math.max(1, ...cover.needByHour, ...cover.haveByHour);
		return Array.from({ length: n }, (_, k) =>
			cover.needByHour.map((need, i) => {
				const have = cover.haveByHour[i];
				if (k < Math.min(cover.ifApprovedByHour[i], need)) return 'planned';
				if (k < need && k < have) return 'leave';
				if (k < need) return 'short';
				if (k < have) return 'extra';
				return 'empty';
			})
		);
	});
</script>

<div class="lines" aria-hidden="true">
	{#each lines as line, k (k)}
		<div class="line">
			{#each line as kind, i (i)}<span class={kind}></span>{/each}
		</div>
	{/each}
</div>

<style>
	.lines {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.line {
		display: flex;
		block-size: var(--meter-height);
		border-radius: var(--radius-full);
		background: var(--color-surface-sunken);
		overflow: hidden;
	}
	span {
		flex: 1;
	}
	.planned {
		background: var(--color-action);
	}
	.extra {
		background: var(--color-status-neutral-dot);
	}
	.leave {
		background: var(--color-status-warning-bg);
		outline: var(--border-width) dashed var(--color-status-warning-dot);
		outline-offset: calc(var(--border-width) * -1);
	}
	.short {
		background: var(--color-status-danger-bg);
		outline: var(--border-width) dashed var(--color-status-danger-dot);
		outline-offset: calc(var(--border-width) * -1);
	}
</style>
