import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

test('the PIN screen says how many digits once, so both buttons keep one height', async () => {
	get.mockImplementation(async (p: string) => (p === '/api/duty/kiosk' ? { people: [{ userId: 'u', name: 'Lan Vo', role: 'front_desk', clocked: true, hasPin: true }] } : { timeZone: 'Asia/Ho_Chi_Minh' }));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Lan Vo/ }));
	expect(screen.getAllByText('Enter all 4 digits to clock out.')).toHaveLength(1);
});
