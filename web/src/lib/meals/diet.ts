export type Diet = { person: number; status: string; allergens: string[] };
export type DietDraft = { person: number; status: string; picked: Record<string, boolean> };

export const dietDraft = (d: Diet, allergens: string[]): DietDraft => ({
	person: d.person,
	status: d.status,
	picked: Object.fromEntries(allergens.map((code) => [code, d.allergens.includes(code)]))
});

export const dietAnswer = (p: DietDraft): Diet => ({
	person: p.person,
	status: p.status,
	allergens: p.status === 'allergens' ? Object.keys(p.picked).filter((code) => p.picked[code]) : []
});

export const dietUnfinished = (people: DietDraft[]) => people.some((p) => p.status === 'allergens' && !dietAnswer(p).allergens.length);
