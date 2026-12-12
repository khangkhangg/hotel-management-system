<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import type { Member, Now } from '#lib/team/team.ts';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	// Who works today, from the duty roster (Now.today). People who are off or in the office are named in one line.
	let { now }: { now: Now } = $props();

	const hhmm = (at?: string) => (at ? new Date(at).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }) : '');
	// A shift that began on an earlier day says which day, so "Since 18:50" is never a guess.
	const when = (at?: string) => (at && new Date(at).toDateString() !== new Date().toDateString() ? `${formatDay(new Date(at).toLocaleDateString('en-CA'))} ${hhmm(at)}` : hhmm(at));
	const since = (m: Member) => (m.status === 'starts' ? t('today.starts', { time: hhmm(m.at) }) : m.status === 'on_shift' ? t('today.since', { time: when(m.at) }) : '');
	// Role and start time share one quiet line, so a person is the name, a badge and one line.
	const roleSince = (m: Member) => `${roleLabels[m.role as Role] ?? m.role} · ${since(m)}`;
	const columns = [
		{ id: 'person', label: t('today.col.person'), value: (m: Member) => m.name, priority: 'main' as const },
		{ id: 'role', label: t('today.col.role'), value: roleSince, priority: 'detail' as const },
		{ id: 'status', label: t('today.col.status'), value: (m: Member) => m.status, priority: 'status' as const }
	];
</script>

{#if now.today.length}
	<Section title={t('today.workingTitle', { count: now.today.length })}>
		<DataTable label={t('today.workingTitle', { count: now.today.length })} rows={now.today} rowKey={(m) => m.id} {columns}>
			{#snippet cell(m, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={m.status === 'on_shift' ? 'success' : 'neutral'}>{m.status === 'on_shift' ? t('today.onShift') : t('today.notClockedIn')}</StatusBadge>
				{:else}
					{column.value(m)}
				{/if}
			{/snippet}
		</DataTable>
		{#if now.off.length || now.office.length}
			<p class="muted">
				{#if now.off.length}{t('today.offLine', { names: now.off.join(', ') })}{/if}
				{#if now.office.length}{t('today.officeLine', { names: now.office.join(', ') })}{/if}
			</p>
		{/if}
	</Section>
{/if}

<style>
	.muted { color: var(--color-text-muted); margin: 0; }
</style>
