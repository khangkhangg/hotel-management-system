export type PlanRoom = { roomId: string; number: string; arrival: string; readyBy: string; lateMinutes: number; guestIn?: boolean };
export type Lane = { id: string; name: string; minutes: number; finishes: string; rooms: PlanRoom[] };
export type Plan = { asOf: string; applied: boolean; cleaners: number; lanes: Lane[]; noCleaner: PlanRoom[]; off: { id: string; name: string; from: string }[]; atLimit: { name: string; hours: number; limit: number }[] };

// Rooms whose guest arrives before the room is ready, the latest first.
export const atRisk = (p: Plan) =>
	p.lanes.flatMap((l) => l.rooms.filter((r) => r.lateMinutes > 0).map((r) => ({ ...r, cleaner: l.name }))).sort((a, b) => b.lateMinutes - a.lateMinutes);

// Cleaners are on shift and nothing needs planning: the card has nothing to say.
export const planIdle = (p: Plan) => p.cleaners > 0 && !p.lanes.length && !p.noCleaner.length && !p.off.length && !p.atLimit.length;
