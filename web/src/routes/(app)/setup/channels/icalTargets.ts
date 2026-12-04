export type Room = { roomTypeId: string; name: string; rooms: { roomId: string; number: string }[] };
type Label = { any: (type: string) => string; room: (number: string, type: string) => string };

/** Choices for one calendar link: a whole room type ("t:id") or one room ("r:id"). */
export const importTargets = (types: Room[], label: Label) =>
	types.flatMap((t) => [
		{ id: `t:${t.roomTypeId}`, label: label.any(t.name) },
		...t.rooms.map((r) => ({ id: `r:${r.roomId}`, label: label.room(r.number, t.name) }))
	]);

export const importBody = (target: string, name: string, url: string) => {
	const id = target.slice(2);
	return target.startsWith('r:') ? { roomId: id, name, url } : { roomTypeId: id, name, url };
};
