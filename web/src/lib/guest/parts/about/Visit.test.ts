import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full } from '../../themes/fixtures.ts';
import Visit from './Visit.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

const visit = (v: object) => {
	const b = createBooking(() => ({ ...full.info, visit: { mapUrl: '', whatsapp: '', checkOut: '', deskHours: '', distances: [], ...v } }), 'a1', { preview: false });
	return render(Visit, { b });
};

test('Find us lists the distances and the desk hours the owner set', () => {
	visit({ deskHours: 'Open 24 hours', distances: [{ label: 'Airport', amount: 12.5, unit: 'km' }, { label: 'Beach', amount: 5, unit: 'min' }] });
	expect(screen.getByText('Open 24 hours')).toBeInTheDocument();
	expect(screen.getByText('Airport')).toBeInTheDocument();
	expect(screen.getByText('12.5 km')).toBeInTheDocument();
	expect(screen.getByText('5 min')).toBeInTheDocument();
});

test('with no distances and no desk hours the block shows neither', () => {
	visit({});
	expect(screen.queryByText('Getting here')).toBeNull();
	expect(screen.queryByText('Front desk')).toBeNull();
});
