import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { activeProperty: 'p' } }));

beforeEach(() => {
	api.get.mockReset().mockResolvedValue([{ kind: 'no_show', enabled: false, cutoff: '18:00' }]);
	api.put.mockReset().mockResolvedValue({});
});

test('turning on automatic no-shows asks first, and the cut-off Save shows only when it is on', async () => {
	render(Page);
	const toggle = await screen.findByRole('switch', { name: /No-show after the cut-off/ });
	expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
	await fireEvent.click(toggle);
	expect(await screen.findByRole('dialog', { name: 'Turn on automatic no-shows?' })).toBeTruthy();
	expect(api.put).not.toHaveBeenCalled();
	await fireEvent.click(screen.getByRole('button', { name: 'Turn on' }));
	await waitFor(() => expect(api.put).toHaveBeenCalledWith('/api/automations/no_show', { enabled: true, cutoff: '' }));
});
