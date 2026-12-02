import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import DetailsForm from './DetailsForm.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

test('name and email say what is wrong beside the field once the guest leaves it', async () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	b.quotes = full.quotes;
	b.chosen = { typeId: 'deluxe', planId: 'p1' };
	render(DetailsForm, { b });
	const user = userEvent.setup();
	expect(screen.queryByText('Enter your name')).toBeNull();
	await user.click(screen.getByLabelText('Full name'));
	await user.tab();
	expect(screen.getByLabelText('Full name')).toHaveAccessibleDescription('Enter your name');
	await user.type(screen.getByLabelText('Email'), 'nope');
	await user.tab();
	expect(screen.getByLabelText('Email')).toHaveAccessibleDescription('Enter a valid email');
});
