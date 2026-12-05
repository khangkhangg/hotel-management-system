import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import ClampText from './ClampText.svelte';

test('short text has no toggle', () => {
	render(ClampText, { text: 'Window will not close' });
	expect(screen.queryByRole('button')).toBeNull();
});

test('long text is cut and a toggle shows and hides the rest', async () => {
	render(ClampText, { text: 'x'.repeat(400) });
	const btn = screen.getByRole('button', { name: 'Show more' });
	expect(btn).toHaveAttribute('aria-expanded', 'false');
	await fireEvent.click(btn);
	expect(screen.getByRole('button', { name: 'Show less' })).toHaveAttribute('aria-expanded', 'true');
});
