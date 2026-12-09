import { expect, test } from 'vitest';
import { actionOptions, describeEntry, describeChange, type Entry } from './activity.ts';

const entry = (over: Partial<Entry>): Entry => ({
	id: '1',
	at: '2026-11-22T08:30:00Z',
	actor: { id: 'u1', name: 'Linh Nguyen', role: 'owner' },
	viewAs: '',
	action: 'user.invited',
	target: { type: 'invite', id: 'i1', label: 'new@hotel.com' },
	before: null,
	after: null,
	reason: '',
	device: '',
	...over
});

test('describes each action in a sentence that names the target', () => {
	expect(describeEntry(entry({}))).toBe('invited new@hotel.com');
	expect(describeEntry(entry({ action: 'user.joined', target: { type: 'user', id: 'u', label: 'Mai Pham' } }))).toBe('joined as Mai Pham');
	expect(describeEntry(entry({ action: 'user.role_changed', target: { type: 'user', id: 'u', label: 'Mai Pham' } }))).toBe("changed Mai Pham's role");
	expect(describeEntry(entry({ action: 'user.deactivated', target: { type: 'user', id: 'u', label: 'Mai Pham' } }))).toBe('deactivated Mai Pham');
	expect(describeEntry(entry({ action: 'user.invite_revoked' }))).toBe('cancelled the invite to new@hotel.com');
	expect(describeEntry(entry({ action: 'signin.succeeded' }))).toBe('signed in');
	expect(describeEntry(entry({ action: 'view_as.changed' }))).toBe('switched the view');
	expect(describeEntry(entry({ action: 'view_as.changed', after: { viewAs: 'housekeeping' } }))).toBe('switched the view to Housekeeping');
	expect(describeEntry(entry({ action: 'view_as.changed', after: { viewAs: '' } }))).toBe('switched the view back to owner');
});

test('an action the screen has no sentence for reads as its verb and its subject', () => {
	expect(describeEntry(entry({ action: 'booking.moved', target: { type: 'booking', id: 'b', label: 'Room 4' } }))).toBe('moved booking Room 4');
});

test('a change shows what moved, in words', () => {
	expect(describeChange(entry({ before: { role: 'front_desk' }, after: { role: 'revenue' } }))).toBe('Role: Front desk to Revenue');
	expect(describeChange(entry({ before: { status: 'active' }, after: { status: 'deactivated' } }))).toBe('Status: active to deactivated');
	expect(describeChange(entry({ after: { role: 'owner', propertyId: null } }))).toBe('Role: Owner');
	expect(describeChange(entry({}))).toBe('');
});

test('the filter offers every action the screen can describe', () => {
	const ids = actionOptions.map((o) => o.id);
	expect(ids[0]).toBe('');
	expect(ids).toContain('user.invited');
	expect(new Set(ids).size).toBe(ids.length);
});

test('an alert the system opened reads as a sentence with the alert text, not its raw kind', () => {
	const e = entry({ action: 'alert.opened', target: { type: 'alert', id: 'a', label: 'unpaid_arrival' }, after: { text: 'Room 101 arrives today and has not paid' } });
	expect(describeEntry(e)).toBe('raised an alert: Room 101 arrives today and has not paid');
	expect(describeEntry(entry({ action: 'alert.opened', target: { type: 'alert', id: 'a', label: 'unpaid_arrival' } }))).toBe('raised an alert: unpaid arrival');
});

test('stay, money and team actions read as plain sentences, never as the raw action name', () => {
	const say = (action: string, label: string) => describeEntry(entry({ action, target: { type: 'x', id: '1', label } }));
	expect(say('team.assign', 'refund Pia Novak')).toBe('assigned refund Pia Novak');
	expect(say('folio.line_added', 'Pia Novak')).toBe('added a charge to Pia Novak');
	expect(say('refund.approved', 'Pia Novak')).toBe('approved the refund for Pia Novak');
	expect(say('refund.rejected', 'Pia Novak')).toBe('rejected the refund for Pia Novak');
	expect(say('payment.recorded', 'Pia Novak')).toBe('recorded a payment for Pia Novak');
	expect(say('reservation.checked_in', 'Pia Novak')).toBe('checked in Pia Novak');
	expect(say('reservation.cancelled', 'Pia Novak')).toBe('cancelled the booking of Pia Novak');
});
