import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ChannelRow from './ChannelRow.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

test('the demo connection has a readable name, not its provider code', async () => {
	get.mockImplementation(async (p: string) => (p === '/api/channel/status' ? { connected: true, provider: 'fake', state: 'ok', at: null, message: '', fix: '' } : [{ id: 'fake', name: 'fake' }]));
	render(ChannelRow);
	expect(await screen.findByText('Demo connection')).toBeInTheDocument();
});
