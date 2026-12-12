import { t } from './i18n.ts';

// shortcut: matches the English lines channels.go stores, so old rows translate too. Store codes when a line gets a new shape.
const shapes: [RegExp, string][] = [
	[/^Sent (?<n>\d+) nights\.$/, 'sent'],
	[/^Sending rooms and prices failed: (?<reason>.*)$/s, 'pushFailed'],
	[/^Getting bookings failed: (?<reason>.*)$/s, 'pullFailed'],
	[/^Telling the channel which bookings were saved failed: (?<reason>.*)$/s, 'ackFailed'],
	[/^Booking (?<id>.+) could not be kept: (?<reason>.*)\. Handle it by hand\.$/s, 'notKept'],
	[/^Booking (?<id>.+) \(new\) saved\.$/, 'saved.new'],
	[/^Booking (?<id>.+) \(modified\) saved\.$/, 'saved.modified'],
	[/^Booking (?<id>.+) \(cancelled\) saved\.$/, 'saved.cancelled']
];
const reasons: Record<string, string> = {
	'the room is already sold for those nights': 'soldOut',
	'its room is not mapped to one of your rate plans': 'notMapped',
	'the stay breaks a rate rule': 'stayRule',
	'the stay starts in the past': 'past',
	'the stay ends too far ahead': 'tooFar',
	'an unexpected problem': 'unexpected'
};

/** A stored sync log line in the staff language. The other side's own words stay as they came. */
export function logText(message: string): string {
	for (const [shape, key] of shapes) {
		const found = shape.exec(message)?.groups;
		if (!found) continue;
		const { reason } = found;
		return t(`log.msg.${key}`, { ...found, ...(reason in reasons && { reason: t(`log.why.${reasons[reason]}`) }) });
	}
	return message;
}
