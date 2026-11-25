type Task = { roomNumber: string; arrivalToday: boolean; status: string };

/** Open rooms with a guest arriving today first, then the rest by room number, finished rooms last. */
export const cleaningOrder = <T extends Task>(tasks: T[]): T[] =>
	[...tasks].sort((a, b) => Number(a.status === 'done') - Number(b.status === 'done') || Number(b.arrivalToday) - Number(a.arrivalToday) || a.roomNumber.localeCompare(b.roomNumber, undefined, { numeric: true }));

type Job = Task & { assignedTo: string | null };

/** A housekeeper sees their own rooms first, then rooms nobody has taken, and not another person's. Everyone else sees all of them. */
export function forPerson<T extends Job>(tasks: T[], me: string, role: string): T[] {
	if (role !== 'housekeeping') return cleaningOrder(tasks);
	return [...cleaningOrder(tasks.filter((t) => t.assignedTo === me)), ...cleaningOrder(tasks.filter((t) => t.assignedTo === null))];
}
