import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import MeterBlock from './MeterBlock.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));

let asked = false;
beforeEach(() => {
	asked = false;
	post.mockReset().mockImplementation(async () => void (asked = true));
	get.mockImplementation(async () => ({ asked, meters: [
		{ id: 'e', kind: 'electricity', unit: 'kWh', value: '1042.00', readOn: '2026-11-25', today: true },
		{ id: '', kind: 'water', unit: 'm3', value: '', readOn: '', today: false }
	] }));
});

test('the desk sees each reading, asks housekeeping once, and then sees that it asked', async () => {
	render(MeterBlock, { id: 'r1' });
	expect(await screen.findByText('1,042 kWh on Nov 25')).toBeInTheDocument();
	expect(screen.getByText('Reading missing')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Ask housekeeping to read' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/meters/ask', {}));
	expect(await screen.findByText('Asked. Housekeeping has it on Rooms.')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Ask housekeeping to read' })).toBeNull();
});

test('a stay without meters shows nothing', async () => {
	get.mockResolvedValue({ asked: false, meters: [] });
	const { container } = render(MeterBlock, { id: 'r1' });
	await waitFor(() => expect(get).toHaveBeenCalled());
	expect(container.textContent!.trim()).toBe('');
});
