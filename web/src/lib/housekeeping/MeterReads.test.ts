import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import MeterReads from './MeterReads.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => (e as Error).message }));

const meter = (id: string, kind: string, unit: string, value: string) => ({ id, kind, unit, value, readOn: value ? '2026-10-24' : '', today: false });
let canRecord = true;

const as = (role: 'housekeeping' | 'manager') =>
	(session.current = { user: { id: 'u', name: 'Tuan', email: 't@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' });

beforeEach(() => {
	canRecord = true;
	as('housekeeping');
	post.mockReset().mockResolvedValue({});
	get.mockImplementation(async () => ({ canRecord, rooms: [{ roomId: 'r', roomNumber: '210', meters: [meter('e', 'electricity', 'kWh', ''), meter('w', 'water', 'm3', '52.60')] }] }));
});

const open = async () => {
	render(MeterReads);
	await fireEvent.click(await screen.findByRole('button', { name: 'Read meters 210' }));
	return screen.getByRole('dialog');
};

test('a reading shows the units used, takes a comma, and saves what was typed', async () => {
	const panel = await open();
	expect(screen.getByRole('heading', { name: 'Read meters (1)' })).toBeInTheDocument();
	expect(within(panel).getByText('Last reading 52.6 m3 on Oct 24')).toBeInTheDocument();
	const save = within(panel).getByRole('button', { name: 'Save reading' });
	expect(save).toBeDisabled();
	await fireEvent.input(within(panel).getByLabelText('Water reading, m3'), { target: { value: '61,6' } });
	expect(within(panel).getByText('Used 9 m3')).toBeInTheDocument();
	expect(within(panel).queryByRole('checkbox', { name: /replaced/ })).toBeNull();
	await fireEvent.click(save);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/meters/w/readings', { value: '61.6' }));
	expect(post).toHaveBeenCalledTimes(1);
});

test('a refused reading stays typed and says why', async () => {
	post.mockRejectedValue(new Error('Lower than 52.60. Check the meter.'));
	const panel = await open();
	const water = within(panel).getByLabelText('Water reading, m3');
	await fireEvent.input(water, { target: { value: '5' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save reading' }));
	expect(await within(panel).findByRole('alert')).toHaveTextContent('Lower than 52.60');
	expect(water).toHaveValue('5');
});

test('a manager can say the meter was replaced', async () => {
	as('manager');
	const panel = await open();
	await fireEvent.input(within(panel).getByLabelText('Water reading, m3'), { target: { value: '2' } });
	await fireEvent.click(within(panel).getByRole('checkbox', { name: 'Water meter was replaced' }));
	await fireEvent.input(within(panel).getByLabelText('Old water meter\'s final reading'), { target: { value: '60' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save reading' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/meters/w/readings', { value: '2', replaced: true, oldFinal: '60' }));
});

test('a role that may not record sees the rooms without a button', async () => {
	canRecord = false;
	render(MeterReads);
	expect(await screen.findByText('210')).toBeInTheDocument();
	expect(screen.queryByRole('button')).toBeNull();
});
