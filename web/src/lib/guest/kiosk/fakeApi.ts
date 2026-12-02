// A stand-in for the server in the tablet's tests: answers by "METHOD /path" and records the calls.
export type Reply = { status?: number; body?: unknown };
export function fakeApi(routes: Record<string, Reply | (() => Reply)>) {
	const calls: { key: string; body: unknown; headers: Record<string, string> }[] = [];
	let down = false;
	const fn = (async (url: string, init: RequestInit = {}) => {
		if (down) throw new TypeError('offline');
		const method = init.method ?? 'GET';
		const path = String(url).replace('/api/public/a1/kiosk', '');
		const key = `${method} ${path}`;
		if (path === '/api/csrf') return new Response(JSON.stringify({ token: 'tok' }));
		calls.push({ key, body: init.body ? JSON.parse(String(init.body)) : undefined, headers: (init.headers ?? {}) as Record<string, string> });
		const r = routes[key];
		const reply = typeof r === 'function' ? r() : (r ?? { status: 404, body: { error: { code: 'not_found' } } });
		return new Response(reply.status === 204 ? null : JSON.stringify(reply.body ?? {}), { status: reply.status ?? 200 });
	}) as unknown as typeof fetch;
	return { fetch: fn, calls, was: (key: string) => calls.some((c) => c.key === key), offline: (v: boolean) => (down = v) };
}

export const okVisit = {
	state: 'ok', session: 's1', firstName: 'Anna', arrival: '2026-12-02', departure: '2026-12-03', roomType: 'Deluxe', adults: 2, children: 0,
	done: [{ firstName: 'Anna' }], form: { country: '', fields: ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentType', 'documentNumber'], required: ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentType', 'documentNumber'], documents: ['passport', 'id_card', 'other'] },
	rules: 'No smoking.', signed: false, due: null
};
