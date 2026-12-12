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

const draft = { id: '', code: 'MIDWEEK10', kind: 'percent', value: 10, minNights: 1, arriveFrom: '', arriveTo: '', maxUses: null, used: 0, active: true, audience: 'anyone', channelId: null, weekdays: 15, startsOn: '', expiresOn: '', monthlyCap: null, returnOnCancel: true, status: 'active' };
const preview = { discountGiven: 400000, extraLow: 20, extraLikely: 40, extraHigh: 80, gain: 45500000, worstCase: 100, guests: 3, quietShare: 90 };
const boardWith = (codes: unknown[]) => ({ codes, suggestions: [{ kind: 'start', code: 'MIDWEEK10', codeId: null, used: 0, extraNights: 0, gain: 0, draft, preview }], pastGuests: 0 });

test('with no code used yet the suggestion shows no gain figure', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? boardWith([]) : []));
	render(Page);
	await screen.findByText((_, el) => el?.tagName === 'STRONG' && el.textContent === 'Start MIDWEEK10'); // the code sits in its own span so it never breaks
	expect(screen.queryByText(/45[.,]5|\+40/)).toBeNull();
	expect(screen.getByText('Shown after a code is used')).toBeInTheDocument();
});

test('once a code has been used the gain is labelled as an estimate', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? boardWith([{ ...draft, id: 'a', code: 'SPRING15', used: 10, extraNights: 10, gain: 86500 }]) : []));
	render(Page);
	await screen.findByText((_, el) => el?.tagName === 'STRONG' && el.textContent === 'Start MIDWEEK10'); // the code sits in its own span so it never breaks
	expect(screen.getAllByText(/estimate/i).length).toBeGreaterThan(0);
});

test('an amount off groups thousands as you type', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? { codes: [], suggestions: [], pastGuests: 0 } : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'New code' }))[0]);
	await fireEvent.click((await screen.findAllByText('Amount off'))[0]);
	const value = await screen.findByLabelText(/^Amount off \(/);
	await fireEvent.input(value, { target: { value: '150000' } });
	expect(value).toHaveValue('150,000');
});
