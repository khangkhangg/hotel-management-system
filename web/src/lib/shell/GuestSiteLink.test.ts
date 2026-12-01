import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import GuestSiteLink from './GuestSiteLink.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get } }));

test('the link opens the guest booking page in a new tab', async () => {
	get.mockResolvedValue({ slug: 'main-hotel' });
	render(GuestSiteLink);
	const link = await screen.findByRole('link', { name: 'View guest site' });
	expect(link).toHaveAttribute('href', '/book/main-hotel');
	expect(link).toHaveAttribute('target', '_blank');
});

test('no link while the address is unknown', async () => {
	get.mockRejectedValue(new Error('down'));
	render(GuestSiteLink);
	await new Promise((r) => setTimeout(r, 10));
	expect(screen.queryByRole('link')).toBeNull();
});
