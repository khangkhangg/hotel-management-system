/** The policy texts a hotel writes, in the order a guest reads them. "policies" is the old free text, shown as Other. */
export const POLICY_FIELDS = ['checkIn', 'checkOut', 'children', 'pets', 'smoking', 'houseRules', 'paymentDeposit', 'policies'];

/** The texts that have words: the guest's language first, then the hotel's, then English, then any. */
export function policyItems(texts: Record<string, Record<string, string>>, locale: string, hotelLocale: string): [string, string][] {
	return POLICY_FIELDS.map((f): [string, string] => [f, [locale, hotelLocale, 'en', ...Object.keys(texts)].map((l) => texts[l]?.[f]).find(Boolean) ?? '']).filter(([, text]) => text);
}
