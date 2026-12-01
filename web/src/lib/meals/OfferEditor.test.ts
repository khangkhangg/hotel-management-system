import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import OfferEditor from './OfferEditor.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, put }, errorText: (e: unknown) => String(e) }));
const session = vi.hoisted(() => ({ currency: 'USD', effectiveRole: 'owner' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const plan = (id: string, name: string, roomTypeId: string, roomType: string, price: number) => ({ id, name, roomTypeId, roomType, price, freeCancelDays: 2, penalty: 'first_night' });
const plans = [plan('fs', 'Flexible', 'studio', 'Studio', 7000), plan('fd', 'Flexible', 'deluxe', 'Deluxe', 8000)];
const packages = [{ id: 'dinner', name: 'Anniversary dinner', cost: 2592 }] as never[];
const night = {
	id: 'o1', name: 'Anniversary night', ratePlanIds: ['fd'], addedPrice: 6500, priceModel: 'stay', saleFrom: '', saleTo: '', minNights: 1, onSale: true, description: '', hasPhoto: false,
	items: [{ packageId: 'dinner', day: 'arrival', time: '19:00' }]
};

beforeEach(() => {
	post.mockReset().mockResolvedValue({ id: 'new' });
	put.mockReset().mockResolvedValue(undefined);
});

const open = (offer: unknown) => render(OfferEditor, { offer: offer as never, plans, packages, onclose: vi.fn(), onsaved: vi.fn() });

test('a saved offer shows what the guest pays and the margin, and is saved as it was', async () => {
	open(night);
	expect(screen.getByText('Guest pays, 1 night in Deluxe: $145.00')).toBeInTheDocument();
	expect(screen.getByText('Margin on added price $39.08 (60%)')).toBeInTheDocument();
	expect(screen.getByText('Package cost $25.92')).toBeInTheDocument();
	expect(screen.getByText('From Flexible: free cancellation until 2 days before, then the first night is charged.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Save room offer' }));
	await waitFor(() => expect(put).toHaveBeenCalled());
	const { id: _id, hasPhoto: _photo, ...fields } = night;
	expect(put).toHaveBeenCalledWith('/api/meals/offers/o1', fields);
});

test('a new offer takes the plan on every room type until one is unticked', async () => {
	open(null);
	await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Stay with dinner' } });
	await fireEvent.click(screen.getByRole('checkbox', { name: 'Studio' }));
	await fireEvent.change(screen.getByLabelText('Add a package'), { target: { value: 'dinner' } });
	await fireEvent.input(screen.getByLabelText('Added price'), { target: { value: '30' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save room offer' }));
	await waitFor(() => expect(post).toHaveBeenCalled());
	expect(post).toHaveBeenCalledWith('/api/meals/offers', {
		name: 'Stay with dinner', ratePlanIds: ['fd'], addedPrice: 3000, priceModel: 'person_night', saleFrom: '', saleTo: '', minNights: 1, onSale: true, description: '',
		items: [{ packageId: 'dinner', day: 'every', time: '' }]
	});
});

test('a server refusal keeps what was typed', async () => {
	put.mockRejectedValueOnce('That name is already used.');
	open(night);
	await fireEvent.click(screen.getByRole('button', { name: 'Save room offer' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('already used');
	expect(screen.getByLabelText('Name')).toHaveValue('Anniversary night');
});

test("a manager's price under the margin floor is sent to the owner", async () => {
	session.effectiveRole = 'manager';
	get.mockResolvedValue({ rules: [{ kind: 'margin', percent: 40 }] });
	put.mockResolvedValue({ id: 'o1', waiting: true });
	open(night);
	await fireEvent.input(screen.getByLabelText('Added price'), { target: { value: '30' } });
	expect(await screen.findByText('Under the 40% margin floor. The old price stays on sale until the owner approves.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Send to owner' }));
	await waitFor(() => expect(put).toHaveBeenCalled());
	session.effectiveRole = 'owner';
});
