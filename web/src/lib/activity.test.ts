import { expect, test } from 'vitest';
import vi from '../../messages/staff.vi.json' with { type: 'json' };
import es from '../../messages/staff.es.json' with { type: 'json' };
import zh from '../../messages/staff.zh-Hans.json' with { type: 'json' };
import pt from '../../messages/staff.pt.json' with { type: 'json' };
import en from '../../messages/en.json' with { type: 'json' };
import { applyLocale, loadLocale } from './i18n.ts';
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

test('an action the screen has no sentence for never shows its raw code', () => {
	expect(describeEntry(entry({ action: 'booking.moved', target: { type: 'booking', id: 'b', label: 'Room 4' } }))).toBe('made a change: Room 4');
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
	for (const method of ['cash', 'card_terminal', 'card_online', '']) expect(say('payment.recorded', method)).toBe('recorded a payment');
	expect(say('reservation.checked_in', 'Pia Novak')).toBe('checked in Pia Novak');
	expect(say('reservation.cancelled', 'Pia Novak')).toBe('cancelled the booking of Pia Novak');
});

const actions = `alert.accepted alert.dismissed alert.opened alert.snoozed approval.approved approval.asked approval.guest_told approval.lapsed approval.rejected arrival.read arrival.room_saved arrival.settings
automation.changed bill.guest_sent bill.issued booking_risk.approved booking_risk.ask booking_risk.declined cash_float.changed channel.connection_saved channel.ical_import_add channel.ical_import_delete channel.ical_link channel.mapped
check_setting.changed checkout_rules.changed competitor_rates.saved day.closed day.reopened deposit.applied deposit.released dish.saved duty.pin.set duty.rules.changed duty.shift.auto_closed duty.shift.corrected duty.shift.disputed duty.staff.changed
extra.changed extra.created extra.package_changed extra.package_created folio.line_added food_budget.changed guest.care_task guest.changed guest.forgotten guest.merge_undone guest.merged guest.settings housekeeping.task_changed ingredient.saved
invoice.fixed invoice.issued invoice.voided invoice_provider.changed invoice_settings.changed kiosk.finished kiosk.paired kiosk.revoked kiosk.settings late_fee.posted late_fee.waived late_fee_waiver.approved late_fee_waiver.declined late_fee_waiver.pending late_fee_waiver.withdrawn
long_stay.agreement_saved long_stay.ended_early long_stay.notice long_stay.renew long_stay_plan.saved long_stay_rules.changed long_stay_tax_rule.saved lost_item.discarded lost_item.handed lost_item.logged lost_item.returned lost_item.stored
maintenance.done maintenance.in_progress maintenance.open maintenance.opened maintenance.stop_tonight meal.cancelled meal.charge_kept meal.charge_reversed meal.dish_replaced meal.ordered meal.request_accepted meal.request_declined
meal_diet.saved meal_occasion.done meal_plan_packages.changed meal_settings.changed messages.rule.changed messages.template.created messages.text.changed messages.text.checked meter_reading.asked meter_reading.recorded note.changed note.created note.removed
package.saved password.changed payment.late payment.recorded payment.short payment_type.updated platform.organization_changed platform.organization_viewed platform.owner_added platform.owner_removed price_grid.changed price_limit.changed
price_suggestion.asked_owner price_suggestions.applied pricing_season.added pricing_season.deleted profit.setup.changed promo_code.changed promo_code.created promo_code.removed promo_code.sent public_contact.updated purchase.flagged purchase.recorded
rate_plan.created rate_plan.linked rate_plan_template.changed rate_plan_template.created rate_plan_template.stopped rates.changed recurring_charge.added recurring_charge.ended refund.approved refund.done refund.pending refund.rejected refund.withdrawn refund_limit.changed
registration.received registration.removed registration.saved registration.settings reservation.automation_undone reservation.cancelled reservation.change_approved reservation.change_declined reservation.checked_in reservation.checked_out reservation.created reservation.guest_cancelled
reservation.moved reservation.no_show reservation.rescheduled reservation.restored reservation.review_requested reservation.room_assigned reservation.room_ready_sent review.hide review.import review.report review.show
room.created room.hold_changed room.inspected room.status_changed room_offer.saved room_type.changed room_type.created rules.changed rules.request_declined rules.request_done rules.requested sales_channel.changed sales_channel.created sales_channel.removed
schedule.budget.set schedule.leave.approved schedule.leave.asked schedule.leave.declined schedule.need.set schedule.person.set schedule.shift.added schedule.shift.changed schedule.shift.removed schedule.swap.accepted schedule.swap.approved schedule.swap.asked schedule.swap.declined
schedule.week.copied schedule.week.drafted schedule.week.published service_request.accept service_request.decline service_request.done service_request.move shift.counted signin.failed signin.succeeded signout
site.amenities_changed site.brand_changed site.indexable_changed site.name_changed site.photo_added site.photo_caption_changed site.photo_cover_changed site.photo_removed site.policy_ack_changed site.room_text_changed site.room_texts_translated site.text_changed site.texts_translated site.theme_changed
staff.pay.set suggestion.approved suggestion.rejected suggestion.undone tariff.added tax_rule.created team.assign team.claim team.close team.plan_applied team.release team.room_order team.sick team.sick_cleared team.snooze team.take_over
user.deactivated user.invite_revoked user.invited user.joined user.moved user.reactivated user.role_changed user.signin_reset vat_periods.updated view_as.changed yield_rule.changed yield_rule.created yield_rule.removed`.split(/\s+/);

test('every action the server records has a sentence in every staff language', () => {
	const missing = [en, vi, es, zh, pt].flatMap((words, i) =>
		actions.filter((a) => a !== 'alert.opened' && a !== 'view_as.changed' && !(words as Record<string, string>)[`activity.did.${a}`]).map((a) => `${i}:${a}`));
	expect(missing).toEqual([]);
});

test('entries, changes and alerts read in Vietnamese with no English or raw codes', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	expect(describeEntry(entry({ action: 'signout' }))).toBe(vi['activity.did.signout']);
	expect(vi['activity.did.signout']).not.toBe(en['activity.did.signout']);
	const change = describeChange(entry({ before: { status: 'todo' }, after: { status: 'in_progress' } }));
	expect(change).not.toMatch(/todo|in_progress|Status| to /);
	expect(describeEntry(entry({ action: 'alert.opened', target: { type: 'alert', id: 'a', label: 'unpaid_arrival' }, after: { text: 'Mai arrives today with money to pay.' } }))).not.toMatch(/arrives|unpaid_arrival/);
	expect(describeEntry(entry({ action: 'brand.new_thing', target: { type: 'property', id: 'p', label: 'some_code' } }))).toBe(vi['activity.did.other']);
	applyLocale('en');
});

test('an alert with its facts is written from them', () => {
	const after = { text: 'old words', facts: { guest: 'Mai', balance: 5000, currency: 'USD' } };
	expect(describeEntry(entry({ action: 'alert.opened', target: { type: 'alert', id: 'a', label: 'unpaid_arrival' }, after }))).toContain('Mai arrives today');
});
