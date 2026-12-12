import { fireEvent, render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { createRawSnippet, type Component } from 'svelte';
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import AlertList from './AlertList.svelte';
import Checkbox from './Checkbox.svelte';
import Dialog from './Dialog.svelte';
import Select from './Select.svelte';
import Button from './Button.svelte';
import Field from './Field.svelte';
import FieldUnsetHarness from './FieldUnsetHarness.svelte';
import HoverCard from './HoverCard.svelte';
import Icon, { iconNames } from './Icon.svelte';
import PageHeader from './PageHeader.svelte';
import Segmented from './Segmented.svelte';
import SidePanel from './SidePanel.svelte';
import SearchBox from './SearchBox.svelte';
import FilterChips from './FilterChips.svelte';
import EmptyState from './EmptyState.svelte';
import Choice from './Choice.svelte';
import SkeletonRows from './SkeletonRows.svelte';
import OccupancyBars from './OccupancyBars.svelte';
import Toaster from './Toaster.svelte';
import { toasts } from './toast.svelte.ts';
import DataTable from './DataTable.svelte';
import StatTile from './StatTile.svelte';
import StatusBadge from './StatusBadge.svelte';

const text = (t: string) => createRawSnippet(() => ({ render: () => `<span>${t}</span>` }));

describe('Button', () => {
	test('icon-only button has an accessible name', () => {
		render(Button, { icon: 'close', iconOnly: true, children: text('Close chat') });
		expect(screen.getByRole('button', { name: 'Close chat' })).toBeInTheDocument();
	});
	test('a button with an href is a link', () => {
		render(Button, { href: '/book', children: text('Book a room') });
		expect(screen.getByRole('link', { name: 'Book a room' })).toHaveAttribute('href', '/book');
	});
	test('a disabled button cannot be pressed', async () => {
		const onclick = vi.fn();
		render(Button, { disabled: true, onclick, children: text('Sold out') });
		await userEvent.click(screen.getByRole('button', { name: 'Sold out' }));
		expect(onclick).not.toHaveBeenCalled();
	});
	test('an enabled button calls onclick once', async () => {
		const onclick = vi.fn();
		render(Button, { onclick, children: text('Check in') });
		await userEvent.click(screen.getByRole('button', { name: 'Check in' }));
		expect(onclick).toHaveBeenCalledTimes(1);
	});
});

describe('Icon', () => {
	test('every icon name resolves to an svg', () => {
		for (const name of iconNames) {
			const { container, unmount } = render(Icon, { name });
			expect(container.querySelector('svg'), name).not.toBeNull();
			unmount();
		}
	});
	test('an icon is hidden from screen readers', () => {
		const { container } = render(Icon, { name: 'check' });
		expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
	});
});

describe('Segmented', () => {
	test('a label names the group for a screen reader', () => {
		render(Segmented, { options: [{ id: 'a', label: 'Amount' }, { id: 'b', label: 'Months' }], value: 'a', label: 'Deposit given as' });
		expect(screen.getByRole('group', { name: 'Deposit given as' })).toBeInTheDocument();
	});

	const options = [
		{ id: 'frontdesk', label: 'Front desk' },
		{ id: 'revenue', label: 'Revenue' },
		{ id: 'owner', label: 'Owner' }
	];
	test('long labels or the chips flag lay the choices out as wrapping chips', () => {
		const long = [{ id: 'a', label: 'Deluxe River View' }, { id: 'b', label: 'Riverside Suite' }, { id: 'c', label: 'Standard City View' }];
		const { container, unmount } = render(Segmented, { options: long, value: 'a' });
		expect(container.querySelector('.segmented.many')).not.toBeNull();
		unmount();
		const short = render(Segmented, { options, value: 'frontdesk' });
		expect(short.container.querySelector('.segmented.many')).toBeNull();
		short.unmount();
		expect(render(Segmented, { options, value: 'frontdesk', chips: true }).container.querySelector('.segmented.chips')).not.toBeNull();
	});
	test('marks the chosen option and follows a click', async () => {
		render(Segmented, { options, value: 'frontdesk' });
		expect(screen.getByRole('button', { name: 'Front desk' })).toHaveAttribute('aria-pressed', 'true');
		await userEvent.click(screen.getByRole('button', { name: 'Revenue' }));
		expect(screen.getByRole('button', { name: 'Revenue' })).toHaveAttribute('aria-pressed', 'true');
		expect(screen.getByRole('button', { name: 'Front desk' })).toHaveAttribute('aria-pressed', 'false');
		expect(screen.getByRole('button', { name: 'Owner' })).toHaveAttribute('aria-pressed', 'false');
	});
	test('calls onchange with the id', async () => {
		const onchange = vi.fn();
		render(Segmented, { options, value: 'frontdesk', onchange });
		await userEvent.click(screen.getByRole('button', { name: 'Owner' }));
		expect(onchange).toHaveBeenCalledWith('owner');
	});
});

describe('Field', () => {
	test('a time field is 24 hour text, so it reads the same as the rest of the page on any device', () => {
		render(Field, { label: 'Cut-off', type: 'time', value: '18:00' });
		const input = screen.getByLabelText('Cut-off');
		expect(input).toHaveAttribute('type', 'text');
		expect(input).toHaveAttribute('placeholder', 'HH:MM');
		expect(input).toHaveAttribute('pattern', '([01][0-9]|2[0-3]):[0-5][0-9]');
		expect(input).toHaveAttribute('maxlength', '5');
	});
	test('shows its error and links it to the input', () => {
		render(Field, { label: 'Email', error: 'Enter an email address like name@example.com' });
		const input = screen.getByLabelText('Email');
		expect(input).toHaveAttribute('aria-invalid', 'true');
		const message = screen.getByText('Enter an email address like name@example.com');
		expect(input.getAttribute('aria-describedby')).toBe(message.id);
	});
	test('has no error attributes when there is no error', () => {
		render(Field, { label: 'Email' });
		const input = screen.getByLabelText('Email');
		expect(input).not.toHaveAttribute('aria-invalid');
		expect(input).not.toHaveAttribute('aria-describedby');
	});
	test('typing updates the value', async () => {
		render(Field, { label: 'Guests', type: 'number', value: '2' });
		const input = screen.getByLabelText('Guests') as HTMLInputElement;
		await userEvent.clear(input);
		await userEvent.type(input, '3');
		expect(input.value).toBe('3');
	});
	test('a field with a limit sets maxlength and shows a live counter from 80 percent', async () => {
		render(Field, { label: 'Fix note', value: '', maxlength: 100, rows: 3 });
		const box = screen.getByLabelText('Fix note') as HTMLTextAreaElement;
		expect(box).toHaveAttribute('maxlength', '100');
		expect(screen.queryByText(/of 100/)).toBeNull();
		await userEvent.click(box);
		await userEvent.paste('é'.repeat(85));
		const counter = screen.getByText('85 of 100');
		expect(counter).toHaveAttribute('aria-live', 'polite');
		expect(box.getAttribute('aria-describedby')).toContain(counter.id);
	});

	test('a field without a limit has no counter', () => {
		render(Field, { label: 'Name', value: 'x' });
		expect(screen.getByLabelText('Name')).not.toHaveAttribute('maxlength');
	});
});


describe('StatusBadge and StatTile', () => {
	test('a badge shows its word', () => {
		render(StatusBadge, { tone: 'success', children: text('Paid') });
		expect(screen.getByText('Paid')).toBeInTheDocument();
	});
	test('a tile reads label, value, change', () => {
		const { container } = render(StatTile, { label: 'Occupancy', value: '71', unit: '%', note: '+6 points vs October', tone: 'up' });
		const lines = [...container.querySelectorAll('[data-line]')].map((el) => el.textContent?.trim());
		expect(lines).toEqual(['Occupancy', '71%', '+6 points vs October']);
	});
});

describe('PageHeader', () => {
	test('has one heading, and the primary action sits in the primary slot', () => {
		render(PageHeader, { title: 'Calendar', note: '23 Nov to 6 Dec', primary: text('New booking') });
		expect(screen.getByRole('heading', { level: 1, name: 'Calendar' })).toBeInTheDocument();
		expect(screen.getByText('New booking')).toBeInTheDocument();
	});
});

describe('HoverCard', () => {
	beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: false }));
	afterEach(() => vi.useRealTimers());

	const trigger = createRawSnippet<[{ 'aria-describedby': string }]>((attrs) => ({
		render: () => `<button aria-describedby="${attrs()['aria-describedby']}">Amir Khan</button>`
	}));
	const props = { title: 'Amir Khan', lines: [{ label: 'Room', value: '103, Standard' }], trigger };

	test('does not open before 300 ms of hover and opens at 300 ms', async () => {
		const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
		render(HoverCard, props);
		await user.hover(screen.getByRole('button', { name: 'Amir Khan' }));
		vi.advanceTimersByTime(299);
		expect(screen.queryByRole('tooltip')).toBeNull();
		vi.advanceTimersByTime(1);
		expect(await screen.findByRole('tooltip')).toBeInTheDocument();
	});
	test('opens at once on focus, describes the trigger, and closes on Escape', async () => {
		const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
		render(HoverCard, props);
		await user.tab();
		const tip = await screen.findByRole('tooltip');
		expect(screen.getByRole('button', { name: 'Amir Khan' }).getAttribute('aria-describedby')).toBe(tip.id);
		expect(within(tip).getByText('103, Standard')).toBeInTheDocument();
		await user.keyboard('{Escape}');
		expect(screen.queryByRole('tooltip')).toBeNull();
	});
	test('leaving the trigger closes it', async () => {
		const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
		render(HoverCard, props);
		await user.hover(screen.getByRole('button', { name: 'Amir Khan' }));
		vi.advanceTimersByTime(300);
		await screen.findByRole('tooltip');
		await user.unhover(screen.getByRole('button', { name: 'Amir Khan' }));
		expect(screen.queryByRole('tooltip')).toBeNull();
	});
});

describe('AlertList', () => {
	const items = [
		{ id: 'a', level: 'urgent' as const, title: 'Expedia has not confirmed an update for 6 minutes', reason: 'Standard has 1 room left on Tue 24 Nov.', action: 'Stop sell on Expedia' },
		{ id: 'b', level: 'today' as const, title: 'Room 103 is not ready for a 14:00 arrival', reason: 'Amir Khan arrives in 2 hours.', action: 'Move up the cleaning list' }
	];
	test('calls onact with the id and removes the row', async () => {
		const onact = vi.fn();
		render(AlertList, { items, onact });
		expect(screen.getAllByRole('listitem')).toHaveLength(2);
		await userEvent.click(screen.getByRole('button', { name: 'Stop sell on Expedia' }));
		expect(onact).toHaveBeenCalledWith('a');
		expect(screen.getAllByRole('listitem')).toHaveLength(1);
	});
	test('dismiss removes the row and calls ondismiss, not onact', async () => {
		const onact = vi.fn();
		const ondismiss = vi.fn();
		render(AlertList, { items, onact, ondismiss });
		await userEvent.click(screen.getAllByRole('button', { name: 'Dismiss' })[1]);
		expect(ondismiss).toHaveBeenCalledWith('b');
		expect(onact).not.toHaveBeenCalled();
		expect(screen.getAllByRole('listitem')).toHaveLength(1);
	});
	test('an empty list says nothing needs attention', () => {
		render(AlertList, { items: [] });
		expect(screen.getByText('Nothing needs attention')).toBeInTheDocument();
	});
	test('the header counts the open items with the right plural', async () => {
		render(AlertList, { items });
		expect(screen.getByText(/2 items/)).toBeInTheDocument();
		await userEvent.click(screen.getAllByRole('button', { name: 'Dismiss' })[0]);
		expect(screen.getByText(/1 item(?!s)/)).toBeInTheDocument();
	});
});

describe('Button type', () => {
	test('a submit button has type submit, so Enter in a form sends it', () => {
		render(Button, { type: 'submit', children: text('Go') });
		expect(screen.getByRole('button', { name: 'Go' })).toHaveAttribute('type', 'submit');
	});

	test('a button is not a submit button unless asked', () => {
		render(Button, { children: text('Plain') });
		expect(screen.getByRole('button', { name: 'Plain' })).toHaveAttribute('type', 'button');
	});
});

describe('Checkbox', () => {
	test('is found by its label and toggles', async () => {
		render(Checkbox, { label: 'Trust this device for 30 days' });
		const box = screen.getByLabelText('Trust this device for 30 days');
		expect(box).not.toBeChecked();
		await userEvent.click(box);
		expect(box).toBeChecked();
	});
});

describe('Select', () => {
	const options = [
		{ id: 'a', label: 'Alpha' },
		{ id: 'b', label: 'Beta' }
	];

	test('is found by its label and reports a change', async () => {
		const onchange = vi.fn();
		render(Select, { label: 'Role', options, value: 'a', onchange });
		const select = screen.getByLabelText('Role');
		expect(select).toHaveValue('a');
		await userEvent.selectOptions(select, 'Beta');
		expect(onchange).toHaveBeenCalledWith('b');
	});

	test('can hide its label and still be named', () => {
		render(Select, { label: 'Property', options, value: 'a', hideLabel: true });
		expect(screen.getByRole('combobox', { name: 'Property' })).toBeInTheDocument();
	});
});

describe('Dialog', () => {
	test('shows its title and content when open, named by the title', () => {
		render(Dialog, { title: 'Invite user', open: true, children: text('Body text') });
		expect(screen.getByRole('dialog', { name: 'Invite user' })).toBeInTheDocument();
		expect(screen.getByText('Body text')).toBeInTheDocument();
	});

	test('the close button asks to close', async () => {
		const onclose = vi.fn();
		render(Dialog, { title: 'Invite user', open: true, onclose, children: text('Body') });
		await userEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(onclose).toHaveBeenCalled();
	});
});

describe('SidePanel', () => {
	test('is named by its title and shows its content', () => {
		render(SidePanel, { title: 'New promo code', open: true, children: text('Fields') });
		expect(screen.getByRole('dialog', { name: 'New promo code' })).toBeInTheDocument();
		expect(screen.getByText('Fields')).toBeInTheDocument();
	});

	test('only the dialog carries the title while the body does not scroll', () => {
		render(SidePanel, { title: 'New promo code', open: true, children: text('Fields') });
		expect(screen.queryByRole('region')).not.toBeInTheDocument();
		expect(screen.getAllByLabelText('New promo code')).toEqual([screen.getByRole('dialog')]);
	});

	test('a body that scrolls takes the focus under the title, without adding a landmark', async () => {
		vi.spyOn(Element.prototype, 'scrollHeight', 'get').mockReturnValue(500);
		render(SidePanel, { title: 'New promo code', open: true, children: text('Fields') });
		await vi.waitFor(() => expect(screen.getByRole('group', { name: 'New promo code' })).toHaveAttribute('tabindex', '0'));
		expect(screen.queryByRole('region')).not.toBeInTheDocument();
		vi.restoreAllMocks();
	});

	test('puts the cursor in the first field when it opens', async () => {
		const field = createRawSnippet(() => ({ render: () => '<input aria-label="Code" />' }));
		render(SidePanel, { title: 'New promo code', open: true, children: field });
		await vi.waitFor(() => expect(screen.getByLabelText('Code')).toHaveFocus());
	});

	test('on a touch screen the first field is not focused, so no keyboard or ring on arrival', async () => {
		vi.stubGlobal('matchMedia', () => ({ matches: false }));
		const field = createRawSnippet(() => ({ render: () => '<input aria-label="Code" />' }));
		render(SidePanel, { title: 'New promo code', open: true, children: field });
		await new Promise((r) => setTimeout(r, 20));
		expect(screen.getByLabelText('Code')).not.toHaveFocus();
		vi.unstubAllGlobals();
	});

	test('gives focus back to what opened it when it closes', async () => {
		const opener = document.createElement('button');
		document.body.append(opener);
		opener.focus();
		render(SidePanel, { title: 'New promo code', open: true, children: text('Fields') });
		await userEvent.click(screen.getByRole('button', { name: 'Close' }));
		await vi.waitFor(() => expect(opener).toHaveFocus());
		opener.remove();
	});

	test('closes at once when nothing was changed', async () => {
		const onclose = vi.fn();
		render(SidePanel, { title: 'New promo code', open: true, onclose, children: text('Fields') });
		await userEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(onclose).toHaveBeenCalledTimes(1);
	});

	test('asks before it throws away changes', async () => {
		const onclose = vi.fn();
		render(SidePanel, { title: 'New promo code', open: true, dirty: true, onclose, children: text('Fields') });
		await userEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(onclose).not.toHaveBeenCalled();
		expect(screen.getByText('Discard your changes?')).toBeInTheDocument();
		await userEvent.click(screen.getByRole('button', { name: 'Keep editing' }));
		expect(screen.queryByText('Discard your changes?')).not.toBeInTheDocument();
		await userEvent.click(screen.getByRole('button', { name: 'Close' }));
		await userEvent.click(screen.getByRole('button', { name: 'Discard' }));
		expect(onclose).toHaveBeenCalledTimes(1);
	});
});

describe('SearchBox', () => {
	test('reports what was typed once the person pauses', async () => {
		// The test moves the clock itself, so a busy machine cannot stretch the gap between two keys.
		vi.useFakeTimers();
		const onsearch = vi.fn();
		render(SearchBox, { label: 'Search guests', delay: 250, onsearch });
		const box = screen.getByRole('searchbox', { name: 'Search guests' });
		for (const value of ['l', 'la', 'lan']) {
			await fireEvent.input(box, { target: { value } });
			vi.advanceTimersByTime(249);
		}
		expect(onsearch).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(onsearch.mock.calls).toEqual([['lan']]);
		vi.useRealTimers();
	});

	test('shows its label as the placeholder so the box is not unnamed', () => {
		render(SearchBox, { label: 'Search guests' });
		expect(screen.getByRole('searchbox')).toHaveAttribute('placeholder', 'Search guests');
	});

	test('clears with one button that only shows when there is text', async () => {
		const onsearch = vi.fn();
		render(SearchBox, { label: 'Search guests', delay: 0, value: 'lan', onsearch });
		await userEvent.click(screen.getByRole('button', { name: 'Clear search' }));
		await vi.waitFor(() => expect(onsearch).toHaveBeenLastCalledWith(''));
		expect(screen.queryByRole('button', { name: 'Clear search' })).not.toBeInTheDocument();
	});
});

describe('FilterChips', () => {
	const chips = [
		{ id: 'status', label: 'Status: Paid' },
		{ id: 'staff', label: 'Staff: Lan' }
	];

	test('each active filter can be removed by name', async () => {
		const onremove = vi.fn();
		render(FilterChips, { chips, onremove, onclear: vi.fn() });
		await userEvent.click(screen.getByRole('button', { name: 'Remove Status: Paid' }));
		expect(onremove).toHaveBeenCalledWith('status');
	});

	test('Clear all shows from two filters up', async () => {
		const onclear = vi.fn();
		const { rerender } = render(FilterChips, { chips, onremove: vi.fn(), onclear });
		await userEvent.click(screen.getByRole('button', { name: 'Clear all' }));
		expect(onclear).toHaveBeenCalled();
		await rerender({ chips: [chips[0]], onremove: vi.fn(), onclear });
		expect(screen.queryByRole('button', { name: 'Clear all' })).not.toBeInTheDocument();
	});

	test('shows nothing when no filter is set', () => {
		const { container } = render(FilterChips, { chips: [], onremove: vi.fn(), onclear: vi.fn() });
		expect(container.querySelector('ul')).toBeNull();
	});
});

// DataTable is generic, so the test treats it as one that takes loose props.
const Table = DataTable as unknown as Component<Record<string, unknown>>;

describe('DataTable', () => {
	type Row = { id: string; name: string; status: string; total: string };
	const rows: Row[] = [
		{ id: 'a', name: 'Anna Lee', status: 'Paid', total: '120.00' },
		{ id: 'b', name: 'Ben Ho', status: 'Due', total: '80.00' }
	];
	const columns = [
		{ id: 'name', label: 'Guest', value: (r: Row) => r.name, priority: 'main' as const, sortable: true },
		{ id: 'status', label: 'Status', value: (r: Row) => r.status, priority: 'status' as const },
		{ id: 'total', label: 'Total', value: (r: Row) => r.total, align: 'end' as const, priority: 'extra' as const }
	];
	const base = { label: 'Stays', rows, columns, rowKey: (r: Row) => r.id };

	test('shows a header cell per column and a row per item', () => {
		render(Table, base);
		expect(screen.getByRole('table', { name: 'Stays' })).toBeInTheDocument();
		expect(screen.getAllByRole('columnheader')).toHaveLength(3);
		expect(screen.getAllByRole('row')).toHaveLength(3);
		expect(screen.getByText('Ben Ho')).toBeInTheDocument();
	});

	test('opening a row is one button in its main cell', async () => {
		const onopen = vi.fn();
		render(Table, { ...base, onopen });
		await userEvent.click(screen.getByRole('button', { name: 'Anna Lee' }));
		expect(onopen).toHaveBeenCalledWith(rows[0]);
	});

	test('a click anywhere on a row opens it, once, and a button inside the row keeps its own job', async () => {
		const onopen = vi.fn();
		const cell = createRawSnippet<[Row, { id: string }]>((row, column) => ({
			render: () => `<span>${column().id === 'status' ? `<button type="button">Act on ${row().name}</button>` : column().id === 'name' ? row().name : row().total}</span>`
		}));
		render(Table, { ...base, onopen, cell });
		await userEvent.click(screen.getByText('80.00'));
		expect(onopen).toHaveBeenCalledTimes(1);
		expect(onopen).toHaveBeenCalledWith(rows[1]);
		onopen.mockClear();
		await userEvent.click(screen.getByRole('button', { name: 'Act on Anna Lee' }));
		expect(onopen).not.toHaveBeenCalled();
	});

	test('a labelled table puts the column name on each value, for the phone layout that drops the header', () => {
		render(Table, { ...base, labelled: true });
		expect(screen.getByText('120.00').closest('td')).toHaveAttribute('data-label', 'Total');
		render(Table, base);
		expect(screen.getAllByText('80.00').pop()!.closest('td')).not.toHaveAttribute('data-label');
	});

	test('a labelled table leaves the row action without a name, so the button is not announced twice', () => {
		const withActions = [...columns, { id: 'actions', label: 'Actions', value: () => '', hideLabel: true }];
		const { container } = render(Table, { ...base, columns: withActions, labelled: true });
		expect(container.querySelector('td[data-action="true"]')).not.toHaveAttribute('data-label');
	});

	test('a sortable column is a button that says which way it sorts', async () => {
		const onsort = vi.fn();
		render(Table, { ...base, sortBy: 'name', sortDir: 'asc', onsort });
		expect(screen.getByRole('columnheader', { name: 'Guest' })).toHaveAttribute('aria-sort', 'ascending');
		await userEvent.click(screen.getByRole('button', { name: 'Guest' }));
		expect(onsort).toHaveBeenCalledWith('name');
		expect(screen.getByRole('columnheader', { name: 'Status' })).not.toHaveAttribute('aria-sort');
	});

	test('a cell of a hidden-label column is marked as the row action, so a phone keeps it on the first line', () => {
		const withActions = [...columns, { id: 'actions', label: 'Actions', value: () => '', hideLabel: true }];
		const { container } = render(Table, { ...base, columns: withActions });
		expect(container.querySelectorAll('td[data-action]')).toHaveLength(2);
	});

	test('a header with a hidden label is still named for screen readers', () => {
		const withActions = [...columns, { id: 'actions', label: 'Actions', value: () => '', hideLabel: true }];
		render(Table, { ...base, columns: withActions });
		const header = screen.getByRole('columnheader', { name: 'Actions' });
		expect(header.querySelector('.visually-hidden')).not.toBeNull();
	});

	test('a table inside a card drops its own border, so there is no card in a card', () => {
		const { container } = render(Table, { ...base, flush: true });
		expect(container.querySelector('.wrap')).toHaveAttribute('data-flush', 'true');
	});

	test('numbers align to the end', () => {
		render(Table, base);
		expect(screen.getByText('120.00').closest('td')).toHaveAttribute('data-align', 'end');
	});

	test('the saved row is marked', () => {
		render(Table, { ...base, marked: 'b' });
		expect(screen.getByText('Ben Ho').closest('tr')).toHaveAttribute('data-marked', 'true');
		expect(screen.getByText('Anna Lee').closest('tr')).not.toHaveAttribute('data-marked');
	});

	test('with no rows it shows the empty state and no table', () => {
		render(Table, { ...base, rows: [], empty: text('Nothing here yet') });
		expect(screen.getByText('Nothing here yet')).toBeInTheDocument();
		expect(screen.queryByRole('table')).not.toBeInTheDocument();
	});
});

describe('Toaster', () => {
	afterEach(() => toasts.clear());

	test('shows a message in a status region and removes it after its time', async () => {
		render(Toaster);
		toasts.show('The code is added.', { ms: 30 });
		expect(await screen.findByRole('status')).toHaveTextContent('The code is added.');
		await vi.waitFor(() => expect(screen.queryByText('The code is added.')).not.toBeInTheDocument());
	});

	test('Undo runs its action and closes the message', async () => {
		const run = vi.fn();
		render(Toaster);
		toasts.show('The code is removed.', { ms: 5000, undo: { label: 'Undo', run } });
		await userEvent.click(await screen.findByRole('button', { name: 'Undo' }));
		expect(run).toHaveBeenCalledTimes(1);
		expect(screen.queryByText('The code is removed.')).not.toBeInTheDocument();
	});

	test('a message with Undo stays 8 s, and hovering it keeps it', () => {
		vi.useFakeTimers();
		toasts.show('Moved.', { undo: { label: 'Undo', run: () => {} } });
		vi.advanceTimersByTime(7900);
		expect(toasts.items).toHaveLength(1);
		toasts.hold(toasts.items[0].id);
		vi.advanceTimersByTime(60000);
		expect(toasts.items).toHaveLength(1);
		toasts.release(toasts.items[0].id);
		vi.advanceTimersByTime(8100);
		expect(toasts.items).toHaveLength(0);
		vi.useRealTimers();
	});

	test('keeps at most 3 messages so they never pile up', async () => {
		render(Toaster);
		for (const m of ['one', 'two', 'three', 'four']) toasts.show(m, { ms: 5000 });
		await screen.findByText('four');
		expect(screen.queryByText('one')).not.toBeInTheDocument();
		expect(screen.getByText('two')).toBeInTheDocument();
	});
});

describe('EmptyState', () => {
	test('names what belongs here, says what to do, and offers the one action', () => {
		render(EmptyState, { title: 'No promo codes yet', text: 'A code takes money off a stay.', action: text('New code') });
		expect(screen.getByRole('heading', { name: 'No promo codes yet' })).toBeInTheDocument();
		expect(screen.getByText('A code takes money off a stay.')).toBeInTheDocument();
		expect(screen.getByText('New code')).toBeInTheDocument();
	});

	test('works without an action', () => {
		render(EmptyState, { title: 'Nothing here' });
		expect(screen.getByRole('heading', { name: 'Nothing here' })).toBeInTheDocument();
	});
});

describe('Choice', () => {
	const few = [
		{ id: 'a', label: 'Alpha' },
		{ id: 'b', label: 'Beta' }
	];
	const many = Array.from({ length: 6 }, (_, i) => ({ id: `o${i}`, label: `Option ${i}` }));

	test('shows 5 options or fewer as buttons you can see, under a label', async () => {
		const onchange = vi.fn();
		render(Choice, { label: 'Room type', options: few, value: 'a', onchange });
		expect(screen.getByRole('group', { name: 'Room type' })).toBeInTheDocument();
		await userEvent.click(screen.getByRole('button', { name: 'Beta' }));
		expect(onchange).toHaveBeenCalledWith('b');
	});

	test('shows more than 5 options as a dropdown', () => {
		render(Choice, { label: 'Room type', options: many, value: 'o0', onchange: vi.fn() });
		expect(screen.getByRole('combobox', { name: 'Room type' })).toBeInTheDocument();
	});

	test('four options with long labels become a dropdown, because they would not fit side by side', () => {
		const long = ['Bao Tran (Housekeeping)', 'Lan Vo (Front desk)', 'Tuan Le (Housekeeping)', 'Mai Pham (Manager)'].map((label, i) => ({ id: `p${i}`, label }));
		render(Choice, { label: 'On shift', options: long, value: 'p0', onchange: vi.fn() });
		expect(screen.getByRole('combobox', { name: 'On shift' })).toBeInTheDocument();
	});

	test('shows a single option as plain text, not a control', () => {
		render(Choice, { label: 'Rate plan', options: [{ id: 'f', label: 'Flexible' }], value: 'f', onchange: vi.fn() });
		expect(screen.getByText('Flexible')).toBeInTheDocument();
		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		expect(screen.queryByRole('button')).not.toBeInTheDocument();
	});
});

describe('Loading', () => {
	test('a stat tile that is loading holds its place and says it is loading', () => {
		render(StatTile, { label: 'In house', value: '0', note: 'tonight', loading: true });
		expect(screen.getByText('In house')).toBeInTheDocument();
		expect(screen.queryByText('0')).not.toBeInTheDocument();
		expect(screen.getByText('Loading')).toBeInTheDocument();
	});

	test('skeleton rows take the shape of the list and are announced once', () => {
		const { container } = render(SkeletonRows, { rows: 3 });
		expect(container.querySelectorAll('.bar')).toHaveLength(3);
		expect(screen.getAllByText('Loading')).toHaveLength(1);
	});

	test('a skeleton can take the shape of a table, a form or a set of cards, and says Loading once', () => {
		const table = render(SkeletonRows, { rows: 4, shape: 'table' }).container;
		expect(table.querySelector('[data-shape="table"]')).not.toBeNull();
		expect(table.querySelectorAll('.cell').length).toBeGreaterThan(8); // a header and the rows, each of several cells
		const form = render(SkeletonRows, { rows: 3, shape: 'form' }).container;
		expect(form.querySelectorAll('[data-shape="form"] .field')).toHaveLength(3);
		const cards = render(SkeletonRows, { rows: 3, shape: 'cards' }).container;
		expect(cards.querySelectorAll('[data-shape="cards"] .card')).toHaveLength(3);
		expect(screen.getAllByText('Loading')).toHaveLength(3);
	});
});

describe('OccupancyBars', () => {
	const nights = [
		{ date: '2026-11-26', booked: 1, total: 4, percent: 25 },
		{ date: '2026-11-27', booked: 4, total: 4, percent: 100 }
	];

	test('gives each night a bar and says its figures in words', () => {
		render(OccupancyBars, { label: 'Next 14 nights', nights });
		const list = screen.getByRole('list', { name: 'Next 14 nights' });
		expect(list.querySelectorAll('li')).toHaveLength(2);
		expect(screen.getByLabelText('Fri Nov 27: 4 of 4')).toBeInTheDocument();
	});

	test('has a short scale and a tooltip for each night', () => {
		const { container } = render(OccupancyBars, { label: 'Next 14 nights', nights });
		expect(container.querySelector('[data-part="scale"]')?.textContent).toBe('100%0');
		expect(screen.getByTitle('Fri Nov 27: 4 of 4')).toBeInTheDocument();
	});

	test('says an overbooked night is overbooked, not just full', () => {
		render(OccupancyBars, { label: 'Next 14 nights', nights: [{ date: '2026-11-27', booked: 27, total: 24, percent: 100 }] });
		expect(screen.getByLabelText('Fri Nov 27: 27 of 24, overbooked')).toBeInTheDocument();
	});

	test('marks the weekend nights so a gap on a Friday stands out', () => {
		const { container } = render(OccupancyBars, { label: 'Next 14 nights', nights });
		const items = container.querySelectorAll('li');
		expect(items[0]).not.toHaveAttribute('data-weekend');
		expect(items[1]).toHaveAttribute('data-weekend', 'true');
	});
});


const pointer = (fine: boolean) => vi.stubGlobal('matchMedia', () => ({ matches: fine }));

test('a search box asked to take focus has it on load, so typing finds a guest at once', () => {
	pointer(true);
	render(SearchBox, { label: 'Search guests', focus: true, onsearch: () => {} });
	expect(screen.getByRole('searchbox', { name: 'Search guests' })).toHaveFocus();
});

describe('Field bound to a value that is not set yet', () => {
	test('shows an empty box and takes typing, instead of throwing props_invalid_value', async () => {
		render(FieldUnsetHarness);
		const box = screen.getByLabelText('Price') as HTMLInputElement;
		expect(box.value).toBe('');
		await userEvent.type(box, '12');
		expect(box.value).toBe('12');
	});
});

test('on a touch screen the search box does not grab focus, so no keyboard or ring on arrival', () => {
	pointer(false);
	render(SearchBox, { label: 'Search guests', focus: true, onsearch: () => {} });
	expect(screen.getByRole('searchbox', { name: 'Search guests' })).not.toHaveFocus();
});

test('a labelled phone row keeps a text value next to its label; only figures go to the far edge', async () => {
	const css = (await import('node:fs')).readFileSync('src/lib/ui/DataTable.svelte', 'utf8');
	expect(css).toMatch(/td\[data-label\]\[data-priority='detail'\]:not\(:empty\) \{[^}]*justify-content: flex-start/);
	expect(css).toMatch(/\[data-align='end'\]:not\(:empty\) \{ justify-content: space-between/);
});

test('the guest list says when it shows only the first page', async () => {
	const fs = (await import('node:fs')).readFileSync('src/routes/(app)/guests/+page.svelte', 'utf8');
	expect(fs).toContain("hasMore ? 'guests.countMore'");
});

test('extras: the list sits flush in its card (one border) and a search in a section header fills the row', async () => {
	const fs = (await import('node:fs')).readFileSync;
	expect(fs('src/routes/(app)/extras/+page.svelte', 'utf8')).toContain("<DataTable flush label={t('extras.title')} {rows}");
	expect(fs('src/lib/ui/Section.svelte', 'utf8')).toMatch(/\.actions:has\(:global\(\.search\)\)[^}]*margin-inline-start: 0/);
});

test('team: the title matches the menu, and an empty team today says what to do', async () => {
	const fs = (await import('node:fs')).readFileSync;
	const en = JSON.parse(fs('messages/en.json', 'utf8')) as Record<string, string>;
	expect(en['team.title']).toBe(en['nav.team']);
	expect(fs('src/routes/(app)/team/+page.svelte', 'utf8')).toMatch(/DataTable flush label=\{t\('team\.today\.title'[\s\S]*team\.today\.none/);
});

test('a native time field uses the browser time picker', () => {
	render(Field, { label: 'Arrival', type: 'time', native: true, value: '' });
	const input = screen.getByLabelText('Arrival');
	expect(input).toHaveAttribute('type', 'time');
	expect(input).not.toHaveAttribute('maxlength');
});
