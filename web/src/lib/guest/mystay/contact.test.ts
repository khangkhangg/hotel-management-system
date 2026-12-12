import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import MyStay from './MyStay.svelte';

const stay = { hotel: 'H', address: '', currency: 'USD', room: '101', checkOut: '11:00', from: '2026-12-12', to: '2026-12-14', breakfast: null, services: [], requests: [], arrival: null };
vi.mock('#lib/api.ts', () => ({ api: { get: (url: string) => (url.endsWith('/stay') ? Promise.resolve(stay) : Promise.reject(new Error('none'))) } }));

test('changing the stay is said here with the contact, not behind a button to a page that only says it', async () => {
	render(MyStay, { token: 'tok', slug: 'h', locale: 'en', t: (k: string) => k, contact: { phone: '+84 90 000', email: 'desk@h.invalid' }, oninvalid: () => {} });
	expect(await screen.findByText('manage.change')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: '+84 90 000' })).toHaveAttribute('href', 'tel:+8490000');
	expect(screen.getByRole('link', { name: 'desk@h.invalid' })).toHaveAttribute('href', 'mailto:desk@h.invalid');
	expect(screen.queryByRole('link', { name: 'guest.mystay.change' })).toBeNull();
});
