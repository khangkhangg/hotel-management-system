// The staff app has no server render, so a denied screen would answer 200 like any page. This asks the API
// who is signed in and lets the hook answer 403 instead; the page still draws the who-to-ask text.
import { allowed, type Role } from '#lib/nav.ts';
import { apiOrigin } from './origin.ts';

type Me = { viewAs?: string; memberships: { role: string }[] };

// shortcut: the server cannot see which property the browser has chosen, so one allowed membership is enough.
export const denies = (me: Me, path: string): boolean => {
	if (path === '/') return false;
	const roles = (me.viewAs ? [me.viewAs] : me.memberships.map((m) => m.role)) as Role[];
	return !roles.some((r) => allowed(r, path));
};

/** 403 when the signed-in person's role may not open the address, otherwise 200. Any doubt gives 200. */
export async function deniedStatus(url: URL, fetch: typeof globalThis.fetch, cookie: string): Promise<number> {
	if (!cookie) return 200;
	try {
		const res = await fetch(`${apiOrigin()}/api/me`, { headers: { cookie } });
		return res.ok && denies(await res.json(), url.pathname) ? 403 : 200;
	} catch {
		return 200;
	}
}
