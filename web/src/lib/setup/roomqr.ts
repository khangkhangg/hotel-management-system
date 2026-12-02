import qrcode from 'qrcode-generator';

/** The QR of an address as an svg that fills its box. */
export function qrSvg(url: string): string {
	const q = qrcode(0, 'M');
	q.addData(url);
	q.make();
	return q.createSvgTag({ scalable: true, margin: 0 });
}

/** The address without its scheme, short enough to type from the card. */
export const shortUrl = (url: string): string => url.replace(/^https?:\/\//, '');
