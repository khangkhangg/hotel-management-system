// A walk-in is booked, roomed and checked in as one job (docs/journeys.md F5). Each step is its own request, so a step
// that fails leaves the steps before it done and reports the error; nothing is hidden or retried.
type Api = { get: <T>(path: string) => Promise<T>; post: <T>(path: string, body?: unknown) => Promise<T> };

export async function createStay(api: Api, body: unknown, checkIn: boolean): Promise<{ id: string; checkedIn: boolean; noRoom?: boolean }> {
	const { id } = await api.post<{ id: string }>('/api/reservations', body);
	if (!checkIn) return { id, checkedIn: false };
	const free = await api.get<{ id: string }[]>(`/api/reservations/${id}/free-rooms`);
	if (!free.length) return { id, checkedIn: false, noRoom: true };
	await api.post(`/api/reservations/${id}/assign`, { roomId: free[0].id });
	await api.post(`/api/reservations/${id}/check-in`);
	return { id, checkedIn: true };
}
