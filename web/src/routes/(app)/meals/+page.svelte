<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import MealTimesPanel from '#lib/meals/MealTimesPanel.svelte';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let times = $state(false);
	const setup = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
</script>

<svelte:head><title>{t('meals.today.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('meals.today.title')}>
	{#snippet secondary()}{#if setup}<Button variant="secondary" icon="clock" onclick={() => (times = true)}>{t('meals.times.title')}</Button>{/if}{/snippet}
</PageHeader>
<EmptyState title={t('meals.today.empty')} text={t('meals.today.emptyText')} />
{#if setup}<MealTimesPanel bind:open={times} />{/if}
