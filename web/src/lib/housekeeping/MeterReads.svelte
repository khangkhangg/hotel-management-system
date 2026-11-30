<script lang="ts">
	// Housekeeping's reading list. It never carries a guest or a price.
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { amount, type Meter } from './meters.ts';

	type Room = { roomId: string; roomNumber: string; meters: Meter[] };
	let canRecord = $state(false);
	let list = $state<Room[]>([]);
	async function load() {
		// shortcut: readings are not kept for offline use, add them to the offline queue when staff read meters without signal.
		const r = await api.get<{ canRecord: boolean; rooms: Room[] }>('/api/meter-reads').catch(() => null);
		canRecord = !!r?.canRecord;
		list = r?.rooms ?? [];
	}
	$effect(() => void load());

	const canReplace = $derived(['owner', 'manager'].includes(session.effectiveRole ?? ''));
	let open = $state(false);
	let room = $state<Room | null>(null);
	let typed = $state<Record<string, string>>({});
	let replaced = $state<Record<string, boolean>>({});
	let old = $state<Record<string, string>>({});
	let problem = $state('');
	let busy = $state(false);

	const number = (text = '') => text.trim().replace(',', '.');
	const filled = $derived(room?.meters.filter((m) => number(typed[m.id])) ?? []);
	function start(r: Room) {
		room = r;
		typed = {};
		replaced = {};
		old = {};
		problem = '';
		open = true;
	}
	const used = (m: Meter) => {
		const units = Number(number(typed[m.id])) - Number(m.value);
		return m.value && number(typed[m.id]) && !replaced[m.id] && units >= 0 ? amount(units) : '';
	};
	async function save(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		problem = '';
		try {
			for (const m of filled) {
				const body = { value: number(typed[m.id]), ...(replaced[m.id] ? { replaced: true, oldFinal: number(old[m.id]) } : {}) };
				await api.post(`/api/meters/${m.id}/readings`, body);
				typed[m.id] = '';
			}
			open = false;
			toasts.show(t('meters.saved'));
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
			await load();
		}
	}
</script>

{#if list.length}
	<section class="stack-tight" aria-label={t('meters.read')}>
		<h2>{t('meters.readCount', { n: list.length })}</h2>
		<ul class="reads">
			{#each list as r (r.roomId)}
				<li>
					<strong>{r.roomNumber}</strong>
					<span class="what">{r.meters.map((m) => t(`meters.kind.${m.kind}`)).join(', ')}</span>
					{#if canRecord}<Button variant="secondary" onclick={() => start(r)}>{t('meters.read')} <span class="visually-hidden">{r.roomNumber}</span></Button>{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}

<SidePanel title={t('rooms.roomN', { n: room?.roomNumber ?? '' })} bind:open dirty={open && filled.length > 0}>
	{#if open && room}
		<form id="reading-form" class="stack" onsubmit={save}>
			{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
			{#each room.meters as m (m.id)}
				{@const kind = t(`meters.kind.${m.kind}`)}
				<div class="meter">
					<Field label={t('meters.reading', { kind, unit: m.unit })} inputmode="decimal" bind:value={() => typed[m.id] ?? '', (v) => (typed[m.id] = v)} />
					<small>{m.value ? t('meters.last', { value: amount(m.value), unit: m.unit, day: formatDay(m.readOn) }) : t('meters.first')}</small>
					{#if used(m)}<span>{t('meters.used', { units: used(m), unit: m.unit })}</span>{/if}
					{#if canReplace && m.value}
						<Checkbox label={t('meters.replaced', { kind })} bind:checked={() => !!replaced[m.id], (v) => (replaced[m.id] = v)} />
						{#if replaced[m.id]}<Field label={t(`meters.oldFinal.${m.kind}`)} inputmode="decimal" bind:value={() => old[m.id] ?? '', (v) => (old[m.id] = v)} />{/if}
					{/if}
				</div>
			{/each}
		</form>
	{/if}
	{#snippet actions()}<Button type="submit" form="reading-form" disabled={busy || !filled.length}>{t('meters.save')}</Button>{/snippet}
</SidePanel>

<style>
	.reads {
		margin: 0;
		padding: 0;
		list-style: none;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--space-2) var(--space-3);
	}
	li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.what {
		flex: 1;
		color: var(--color-text-muted);
	}
	.stack,
	.meter {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.meter {
		gap: var(--gap-tight);
	}
	small {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
