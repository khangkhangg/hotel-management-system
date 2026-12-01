import type { Change } from '#lib/housekeeping/queue.ts';
import type { KitchenMeal } from './kitchen.ts';

// 1 key for the whole device, so sign-out removes every kept allergy line at once.
const KEY = 'hotel.offline.meals';
type Kept = { property: string; meal: KitchenMeal };

function read(user: string): Kept[] {
	try {
		const v = JSON.parse(localStorage.getItem(KEY) ?? 'null');
		return user && v?.user === user ? v.meals : [];
	} catch {
		return []; // storage blocked or damaged: nothing is kept
	}
}

const same = (m: KitchenMeal, date: string, slot: string) => m.date === date && m.slot === slot;

// shortcut: only the last 9 meals opened online are kept, fetch ahead if cooks need unopened ones offline.
export function keepMeal(user: string, property: string, meal: KitchenMeal) {
	if (!user) return;
	const others = read(user).filter((k) => k.property !== property || !same(k.meal, meal.date, meal.slot));
	try {
		localStorage.setItem(KEY, JSON.stringify({ user, meals: [{ property, meal }, ...others].slice(0, 9) }));
	} catch {
		/* storage blocked: the page shows only what it has loaded */
	}
}

/** The kept copy of a meal, or the last one kept when no date is asked for. */
export const keptMeal = (user: string, property: string, date: string, slot: string): KitchenMeal | null =>
	read(user).find((k) => k.property === property && (!date || same(k.meal, date, slot)))?.meal ?? null;

export function forgetMeals() {
	try {
		localStorage.removeItem(KEY);
	} catch {
		/* storage blocked: nothing was kept */
	}
}

type Tick = { date: string; slot: string; stay: string; room: string; dishes?: { dishId: string; portions: number }[] };

export const tickChange = (body: Tick, label: string): Change => ({ id: crypto.randomUUID(), kind: 'meal', method: 'POST', path: '/api/meals/serve', body, room: body.room, label });

/** The meal as it will be once the waiting served ticks are sent. */
export function withQueued(meal: KitchenMeal, queue: Change[]): KitchenMeal {
	const ticks = queue.filter((c) => c.kind === 'meal').map((c) => c.body as Tick).filter((b) => same(meal, b.date, b.slot));
	if (!ticks.length) return meal;
	const serving = meal.serving.map((r) => {
		const tick = r.status === 'waiting' && ticks.find((b) => b.stay === r.stay && b.room === r.room);
		if (!tick) return r;
		const served = (id: string, booked: number) => (tick.dishes ? (tick.dishes.find((d) => d.dishId === id)?.portions ?? 0) : booked);
		return { ...r, status: 'served' as const, queued: true, dishes: r.dishes.map((d) => ({ ...d, served: served(d.id, d.portions) })) };
	});
	return { ...meal, serving };
}
