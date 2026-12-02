import qrcode from 'qrcode-generator';

export type ArrivalRoom = { number: string; doorCode: string; wifiName: string; wifiPassword: string; note: string };
export type Arrival = { text: string; wifiName: string; wifiPassword: string; rooms: ArrivalRoom[] };

const escape = (s: string) => s.replace(/([\\;,:])/g, '\\$1');

/** The text a phone camera reads to join wifi. Always shown beside the QR, which not every phone can read. */
export function wifiPayload(name: string, password: string): string {
	return password ? `WIFI:T:WPA;S:${escape(name)};P:${escape(password)};H:false;;` : `WIFI:T:nopass;S:${escape(name)};;`;
}

/** The QR as an SVG string, drawn in the browser so the password never leaves the page. */
export function qrSvg(text: string): string {
	const qr = qrcode(0, 'M');
	qr.addData(text);
	qr.make();
	return qr.createSvgTag({ cellSize: 4, margin: 2, scalable: true });
}
