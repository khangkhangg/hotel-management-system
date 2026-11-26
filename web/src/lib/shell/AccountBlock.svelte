<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';

	let { name, role, onsignout, compact = false, onexpand }: { name: string; role: string; onsignout: () => void; compact?: boolean; onexpand?: () => void } = $props();
	const initials = $derived(name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0].toLocaleUpperCase()).join(''));
</script>

{#if compact}
	<button type="button" class="avatar" onclick={onexpand}><span aria-hidden="true">{initials}</span><span class="visually-hidden">{name}</span></button>
{:else}
	<div class="account">
		<span class="avatar" aria-hidden="true">{initials}</span>
		<span class="who"><strong>{name}</strong><small>{role}</small></span>
		<Button variant="quiet" onclick={onsignout}>{t('topbar.signOut')}</Button>
	</div>
{/if}

<style>
	.account {
		display: grid;
		grid-template-columns: auto 1fr auto;
		align-items: center;
		gap: var(--gap-related);
	}
	.avatar {
		border: 0;
		display: grid;
		place-items: center;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-full);
		background: var(--color-action-wash);
		color: var(--color-action-ink);
		font: var(--font-label);
	}
	.who {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	strong {
		font: var(--font-body-strong);
		color: var(--color-text);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	small {
		font: var(--font-caption);
		color: var(--color-text-subtle);
	}
</style>
