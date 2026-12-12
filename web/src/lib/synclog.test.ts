import { beforeAll, expect, test } from 'vitest';
import { applyLocale, loadLocale } from './i18n.ts';
import { logText } from './synclog.ts';

beforeAll(async () => {
	await loadLocale('vi');
	applyLocale('vi');
});

test('the known log lines read in the staff language, with the other side\'s words kept', () => {
	expect(logText('Sent 180 nights.')).toBe('Đã gửi 180 đêm.');
	expect(logText('Sending rooms and prices failed: 401 unauthorized')).toBe('Không gửi được phòng và giá: 401 unauthorized');
	expect(logText('Getting bookings failed: timeout')).toBe('Không lấy được đặt phòng: timeout');
	expect(logText('Telling the channel which bookings were saved failed: timeout')).toBe('Không báo được cho kênh bán những đặt phòng đã lưu: timeout');
	expect(logText('Booking AB1 (cancelled) saved.')).toBe('Đã lưu đặt phòng AB1 (đã hủy).');
	expect(logText('Booking AB1 could not be kept: the room is already sold for those nights. Handle it by hand.')).toBe(
		'Không giữ được đặt phòng AB1: phòng đã bán cho những đêm đó. Hãy xử lý thủ công.'
	);
});

test('a line of an unknown shape stays as stored', () => {
	expect(logText('Imported 3 rows')).toBe('Imported 3 rows');
});
