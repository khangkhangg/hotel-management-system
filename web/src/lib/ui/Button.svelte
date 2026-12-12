<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from './Icon.svelte';

	type Props = {
		variant?: 'primary' | 'secondary' | 'quiet' | 'danger';
		type?: 'button' | 'submit';
		form?: string;
		icon?: IconName;
		iconOnly?: boolean;
		block?: boolean;
		disabled?: boolean; busy?: boolean;
		href?: string; reason?: string;
		onclick?: (event: MouseEvent) => void;
		children: Snippet;
	};
	let { variant = 'primary', type = 'button', form, icon, iconOnly = false, block = false, disabled = false, busy = false, href, reason, onclick, children }: Props = $props();
	const rid = $props.id();
</script>

{#snippet inner()}
	{#if icon}<Icon name={icon} />{/if}
	<span class:visually-hidden={iconOnly}>{@render children()}</span>
{/snippet}

{#snippet control()}
	{#if href}
		<a class="button {variant}" class:block class:icon-only={iconOnly} {href}>{@render inner()}</a>
	{:else}
		<button {type} {form} class="button {variant}" class:block class:icon-only={iconOnly} disabled={disabled || busy} aria-busy={busy || undefined} aria-describedby={reason && disabled ? rid : undefined} {onclick}>{@render inner()}</button>
	{/if}
{/snippet}

{#if reason && disabled}
	<span class="reasoned" class:block>{@render control()}<small id={rid}>{reason}</small></span>
{:else}
	{@render control()}
{/if}

<style>
	.button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--gap-related);
		box-sizing: border-box;
		min-inline-size: var(--control-height);
		min-block-size: var(--control-height);
		padding-inline: var(--pad-control-x);
		border: var(--border-width) solid transparent;
		border-radius: var(--radius-control);
		font: var(--font-control);
		white-space: nowrap;
		text-decoration: none;
		cursor: pointer;
	}
	.block {
		inline-size: 100%;
		white-space: normal; /* a full-width button wraps a long label instead of widening the page */
		text-align: center;
	}
	.icon-only {
		padding-inline: 0;
	}
	.visually-hidden {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.primary {
		background: var(--color-action);
		border-color: var(--color-action);
		color: var(--color-action-text);
	}
	.secondary {
		background: var(--color-button-secondary-bg);
		border-color: var(--color-border-button);
		color: var(--color-text);
	}
	.danger {
		background: var(--color-surface, transparent);
		border-color: var(--color-status-danger-border);
		color: var(--color-status-danger-fg);
	}
	.quiet {
		background: transparent;
		color: var(--color-text);
	}


	.reasoned {
		display: inline-flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.reasoned.block {
		display: flex;
	}

	.reasoned small {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	/* Colour moves only on hover, so a button that turns enabled shows its full colour at once. */
	@media (hover: hover) {
		.button:hover:not(:disabled) {
			transition:
				background-color var(--duration-fast) var(--ease-out),
				border-color var(--duration-fast) var(--ease-out);
		}
		.primary:hover:not(:disabled) {
			background: var(--color-action-hover);
			border-color: var(--color-action-hover);
		}
		.secondary:hover:not(:disabled) {
			background: var(--color-button-secondary-bg-hover);
			border-color: var(--color-border-button-hover);
		}
		.danger:hover:not(:disabled) {
			background: var(--color-status-danger-bg);
		}
		.quiet:hover:not(:disabled) {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.button:disabled {
		background: var(--color-disabled-bg);
		border-color: var(--color-disabled-border);
		color: var(--color-disabled-text);
		cursor: not-allowed;
	}
	.button[aria-busy='true']::before {
		content: '';
		inline-size: var(--space-4);
		block-size: var(--space-4);
		border: var(--border-width-strong) solid currentColor;
		border-block-start-color: transparent;
		border-radius: 50%;
		animation: spin var(--duration-skeleton) linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(1turn);
		}
	}
</style>
