import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const site = { slug: 'inn', theme: 'retreat', texts: {}, auto: {}, photos: [{ id: 'p1', caption: 'Pool', cover: false }] };
const pub = { legal: { name: 'Inn Co', taxCode: '', address: '', vatPercent: 8, phone: '', email: '' } };

test('the bank details are a multi-line box', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/site' ? site : path === '/api/public/inn' ? pub : [{ kind: 'bank_transfer', enabled: true, holdHours: 24, bankDetails: 'Bank X\nAccount 1' }]));
	render(Page);
	const box = await screen.findByLabelText('Bank details shown to the guest');
	expect(box.tagName).toBe('TEXTAREA');
	expect((box as HTMLTextAreaElement).value).toBe('Bank X\nAccount 1');
});

test('the cover button says why it is off when there are no photos', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/site' ? { ...site, photos: [] } : path === '/api/public/inn' ? pub : []));
	render(Page);
	expect(await screen.findByRole('button', { name: 'Choose cover photo' })).toBeDisabled();
	expect(screen.getByText('Add a hotel photo in Site content first, then you can choose the cover.')).toBeInTheDocument();
});

test('the deposit percent sits with the bank details and is saved as a number', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/site' ? site : path === '/api/public/inn' ? pub : [{ kind: 'bank_transfer', enabled: true, holdHours: 24, bankDetails: 'Bank X', depositPercent: 30, available: true }]));
	render(Page);
	const box = (await screen.findByLabelText('Deposit to send now')) as HTMLInputElement;
	expect(box.value).toBe('30');
	await fireEvent.input(box, { target: { value: '50' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/payment-types/bank_transfer', expect.objectContaining({ depositPercent: 50 }));
});
