import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const site = { slug: 'inn', theme: 'retreat', texts: { en: { description: 'A quiet hotel' }, es: { description: 'Un hotel' } }, auto: { es: ['description'] }, photos: [{ id: 'p1', caption: 'Pool', cover: false }, { id: 'p2', caption: 'Lobby', cover: true }] };
const pub = { legal: { name: 'Inn Co', taxCode: '0312345678', address: '1 Beach Rd', vatPercent: 8, phone: '+84 28 1234', email: 'hi@inn.test' } };

function feed() {
	get.mockImplementation(async (path: string) => (path === '/api/site' ? site : path === '/api/public/inn' ? pub : []));
	put.mockReset();
	put.mockResolvedValue({});
}

test('card online cannot be offered while the server lacks provider keys, and the reason is shown', async () => {
	feed();
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path === '/api/payment-types' ? [{ kind: 'hotel', enabled: true, holdHours: 24, bankDetails: '', available: true }, { kind: 'card', enabled: false, holdHours: 24, bankDetails: '', available: false }] : base(path)));
	render(Page);
	const card = within((await screen.findByRole('heading', { name: 'Card online' })).closest('li')!);
	expect(card.getByRole('checkbox', { name: 'Offer this to guests' })).toBeDisabled();
	expect(card.getByText(/payment provider keys/)).toBeInTheDocument();
	expect(within(screen.getByRole('heading', { name: 'Pay at the hotel' }).closest('li')!).getByRole('checkbox')).toBeEnabled();
});

test('the owner can open the live booking site from this screen', async () => {
	feed();
	render(Page);
	expect(await screen.findByRole('link', { name: 'See the page as a guest' })).toHaveAttribute('href', '/book/inn');
});

test('the legal details open in a panel and save with the VAT the hotel already has', async () => {
	feed();
	render(Page);
	expect(await screen.findByText(/Inn Co/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Edit legal details' }));
	const panel = await screen.findByRole('dialog', { name: 'Legal details' });
	await fireEvent.input(within(panel).getByLabelText('Legal name'), { target: { value: 'Inn Company Ltd' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/invoice-settings', { legalName: 'Inn Company Ltd', taxCode: '0312345678', address: '1 Beach Rd', vatPercent: 8 });
});

test('the footer phone and email open in a panel', async () => {
	feed();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit footer contact' }));
	const panel = await screen.findByRole('dialog', { name: 'Footer contact' });
	await fireEvent.input(within(panel).getByLabelText('Phone'), { target: { value: '+84 90 000' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/public-contact', { phone: '+84 90 000', email: 'hi@inn.test' });
});

test('the cover photo is chosen in a panel', async () => {
	feed();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Choose cover photo' }));
	const panel = await screen.findByRole('dialog', { name: 'Cover photo' });
	expect(within(panel).getByRole('button', { name: /Lobby/ })).toHaveAttribute('aria-pressed', 'true');
	await fireEvent.click(within(panel).getByRole('button', { name: /Pool/ }));
	expect(put).toHaveBeenCalledWith('/api/site/photos/p1/cover');
});

test('shows the live theme with a link to change it', async () => {
	feed();
	render(Page);
	expect(await screen.findByText('Theme: Retreat')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Change' })).toHaveAttribute('href', '/setup/branding');
});

test('machine drafts are named and link to the texts', async () => {
	feed();
	render(Page);
	expect(await screen.findByText(/Machine drafts: Español/)).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Check the drafts' })).toHaveAttribute('href', '/setup/site-content');
});

test('the cover panel links to Site content for adding a photo', async () => {
	feed();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Choose cover photo' }));
	const panel = await screen.findByRole('dialog', { name: 'Cover photo' });
	expect(within(panel).getByRole('link', { name: 'Add photos in Site content' })).toHaveAttribute('href', '/setup/site-content');
});
