import { render } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import GuestFooter from './GuestFooter.svelte';

const t = (k: string) => k;

test('a footer with nothing to show is not drawn', () => {
	const { container } = render(GuestFooter, { legal: null, slug: 'x', t });
	expect(container.querySelector('footer')).toBeNull();
});

test('a footer with the hotel name is drawn', () => {
	const { container } = render(GuestFooter, { legal: null, slug: 'x', name: 'Main hotel', t });
	expect(container.querySelector('footer')).not.toBeNull();
});
