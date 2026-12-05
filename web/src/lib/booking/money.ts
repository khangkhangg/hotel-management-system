import { numberFormat } from '#lib/format.ts';
const zeroDecimal = new Set(['VND', 'JPY', 'KRW', 'CLP', 'IDR']);

/** An amount in the currency's smallest unit, written for people: 20000 USD is $200.00. A guest page passes its own language as loc, since the staff language may differ. */
export function formatMoney(amount: number, currency: string, loc?: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	const value = digits === 0 ? amount : amount / 100;
	try {
		const o = { style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: digits } as const;
		return (loc ? new Intl.NumberFormat(loc, o) : numberFormat(o)).format(value);
	} catch {
		return `${value.toFixed(digits)} ${currency}`;
	}
}

/** Typed text as an amount in the smallest unit, or null when it is not a plain positive amount. "1,500" is refused rather than read as 1.50. */
export function parseMoney(text: string, currency: string): number | null {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	let typed = text.trim();
	// Thousands groups are read only where they cannot be taken for decimals: any separator in a whole-unit currency, a comma before a point otherwise.
	if (digits === 0 ? /^\d{1,3}([.,]\d{3})+$/.test(typed) : /^\d{1,3}(,\d{3})+\.\d{1,2}$/.test(typed)) typed = typed.replace(digits === 0 ? /[.,]/g : /,/g, '');
	const match = new RegExp(`^(\\d+)(?:[.,](\\d{1,${digits || 1}}))?$`).exec(typed);
	if (!match || (digits === 0 && match[2] !== undefined)) return null;
	const whole = Number(match[1]);
	const fraction = digits === 0 ? 0 : Number((match[2] ?? '').padEnd(2, '0'));
	const amount = digits === 0 ? whole : whole * 100 + fraction;
	return amount > 0 ? amount : null;
}

/** Reads a field that liveAmount groups: its commas are always thousands, so 1,500 is 1500 even where the currency has decimals. */
export function parseLive(text: string, currency: string): number | null {
	return parseMoney(text.replace(/^\d{1,3}(,\d{3})+(?=\.|$)/, (m) => m.replace(/,/g, '')), currency);
}

/** An amount with thousands separators and no symbol, for a price field: 1500000 VND is "1,500,000". */
export function groupedAmount(amount: number, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	return numberFormat({ minimumFractionDigits: digits, maximumFractionDigits: digits }).format(digits === 0 ? amount : amount / 100);
}

/** The short sign of a currency: "₫" for VND, "$" for USD. */
export function currencySymbol(currency: string): string {
	try {
		return numberFormat({ style: 'currency', currency, currencyDisplay: 'narrowSymbol' }).formatToParts(1).find((p) => p.type === 'currency')?.value ?? currency;
	} catch {
		return currency;
	}
}

/** Typed text regrouped as the person types: "1234567" is "1,234,567"; decimals only where the currency has them. */
export function liveAmount(text: string, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	const parts = numberFormat().formatToParts(1000.5);
	const group = parts.find((p) => p.type === 'group')?.value ?? ',';
	const decimal = parts.find((p) => p.type === 'decimal')?.value ?? '.';
	const marks = [decimal, ...(group === '.' ? [] : ['.'])];
	const at = digits ? text.split('').findIndex((c) => marks.includes(c)) : -1;
	const whole = (at < 0 ? text : text.slice(0, at)).replace(/\D/g, '').replace(/^0+(?=\d)/, '');
	const fraction = at < 0 ? null : text.slice(at + 1).replace(/\D/g, '').slice(0, digits);
	const grouped = whole ? numberFormat({ maximumFractionDigits: 0 }).format(BigInt(whole)) : fraction === null ? '' : '0';
	return fraction === null ? grouped : grouped + decimal + fraction;
}

/** Text typed in a liveAmount field, read back as an amount in the smallest unit, or null. */
export function parseLive(text: string, currency: string): number | null {
	const parts = numberFormat().formatToParts(1000.5);
	const group = parts.find((p) => p.type === 'group')?.value ?? ',';
	const decimal = parts.find((p) => p.type === 'decimal')?.value ?? '.';
	return parseMoney(text.split(group).join('').replace(/\s/g, '').replace(decimal, '.'), currency);
}

/** An amount in the smallest unit, written the way a person types it into a field: 24000 USD is 240.00. */
export function plainAmount(amount: number, currency: string): string {
	return zeroDecimal.has(currency) ? String(amount) : (amount / 100).toFixed(2);
}


/** The price of one meter unit. It is stored in thousandths of the smallest unit: 15000 USD is $0.15. */
export function formatUnitPrice(milli: number, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	return numberFormat({ style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: digits + 3 }).format(milli / (1000 * 10 ** digits));
}

/** Typed text as a unit price, or null. A currency without decimals takes whole numbers, and "1,500" is refused. */
export function parseUnitPrice(text: string, currency: string): number | null {
	const whole = zeroDecimal.has(currency);
	const match = (whole ? /^\d{1,9}$/ : /^(?!\d+,\d{3}$)\d{1,9}(?:[.,]\d{1,5})?$/).exec(text.trim());
	const milli = match ? Math.round(Number(match[0].replace(',', '.')) * (whole ? 1000 : 100000)) : 0;
	return milli > 0 ? milli : null;
}

/** A count or weight regrouped as the person types: "1234.5" is "1,234.5". Up to 3 decimals. */
export function liveQuantity(text: string): string {
	const [whole, ...rest] = text.replace(/[^\d.]/g, '').split('.');
	const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',');
	return rest.length ? `${grouped}.${rest.join('').slice(0, 3)}` : grouped;
}

/** Reads a typed quantity back, or null when it is empty or not a number. */
export function parseQuantity(text: string): number | null {
	const n = Number(text.replace(/,/g, ''));
	return text.trim() === '' || Number.isNaN(n) ? null : n;
}
