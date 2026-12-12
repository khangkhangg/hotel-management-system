import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import RefundPanel from './RefundPanel.svelte';

const refund = { code: 'AB12', guestName: 'Pham Linh', amount: 450000, currency: 'USD', reason: 'Left early' };

test('Reject stays off and says why until a reason is typed', async () => {
	render(RefundPanel, { refund, ondecide: vi.fn(), onclose: vi.fn() });
	const reject = screen.getByRole('button', { name: 'Reject' });
	expect(reject).toBeDisabled();
	expect(screen.getByText('Type a reason to turn on Reject.')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText(/Reason for rejecting/), { target: { value: 'Not eligible' } });
	expect(reject).toBeEnabled();
	expect(screen.queryByText('Type a reason to turn on Reject.')).toBeNull();
});
