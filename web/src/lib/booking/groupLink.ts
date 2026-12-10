type Api = { get: <T>(path: string) => Promise<T>; post: <T>(path: string, body?: unknown) => Promise<T> };

// A booking started from a group's "Book a room" joins that group, so it uses the held rooms.
export async function linkToGroup(api: Api, group: string, reservationId: string) {
	const { code } = await api.get<{ code: string }>(`/api/reservations/${reservationId}`);
	await api.post(`/api/group-bookings/${group}/link`, { code });
}
