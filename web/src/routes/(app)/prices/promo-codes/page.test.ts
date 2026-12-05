import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('a percent above 100 says the range, not "above zero"', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? { codes: [], suggestions: [], pastGuests: 0 } : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'New code' }))[0]);
	await fireEvent.input(screen.getByPlaceholderText('SPRING10'), { target: { value: 'BIGONE' } });
	await fireEvent.input(screen.getByLabelText(/Percent off/), { target: { value: '150' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create code' }));
	await waitFor(() => expect(screen.getByText('Percent off is from 1 to 100.')).toBeInTheDocument());
	expect(post).not.toHaveBeenCalledWith('/api/promo-codes', expect.anything());
});
