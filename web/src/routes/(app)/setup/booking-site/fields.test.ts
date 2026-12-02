import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put: vi.fn() }, errorText: (e: unknown) => String(e) }));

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
