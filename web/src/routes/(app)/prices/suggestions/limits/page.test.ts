import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, put, post } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put, post } }));

test('a floor above the ceiling marks the ceiling field and saves nothing', async () => {
	get.mockImplementation(async (path: string) => (path.includes('room-types') ? [{ id: 't', name: 'Deluxe' }] : []));
	render(Page);
	await fireEvent.input(await screen.findByLabelText('Lowest price'), { target: { value: '2000000' } });
	await fireEvent.input(screen.getByLabelText('Highest price'), { target: { value: '1000000' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	await waitFor(() => expect(screen.getByText('The lowest price must be below the highest price.')).toBeInTheDocument());
	expect(put).not.toHaveBeenCalled();
});
