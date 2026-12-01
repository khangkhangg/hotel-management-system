import { api, ApiError } from '../api.ts';

/** One tap made without a connection: sent again, in the order it was made, when the connection is back. */
export type Change = {
	id: string;
	kind: 'task' | 'hold' | 'inspection' | 'meal';
	method: 'PATCH' | 'PUT' | 'POST';
	path: string;
	body: unknown;
	room: string;
	label: string;
	error?: string;
};

type Store = Pick<Storage, 'getItem' | 'setItem'>;
// One list per person: a phone shared at the desk must never send one person's taps as another.
const key = (user: string) => `hotel.offline.queue.${user}`;

export function loadQueue(user: string, storage: Store = localStorage): Change[] {
	if (!user) return [];
	try {
		const v = JSON.parse(storage.getItem(key(user)) ?? '[]');
		return Array.isArray(v) ? v : [];
	} catch {
		return []; // storage blocked or damaged: start with nothing waiting
	}
}

export function saveQueue(q: Change[], user: string, storage: Store = localStorage) {
	if (!user) return;
	try {
		storage.setItem(key(user), JSON.stringify(q));
	} catch {
		/* storage blocked: the queue lives until the page closes */
	}
}

export const enqueue = (q: Change[], c: Change): Change[] => [...q, c];

export type Result = { sent: number; failed: Change[]; left: Change[] };

/**
 * Sends the changes in order. A change the server refuses (4xx) is dropped and reported, and the
 * rest still go. No connection, a server error or a lost session stops the run and keeps the
 * rest for later.
 */
export async function flush(q: Change[], send: (c: Change) => Promise<unknown>): Promise<Result> {
	const r: Result = { sent: 0, failed: [], left: [] };
	for (let i = 0; i < q.length; i++) {
		try {
			await send(q[i]);
			r.sent++;
		} catch (e) {
			if (e instanceof ApiError && e.status >= 400 && e.status < 500 && e.status !== 401) {
				r.failed.push({ ...q[i], error: e.message });
				continue;
			}
			r.left = q.slice(i);
			break;
		}
	}
	return r;
}

/** The list as it will be once the waiting task changes are sent. */
export function applyPending<T extends { id: string; status: string }>(tasks: T[], q: Change[]): T[] {
	const status = new Map<string, string>();
	for (const c of q) {
		const id = c.kind === 'task' ? c.path.split('/').pop() : undefined;
		if (id) status.set(id, (c.body as { status: string }).status);
	}
	return tasks.map((x) => (status.has(x.id) ? { ...x, status: status.get(x.id)! } : x));
}

/** The holds as they will be once the waiting hold changes are sent. */
export function applyHolds<T extends { roomId: string; hold: string; reason: string }>(holds: T[], q: Change[]): T[] {
	let out = holds;
	for (const c of q) {
		if (c.kind !== 'hold') continue;
		const roomId = c.path.split('/').pop()!;
		const hold = (c.body as { hold: string }).hold;
		out = out.filter((h) => h.roomId !== roomId);
		if (hold) out = [...out, { roomId, hold, reason: '' } as T];
	}
	return out;
}

/** The rooms whose inspection is waiting to be sent: the sheet shows them as checked, not yet sent. */
export const inspectedRooms = (q: Change[]): Set<string> => new Set(q.filter((c) => c.kind === 'inspection').map((c) => c.path.split('/')[3]));

/** Sends one waiting change with its own id as the key, so a send that was lost on the way back is not applied twice. */
export const sendChange = (c: Change) =>
	c.method === 'PUT' ? api.put(c.path, c.body, c.id) : c.method === 'POST' ? api.post(c.path, c.body, c.id) : api.patch(c.path, c.body, c.id);
