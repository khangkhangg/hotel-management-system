/** The room type a line is for, when that line holds more guests than the room sleeps. */
export const tooManyGuests = (l: { roomType: string; adults: string; children: string }, types: { id: string; name: string; maxGuests: number }[]) => {
	const t = types.find((x) => x.id === l.roomType);
	return t && +l.adults + +l.children > t.maxGuests ? { name: t.name, max: t.maxGuests } : null;
};
