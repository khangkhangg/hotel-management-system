<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	type Column = { id: string; label: string; value: (row: T) => string; priority?: 'main' | 'status' | 'detail' | 'extra'; align?: 'start' | 'end'; sortable?: boolean; hideLabel?: boolean };
	type Props = {
		label: string;
		rows: T[];
		columns: Column[];
		rowKey: (row: T) => string;
		onopen?: (row: T) => void;
		sortBy?: string;
		sortDir?: 'asc' | 'desc';
		onsort?: (id: string) => void;
		marked?: string;
		empty?: Snippet;
		cell?: Snippet<[T, Column]>;
		flush?: boolean; labelled?: boolean; noHead?: boolean;
	};
	let { label, rows, columns, rowKey, onopen, sortBy, sortDir = 'asc', onsort, marked, empty, cell, flush = false, labelled = false, noHead = false }: Props = $props();
</script>

{#if rows.length === 0}
	{#if empty}<div class="empty">{@render empty()}</div>{/if}
{:else}
	<div class="wrap" data-flush={flush ? 'true' : undefined}>
		<table aria-label={label}>
			<thead class:quiet-head={noHead}>
				<tr>
					{#each columns as column (column.id)}
						<th scope="col" data-priority={column.priority ?? 'detail'} data-align={column.align ?? 'start'} aria-sort={sortBy === column.id ? (sortDir === 'asc' ? 'ascending' : 'descending') : undefined}>
							{#if column.sortable}
								<button type="button" onclick={() => onsort?.(column.id)}>
									{column.label}
									{#if sortBy === column.id}<Icon name={sortDir === 'asc' ? 'up' : 'down'} />{/if}
								</button>
							{:else if column.hideLabel}
								<span class="visually-hidden">{column.label}</span>
							{:else}
								{column.label}
							{/if}
						</th>
					{/each}
				</tr>
			</thead>
			<tbody>
				{#each rows as row (rowKey(row))}
					<!-- A tap anywhere on the row opens it (design system List 3); the name button stays for the keyboard. -->
				<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
				<tr data-marked={marked === rowKey(row) ? 'true' : undefined} data-openable={onopen ? 'true' : undefined} onclick={(e) => onopen && !(e.target as Element).closest('button, a, input, select, textarea') && onopen(row)}>
						{#each columns as column (column.id)}
				<td data-priority={column.priority ?? 'detail'} data-align={column.align ?? 'start'} data-action={column.hideLabel ? 'true' : undefined} data-label={labelled && column.priority !== 'main' && !column.hideLabel ? column.label : undefined}>
								{#if column.priority === 'main' && onopen}
									<button type="button" class="open" onclick={() => onopen(row)}>{column.value(row)}</button>
								{:else if cell}
									{@render cell(row, column)}
								{:else}
									{column.value(row)}
								{/if}
							</td>
						{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{/if}

<style>
	.wrap {
		position: relative; /* keeps the visually hidden header labels inside the scroll box, so they cannot widen the page */
		overflow-x: auto;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.wrap[data-flush='true'] {
		border: 0;
		border-radius: 0;
		background: transparent;
	}
	table {
		inline-size: 100%;
		border-collapse: collapse;
		font: var(--font-body);
		color: var(--color-text);
	}
	th {
		position: sticky;
		inset-block-start: 0;
		padding: var(--space-2) var(--space-3);
		background: var(--color-surface-muted);
		border-block-end: var(--border-width) solid var(--color-border);
		font: var(--font-label);
		color: var(--color-text-subtle);
		text-align: start;
	}
	td {
		overflow-wrap: anywhere; /* one long unbroken name must not push the row's buttons out */
		block-size: var(--row-height);
		padding: var(--space-2) var(--space-3);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	tbody tr:last-child td {
		border-block-end: 0;
	}
	[data-align='end'] {
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	th button,
	td {
		overflow-wrap: anywhere; /* a long name wraps in its cell, it does not widen the page */
	}
	.open {
		overflow-wrap: anywhere;
		max-inline-size: 100%;
		text-align: start;
		display: inline-flex;
		align-items: center;
		gap: var(--gap-tight);
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.open {
		font: var(--font-body-strong);
	}
	th button:focus-visible,
	.open:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	@media (width < 1024px) {
		.open {
			min-block-size: var(--control-height);
			min-inline-size: var(--control-height);
		}
	}
	/* a hidden header name at the end of a row would otherwise hang 1px past the table */
	th[data-align='end'] .visually-hidden { margin-inline-start: calc(-1 * var(--size-hidden)); }
	/* numbers and short labels at the end of a row stay on one line, so "Not set" never breaks in two */
	@media (width >= 640px) {
		th[data-align='end'],
		td[data-align='end'] {
			white-space: nowrap;
		}
	}
	tr[data-marked='true'] td {
		background: var(--color-row-marked);
	}
	@media (hover: hover) {
		tbody tr:hover td {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	/* 36 px in a table only on a desktop; tablet is touch and keeps 44 px (design-system.md 2). */
	tr[data-openable='true'] {
		cursor: pointer;
	}
	/* Design system, Screen sizes: the name that opens a row is a control, 44px below 1024px and 36px above */
	.open {
		min-block-size: var(--control-height-compact);
	}
	@media not all and (min-width: 1024px) {
		.open {
			min-block-size: var(--control-height);
		}
	}
	@media (min-width: 1024px) {
		td :global(.button.button) {
			min-block-size: var(--control-height-compact);
			block-size: var(--control-height-compact);
		}
	}
	/* a table under another one with the same columns shows its header row at no height: screen readers still read it and the column widths stay */
	.quiet-head th {
		block-size: 0;
		padding: 0;
		border: 0;
		overflow: hidden;
		font-size: 0;
		line-height: 0;
	}
	.empty {
		padding: var(--space-2) 0;
	}
	@media (width < 1024px) {
		[data-priority='extra'] {
			display: none;
		}
	}
	@media (width < 640px) {
		.wrap { overflow-x: hidden; }
		thead {
			position: absolute;
			inline-size: var(--border-width);
			block-size: var(--border-width);
			overflow: hidden;
			clip-path: inset(50%);
		}
		tbody tr {
			display: grid;
			grid-template-columns: 1fr auto auto;
			align-items: center;
			padding: var(--space-1) var(--space-3);
			border-block-end: var(--border-width) solid var(--color-divider);
		}
		td {
			block-size: auto;
			padding: var(--space-1) 0;
			border: 0;
		}
		td[data-priority='main'] {
			grid-column: 1;
			padding-block-end: 0; /* the line under the name sits 4 px below it */
		}
		.open {
			min-block-size: var(--control-height);
		}
		td[data-priority='status'] {
			grid-column: 2;
			grid-row: 1;
		}
		td[data-priority][data-action] {
			grid-column: 1 / -1;
			grid-row: auto;
			padding-block-start: var(--space-2);
		}
		td[data-action]:not(:has(button, a)) {
			display: none;
		}
		/* a row with a button gives its name the whole first line, so a long name is not squeezed beside the status and button */
		tr:has(td[data-action]) td[data-priority='main'] {
			grid-column: 1 / -1;
			grid-row: 1;
		}
		tr:has(td[data-action]) td[data-priority='status'] {
			grid-column: 1;
			grid-row: 2;
			justify-self: start;
		}
		tr:has(td[data-action]) td[data-priority][data-action] {
			grid-column: 2 / -1;
			grid-row: 2;
		}
		/* two or more buttons take a line of their own under the rest of the row */
		tr:has(td[data-action] :global(.button) ~ :global(.button)) td[data-priority][data-action] {
			grid-column: 1 / -1;
			grid-row: auto;
		}
		/* no status cell: the name and its one button share the first line */
		tr:has(td[data-action]):not(:has(td[data-priority='status'])) td[data-priority='main'] {
			grid-column: 1;
		}
		tr:has(td[data-action]):not(:has(td[data-priority='status'])) td[data-priority][data-action] {
			grid-column: 2;
			grid-row: 1;
			padding-block-start: 0;
		}
		/* a row's worded buttons go under its text, full width; an icon button stays where it is */
		tbody tr:has(td[data-action] :global(.button:not(.icon-only))) td[data-priority][data-action] { order: 1; grid-column: 1 / -1; grid-row: auto; justify-self: stretch; padding-block-start: var(--space-2); }
		tbody tr:has(td[data-action] :global(.button:not(.icon-only))) td[data-priority='main'] { grid-column: 1; }
		td[data-action] :global(.row-actions:has(.button:not(.icon-only))) { display: grid; grid-auto-flow: column; grid-auto-columns: 1fr; }
		tbody tr:last-child { border-block-end: 0; }
		/* a dash says nothing on a card with no column headers */
		td :global(.no-value) {
			display: none;
		}
		td[data-priority='detail']:empty {
			display: none;
		}
		/* labelled: a phone row has no header, so each value names itself */
		td[data-label][data-priority='detail']:not(:empty) {
			display: flex;
			justify-content: flex-start; /* a text value sits next to its label; a figure (align end) goes to the far edge */
			gap: var(--gap-group);
		}
		td[data-label][data-priority='detail'][data-align='end']:not(:empty) { justify-content: space-between; }
	td[data-label][data-priority]::before {
			content: attr(data-label) ': ';
			color: var(--color-text-muted);
		}
		td[data-priority='detail'] {
			grid-column: 1 / -1;
			padding-block: 0; /* the line sits right under the name */
			color: var(--color-text-muted);
		}
		td[data-priority='detail'][data-align] {
			text-align: start;
		}
		td[data-priority='detail']::before {
			content: attr(data-label);
			color: var(--color-text-subtle);
			font: var(--font-caption);
		}
	}
</style>
