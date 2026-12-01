<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import ApprovalPanel, { type Approval } from '#lib/meals/ApprovalPanel.svelte';
	import { when } from '#lib/meals/approvals.ts';
	import Button from '#lib/ui/Button.svelte';
	import Section from '#lib/ui/Section.svelte';

	// The food requests that wait for this owner or manager. The section shows only when there is one.
	let { count = $bindable(0), onchange }: { count?: number; onchange?: () => void } = $props();
	let rows = $state<Approval[]>([]);
	let failed = $state('');
	let opened = $state<Approval | null>(null);

	async function load() {
		try {
			rows = (await api.get<{ approvals?: Approval[] }>('/api/meals/approvals'))?.approvals ?? [];
			failed = '';
		} catch (e) {
			failed = errorText(e);
		}
		count = rows.length;
	}
	onMount(() => {
		load();
		const timer = setInterval(load, 20_000);
		return () => clearInterval(timer);
	});

	const title = (a: Approval) =>
		a.kind === 'purchase' ? t(`meals.approval.title.${a.figures.rule}`) : t(`meals.approval.title.${a.kind}`, { name: a.figures.name });
</script>

{#if rows.length || failed}
	<Section title={t('meals.approval.section', { n: rows.length })}>
		{#if failed}
			<p class="failed" role="alert">{failed}</p>
			<Button variant="secondary" onclick={load}>{t('common.retry')}</Button>
		{/if}
		<ul>
			{#each rows as a (a.id)}
				<li>
					<span class="what"><b>{title(a)}</b><span class="muted">{t('meals.approval.decide', { when: when(a.decideBy) })}</span></span>
					<Button variant="secondary" onclick={() => (opened = a)}>{t('meals.approval.review')}<span class="visually-hidden">: {title(a)}</span></Button>
				</li>
			{/each}
		</ul>
	</Section>
{/if}

{#if opened}
	<ApprovalPanel
		approval={opened}
		title={title(opened)}
		onclose={() => (opened = null)}
		ondone={() => {
			opened = null;
			load();
			onchange?.();
		}}
	/>
{/if}

<style>
	ul { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: var(--space-2); }
	li { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: var(--gap-related); }
	.what { display: flex; flex-direction: column; min-inline-size: 0; }
	.muted { color: var(--color-text-muted); }
	.failed { margin: 0; color: var(--color-status-danger-fg); }
</style>
