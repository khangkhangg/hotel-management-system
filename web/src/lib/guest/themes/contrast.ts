// Contrast of theme colours, computed as the browser mixes them.
const toLinear = (v: number) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
const toGamma = (v: number) => (v <= 0.0031308 ? v * 12.92 : 1.055 * v ** (1 / 2.4) - 0.055);
const channels = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);

export function ratio(fg: string, bg: string): number {
	const [hi, lo] = [fg, bg]
		.map((c) => {
			const [r, g, b] = channels(c).map(toLinear);
			return 0.2126 * r + 0.7152 * g + 0.0722 * b;
		})
		.sort((a, b) => b - a);
	return (hi + 0.05) / (lo + 0.05);
}

function oklch(hex: string): [number, number, number] {
	const [r, g, b] = channels(hex).map(toLinear);
	const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
	const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
	const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
	const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
	const A = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
	const B = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
	return [L, Math.hypot(A, B), Math.atan2(B, A)];
}

/** color-mix(in oklch, a aPercent%, b). */
export function mixOklch(a: string, b: string, aPercent: number): string {
	const p = aPercent / 100;
	const [x, y] = [oklch(a), oklch(b)];
	// A grey has no hue, so it takes the other colour's.
	const hx = x[1] < 1e-4 ? y[2] : x[2];
	const hy = y[1] < 1e-4 ? hx : y[2];
	let turn = hy - hx;
	if (turn > Math.PI) turn -= 2 * Math.PI;
	if (turn < -Math.PI) turn += 2 * Math.PI;
	const L = x[0] * p + y[0] * (1 - p);
	const C = x[1] * p + y[1] * (1 - p);
	const h = hx + turn * (1 - p);
	const [A, B] = [C * Math.cos(h), C * Math.sin(h)];
	const l = (L + 0.3963377774 * A + 0.2158037573 * B) ** 3;
	const m = (L - 0.1055613458 * A - 0.0638541728 * B) ** 3;
	const s = (L - 0.0894841775 * A - 1.291485548 * B) ** 3;
	const rgb = [4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s, -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s, -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s];
	// shortcut: colours outside sRGB are clipped, not gamut mapped as CSS does, replace if a pair sits within 0.1 of its limit.
	return '#' + rgb.map((v) => Math.round(Math.min(1, Math.max(0, toGamma(v))) * 255).toString(16).padStart(2, '0')).join('').toUpperCase();
}

function colour(value: string, tokens: Map<string, string>, brand: string): string {
	const v = value.trim();
	if (v === 'var(--brand)') return brand;
	if (v === 'white') return '#FFFFFF';
	if (v === 'black') return '#000000';
	if (/^#[0-9a-fA-F]{6}$/.test(v)) return v.toUpperCase();
	const name = v.match(/^var\((--[\w-]+)\)$/)?.[1];
	if (name && tokens.has(name)) return colour(tokens.get(name)!, tokens, brand);
	const mix = v.match(/^color-mix\(in oklch,\s*(.+?)\s+(\d+)%,\s*(.+)\)$/);
	if (mix) return mixOklch(colour(mix[1], tokens, brand), colour(mix[3], tokens, brand), +mix[2]);
	throw new Error(`contrast: cannot read the colour "${value}"`);
}

/** The pairs that stay under their minimum with this brand. Later declarations in css win. */
export function lowPairs(css: string, pairs: [fg: string, bg: string, min: number][], brand: string): string[] {
	const tokens = new Map([...css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/(--[\w-]+)\s*:\s*([^;}]+)[;}]/g)].map((m) => [m[1], m[2]]));
	return pairs.flatMap(([fg, bg, min]) => {
		const got = ratio(colour(`var(${fg})`, tokens, brand), colour(`var(${bg})`, tokens, brand));
		return got < min ? [`${fg} on ${bg} with ${brand}: ${got.toFixed(2)} < ${min}`] : [];
	});
}
