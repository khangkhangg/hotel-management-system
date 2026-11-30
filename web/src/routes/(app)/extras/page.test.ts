import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { role: 'owner', effectiveRole: 'owner', currency: 'USD', today: '2026-11-30' } }));

test('Add extra waits for the sales channels, because the panel has one price field for each', () => {
	get.mockReturnValue(new Promise(() => {}));
	render(Page);
	expect(screen.getByRole('button', { name: 'Add extra' })).toBeDisabled();
});
