<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import type { StepId } from './steps.ts';

	let { skipped, goto: jump }: { skipped: StepId[]; goto: (step: StepId) => void } = $props();

	export async function save(): Promise<void> {}
</script>

{#if skipped.length === 0}
	<p class="muted" role="status">{t('welcome.golive.ready')}</p>
{:else}
	<p class="muted">{t('welcome.golive.missing')}</p>
	<ul class="missing">
		{#each skipped as id (id)}
			<li>
				<span>{t(`welcome.step.${id}`)}</span>
				<Button variant="quiet" onclick={() => jump(id)}>{t('welcome.golive.fix')}<span class="visually-hidden">: {t(`welcome.step.${id}`)}</span></Button>
			</li>
		{/each}
	</ul>
{/if}
<p class="muted">{t('welcome.golive.later')}</p>

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	.missing {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
</style>
