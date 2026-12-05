import { render, screen } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Code from './+page.svelte';
import { pendingEmail } from '#lib/signin-steps.ts';

const goto = vi.hoisted(() => vi.fn());
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { post: vi.fn() } }));

beforeEach(() => { goto.mockReset(); pendingEmail.set(null); });

test('opening the code step with no sign-in under way goes back to sign-in', async () => {
	render(Code);
	await vi.waitFor(() => expect(goto).toHaveBeenCalledWith('/sign-in'));
});

test('with a sign-in under way it asks for the code and stays', async () => {
	pendingEmail.set('lan@hotel.com');
	render(Code);
	expect(await screen.findByText(/l\*\*\*@hotel\.com/)).toBeInTheDocument();
	expect(goto).not.toHaveBeenCalled();
});
