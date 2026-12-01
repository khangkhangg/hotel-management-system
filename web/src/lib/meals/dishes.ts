import { t } from '#lib/i18n.ts';

export type Ingredient = { id: string; name: string; kind: string; unit: string; packSize: number; unitCost?: number; grade: string; qualityNote: string };
export type Line = { ingredientId: string; name: string; unit: string; grade: string; qualityNote: string; quantity: number; unitCost?: number };
export type Dish = { id: string; name: string; names?: Record<string, string>; allergens: string[]; allergensRecorded: boolean; inUse: boolean; hasPhoto: boolean; cost?: number; lines: Line[] };

export type Part = { dishId: string | null; name: string; cost?: number; quantity: number; day: string; choice: number; isDefault: boolean; priceShare: number; vatPercent: number | null };
export type Package = {
	id: string; name: string; category: string; priceModel: string; price: number; active: boolean; mealSlot: string;
	cutoffHours: number | null; noticeHours: number | null; staffOwner: string | null; setupNote: string; needsApproval?: boolean; dailyLimit?: number | null; description: string; hasPhoto: boolean; cost?: number; marginPct?: number;
	parts: Part[]; roomTypeIds: string[]; roomIds: string[];
};

export type OfferItem = { packageId: string; day: string; time: string };
export type Offer = {
	id: string; name: string; ratePlanIds: string[]; addedPrice: number; priceModel: string; saleFrom: string; saleTo: string; minNights: number; onSale: boolean;
	description: string; hasPhoto: boolean; items: OfferItem[]; cost?: number; margin?: number; marginPct?: number;
};
export type OfferPlan = { id: string; name: string; roomTypeId: string; roomType: string; price: number | null; freeCancelDays: number | null; penalty: string };

export const allergenLabel = (code: string) => t(`meals.allergen.${code}`);

/** "None of these" is an answer; a dish nobody has checked says so. */
export const allergenText = (d: Dish) =>
	!d.allergensRecorded ? t('meals.dishes.notRecorded') : d.allergens.map(allergenLabel).join(', ') || t('meals.dishes.none');

// Amounts and pack sizes are kept in thousandths of the unit, so a kg ingredient is typed in grams.
export const amountUnit = (unit: string) => t(`meals.amount.${unit}`);
export const toAmount = (quantity: number, unit: string) => String(unit === 'each' ? quantity / 1000 : quantity);
export const toQuantity = (amount: string, unit: string) => Math.round(Number(amount.replace(',', '.')) * (unit === 'each' ? 1000 : 1)) || 0;
