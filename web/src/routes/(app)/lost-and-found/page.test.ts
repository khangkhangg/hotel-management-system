import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post, put } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post, put } }));
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'housekeeping', role: 'housekeeping' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const item = { id: 'i1', description: 'Blue umbrella', location: 'Lobby', foundIn: '', foundOn: '2026-11-26', status: 'stored', ownerName: '', ownerContact: '', note: '', valuable: false, keepUntil: '2027-01-01', policeRecord: '', hasPhoto: false, receivedBy: '', lastGuest: '' };

test('an empty item names the missing field and sends nothing', async () => {
	get.mockImplementation(async () => [item]);
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'Log an item' }))[0]);
	expect(screen.getByLabelText('What is it').tagName).toBe('TEXTAREA');
	await fireEvent.click(screen.getByRole('button', { name: 'Log item' }));
	expect(await screen.findByText('Say what the item is.')).toBeInTheDocument();
	expect(post).not.toHaveBeenCalled();
});

test('marking returned asks who it was given back to before recording', async () => {
	get.mockImplementation(async () => [item]);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Hand over' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Mark returned' }));
	expect(await screen.findByText('Write who it was given back to.')).toBeInTheDocument();
	expect(put).not.toHaveBeenCalled();
});

test('a long description is cut with a Show more toggle', async () => {
	get.mockImplementation(async () => [{ ...item, description: 'w'.repeat(300) }]);
	render(Page);
	expect((await screen.findAllByRole('button', { name: 'Show more' })).length).toBeGreaterThan(0);
});

test('front desk can hand an item back', async () => {
	session.effectiveRole = 'front_desk';
	session.role = 'front_desk';
	get.mockImplementation(async () => [item]);
	render(Page);
	expect(await screen.findByRole('button', { name: 'Hand over' })).toBeInTheDocument();
	session.effectiveRole = 'housekeeping';
	session.role = 'housekeeping';
});

test('the words say the front desk logs items too, and that the 90 days are for valuables', async () => {
	get.mockImplementation(async () => [item]);
	render(Page);
	expect(await screen.findByText('Things guests left behind. The front desk and Housekeeping log them and mark them returned or thrown away.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Log an item' }));
	expect(screen.getByText('Valuable items are kept 90 days, others 30.')).toBeInTheDocument();
});

test('the table has no Photo or Received by column, and an empty cell shows a dash', async () => {
	get.mockImplementation(async () => [{ ...item, location: '', receivedBy: 'Mai' }]);
	render(Page);
	const row = (await screen.findByText('Blue umbrella')).closest('tr')!;
	expect(screen.queryByRole('columnheader', { name: 'Photo' })).toBeNull();
	expect(screen.queryByRole('columnheader', { name: 'Received by' })).toBeNull();
	expect(row).toHaveTextContent('Received by Mai');
	expect(row.querySelector('.no-value')).toHaveTextContent('—');
});
