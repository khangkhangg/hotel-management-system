import { createRawSnippet } from 'svelte';
import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import ManageShell from './ManageShell.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1/manage?preview=1&theme=retreat'), data: {} } }));

test('the preview theme reaches the manage header, so owners can see a theme before saving it', () => {
	const b = createBooking(() => full.info, 'a1', { preview: true });
	const children = createRawSnippet(() => ({ render: () => '<p>page</p>' }));
	const { container } = render(ManageShell, { b, children });
	expect(container.querySelector('[data-guest]')!.getAttribute('data-guest')).toBe('retreat');
	expect(container.querySelector('details.menu')).not.toBeNull();
});
