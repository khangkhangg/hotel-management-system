/** What the desk is told about a guest who has stayed here before: the finished stays and the last day one ended. */
export const returning = (stays: { status: string; to: string }[]): { count: number; last: string } | null => {
	const done = stays.filter((s) => s.status === 'checked_out');
	return done.length ? { count: done.length, last: done.map((s) => s.to).sort().at(-1)! } : null;
};
