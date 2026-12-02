// The theme and hotel colour of a booking page, put on <html> before the page renders.
import { themeNames, type ThemeName } from '#lib/guest/themes/names.ts';
import { themeFor } from '#lib/guest/themes/index.ts';
import { apiOrigin } from './origin.ts';
import { direction, pickLocale } from '#lib/guest/locale.ts';

const brandDefault = '#1F5F4F';
const known = (name: unknown): name is ThemeName => themeNames.includes(name as ThemeName);

export async function guestLook(url: URL, fetch: typeof globalThis.fetch, acceptLanguage = ''): Promise<{ attrs: string; themeColor: string; lang: string; dir: string }> {
	const slug = url.pathname.match(/^\/book\/([^/]+)/)?.[1];
	if (!slug) return { attrs: '', themeColor: brandDefault, lang: 'en', dir: 'ltr' };
	let site: { theme?: string; color?: string } = {};
	let defaultLocale = 'en';
	try {
		const res = await fetch(`${apiOrigin()}/api/public/${slug}`);
		if (res.ok) {
			const info = await res.json();
			site = info.site ?? {};
			defaultLocale = info.defaultLocale ?? 'en';
		}
	} catch {
		// the page itself reports an API that is down
	}
	const asked = url.searchParams.get('preview') === '1' ? url.searchParams.get('theme') : null;
	const theme = known(asked) ? asked : known(site.theme) ? site.theme : 'classic';
	// Only 6 hex digits reach the style attribute.
	const color = /^#[0-9a-fA-F]{6}$/.test(site.color ?? '') ? site.color! : '';
	// shortcut: the browser's languages are read in the order sent, q values ignored.
	const lang = pickLocale({ url: url.searchParams.get('lang') ?? undefined, browser: acceptLanguage.split(',').map((t) => t.split(';')[0].trim()), fallback: defaultLocale });
	return {
		lang,
		dir: direction(lang),
		attrs: `data-theme="${theme}" data-brand-scope${color ? ` style="--brand:${color}"` : ''}`,
		themeColor: (themeFor(theme).name === theme ? themeFor(theme).themeColor : null) ?? (color || brandDefault)
	};
}
