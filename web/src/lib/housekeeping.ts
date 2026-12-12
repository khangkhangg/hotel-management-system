type Task = { roomNumber: string; arrivalToday: boolean; status: string };

/** Open rooms with a guest arriving today first, then the rest by room number, finished rooms last. */
/** The one count of cleans still to do. Overview, Today and Housekeeping all say this number. */
export const openCleans = (tasks: { status: string }[]): number => tasks.filter((x) => x.status !== 'done').length;

export const cleaningOrder = <T extends Task>(tasks: T[]): T[] =>
	[...tasks].sort((a, b) => Number(a.status === 'done') - Number(b.status === 'done') || Number(b.arrivalToday) - Number(a.arrivalToday) || a.roomNumber.localeCompare(b.roomNumber, undefined, { numeric: true }));

type Job = Task & { assignedTo: string | null };

/** A housekeeper sees their own rooms first, then rooms nobody has taken, and not another person's. Everyone else sees all of them. */
/** The same list in two groups: the housekeeper's own rooms, then the rest. Others get one group. */
export function yoursAndRest<T extends Job>(tasks: T[], me: string, role: string): { yours: T[]; rest: T[] } {
	const list = forPerson(tasks, me, role);
	if (role !== 'housekeeping') return { yours: [], rest: list };
	return { yours: list.filter((t) => t.assignedTo === me), rest: list.filter((t) => t.assignedTo !== me) };
}

export function forPerson<T extends Job>(tasks: T[], me: string, role: string): T[] {
	if (role !== 'housekeeping') return cleaningOrder(tasks);
	return [...cleaningOrder(tasks.filter((t) => t.assignedTo === me)), ...cleaningOrder(tasks.filter((t) => t.assignedTo === null))];
}
