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
	// The hint under Confirm may already say why it is disabled; the field itself says nothing until it was left.
	expect(screen.getByLabelText('Full name')).not.toHaveAccessibleDescription('Enter your name');
	await user.click(screen.getByLabelText('Full name'));
	await user.tab();
	expect(screen.getByLabelText('Full name')).toHaveAccessibleDescription('Enter your name');
	await user.type(screen.getByLabelText('Email'), 'nope');
	await user.tab();
	expect(screen.getByLabelText('Email')).toHaveAccessibleDescription('Enter a valid email');
});

test('confirming an empty form names each missing field and puts focus on the first', async () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	b.quotes = full.quotes;
	b.chosen = { typeId: 'deluxe', planId: 'p1' };
	render(DetailsForm, { b });
	const user = userEvent.setup();
	await user.click(screen.getByRole('button', { name: 'Confirm booking' }));
	expect(screen.getByLabelText('Full name')).toHaveAccessibleDescription('Enter your name');
	expect(screen.getByLabelText('Email')).toHaveAccessibleDescription('Enter your email');
	expect(screen.getByLabelText('Full name')).toHaveFocus();
});

test('choosing bank transfer shows the deposit the guest will send now', async () => {
	const b = createBooking(() => ({ ...full.info, bankDeposit: 50 }), 'a1', { preview: false });
	b.quotes = full.quotes;
	b.chosen = { typeId: 'deluxe', planId: 'p1' };
	render(DetailsForm, { b });
	expect(screen.queryByText(/Send .* now to keep your room/)).toBeNull();
	await userEvent.setup().click(screen.getByLabelText(/Bank transfer/));
	expect(screen.getByText('Send $60.00 now to keep your room.')).toBeInTheDocument();
});
