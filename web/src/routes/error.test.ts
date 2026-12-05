import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ErrorPage from './+error.svelte';

const status = vi.hoisted(() => ({ value: 500 }));
vi.mock('$app/state', () => ({ page: { get status() { return status.value; } } }));

test('a server error offers both a retry and the way back home', () => {
	status.value = 500;
	render(ErrorPage);
	expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument();
	expect(screen.getByRole('link', { name: /start page/i })).toHaveAttribute('href', '/');
});

test('a missing page offers the way home', () => {
	status.value = 404;
	render(ErrorPage);
	expect(screen.getByRole('link', { name: /start page/i })).toHaveAttribute('href', '/');
});
