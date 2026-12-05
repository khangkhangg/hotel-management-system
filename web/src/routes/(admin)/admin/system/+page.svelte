<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Sweeper = { name: string; every: string; since: string; lastRun: string | null };
	type Health = { version: string; migrations: { applied: number; latest: number }; sweepers: Sweeper[] };
	let health = $state<Health | null>(null);
	let error = $state('');
	let asking = $state(false);
	let done = $state('');
	const columns = [
		{ id: 'name', label: t('admin.name'), value: (s: Sweeper) => s.name, priority: 'main' as const },
		{ id: 'every', label: t('admin.every'), value: (s: Sweeper) => s.every },
		{ id: 'since', label: t('admin.since'), value: (s: Sweeper) => s.since.slice(0, 16).replace('T', ' ') },
		{ id: 'lastRun', label: t('admin.lastRun'), value: (s: Sweeper) => (s.lastRun ? s.lastRun.slice(0, 16).replace('T', ' ') : t('admin.notYet')) },
	];
	onMount(async () => {
		try {
			health = await api.get<Health>('/api/admin/health');
		} catch (e) {
			error = errorText(e);
		}
	});
	async function reseed() {
		asking = false;
		try {
			await api.post('/api/admin/demo/reseed');
			done = t('admin.reseedDone');
			error = '';
		} catch (e) {
			error = errorText(e);
		}
	}
</script>

<PageHeader title={t('admin.navSystem')} note={t('admin.systemNote')} />
{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
{#if done}<p class="notice" role="status">{done}</p>{/if}
{#if health}
	<Section title={t('admin.versionTitle')}>
		<dl class="facts">
			<dt>{t('admin.version')}</dt>
			<dd>{health.version}</dd>
			<dt>{t('admin.migrations')}</dt>
			<dd>{t('admin.migrationsValue', { applied: health.migrations.applied, latest: health.migrations.latest })}</dd>
		</dl>
	</Section>
	<Section title={t('admin.sweepers')} note={t('admin.sweepersNote')}>
		<DataTable labelled label={t('admin.sweepers')} rows={health.sweepers} {columns} rowKey={(s) => s.name} />
	</Section>
{/if}
<Section title={t('admin.demo')} note={t('admin.demoNote')}>
	<div><Button variant="secondary" onclick={() => (asking = true)}>{t('admin.reseed')}</Button></div>
</Section>
<Dialog title={t('admin.reseedAsk')} bind:open={asking} onclose={() => (asking = false)}>
	<p>{t('admin.reseedEffect')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (asking = false)}>{t('admin.keep')}</Button>
		<Button onclick={reseed}>{t('admin.reseedNow')}</Button>
	{/snippet}
</Dialog>

<style>
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--gap-related) var(--gap-group);
		margin: 0;
		font: var(--font-body);
	}
	dt {
		color: var(--color-text-muted);
	}
	dd {
		margin: 0;
	}
</style>
