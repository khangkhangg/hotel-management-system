// Room offers on the booking page. The shapes follow api/internal/meals/guest.go.
export type Dish = { id: string; name: string; allergens: string[]; allergensRecorded: boolean; isDefault: boolean };
export type Meal = { packageId: string; name: string; date: string; from: string; to: string; perPerson: boolean; dishes: Dish[]; items: string[]; choices: { count: number; dishes: Dish[] }[] };
export type Offer = { id: string; name: string; description: string; total: number; allergens: string[]; meals: Meal[] };
type T = (key: string, params?: Record<string, string | number>) => string;

export const day = (date: string, locale: string) => new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric', timeZone: 'UTC' }).format(new Date(date));

export const mealWhen = (m: Meal, locale: string, t: T) =>
	t(m.to ? 'guest.offer.when' : 'guest.offer.at', { meal: m.name, date: day(m.date, locale), from: m.from, to: m.to });

export const allergenLine = (d: Dish, locale: string, t: T) =>
	!d.allergensRecorded
		? t('guest.offer.unrecorded')
		: d.allergens.length
			? t('guest.offer.contains', { list: new Intl.ListFormat(locale, { type: 'unit' }).format(d.allergens.map((a) => t(`guest.allergen.${a}`))) })
			: t('guest.offer.noAllergens');

/** Where one "dish" question of the form keeps its answer. */
export const slotKey = (meal: number, choice: number, n: number) => `${meal}.${choice}.${n}`;

export const chosenDish = (picked: Record<string, string>, key: string, dishes: Dish[]) => picked[key] ?? (dishes.find((d) => d.isDefault) ?? dishes[0]).id;

export const picksOf = (offer: Offer, picked: Record<string, string>) =>
	offer.meals.flatMap((m, i) => {
		const dishes = m.choices.flatMap((c, j) => Array.from({ length: c.count }, (_, n) => chosenDish(picked, slotKey(i, j, n), c.dishes)));
		return dishes.length
			? [{ packageId: m.packageId, date: m.date, dishes: [...new Set(dishes)].map((dishId) => ({ dishId, portions: dishes.filter((d) => d === dishId).length })) }]
			: [];
	});
