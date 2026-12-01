<script lang="ts">
	import type { ThemeName } from '#lib/guest/themes/names.ts';

	// Each theme's layout as blocks of [x, y, width, height], as on the owner boards.
	const blocks: Record<ThemeName, number[][]> = {
		classic: [[2, 2, 44, 12], [2, 17, 44, 5], [2, 25, 44, 11]],
		elegant: [[14, 2, 20, 3], [2, 7, 44, 12], [2, 24, 44, 1], [2, 30, 44, 1], [2, 36, 44, 1]],
		modern: [[2, 2, 20, 12], [26, 2, 20, 3], [2, 18, 21, 18], [25, 18, 21, 18]],
		retreat: [[2, 2, 44, 10], [2, 14, 32, 4], [2, 22, 44, 6], [2, 30, 44, 6]],
		simple: [[2, 2, 26, 3], [2, 9, 9, 9], [14, 11, 32, 3], [2, 22, 9, 9], [14, 24, 32, 3]],
		busy: [[2, 2, 44, 5], [2, 10, 44, 7], [2, 18, 44, 7], [2, 26, 44, 7]],
		tech: [[2, 2, 14, 8], [17, 2, 14, 8], [32, 2, 14, 8], [2, 14, 44, 3], [2, 20, 21, 3], [25, 20, 21, 3], [2, 26, 21, 3], [25, 26, 21, 3]]
	};
	let { name }: { name: ThemeName } = $props();
</script>

<svg viewBox="0 0 48 38" aria-hidden="true">
	{#each blocks[name] as [x, y, width, height]}<rect {x} {y} {width} {height} />{/each}
</svg>

<style>
	svg {
		flex: none;
		inline-size: calc(var(--space-6) * 2);
		fill: var(--color-border-input);
	}
</style>
