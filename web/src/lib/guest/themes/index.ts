// The registry. A theme is a folder with an index.ts, so adding one edits no shared file.
import type { Component } from 'svelte';
import type { Booking } from '../booking.svelte.ts';
import { themeNames, type ThemeName } from './names.ts';

export type GuestTheme = {
	name: ThemeName;
	themeColor: string | null; // null means the hotel colour
	Home: Component<{ b: Booking }>; // header, rooms step, footer
	Details: Component<{ b: Booking }>;
	Done: Component<{ b: Booking }>;
	pairs: [fg: string, bg: string, min: number][]; // token names, checked by contrast.test.ts
};

const found = import.meta.glob<{ default: GuestTheme }>('./*/index.ts', { eager: true });
export const themes: Partial<Record<ThemeName, GuestTheme>> = Object.fromEntries(Object.values(found).map((m) => [m.default.name, m.default]));

export function themeFor(name: string | undefined): GuestTheme {
	return (themeNames.some((n) => n === name) ? themes[name as ThemeName] : undefined) ?? themes.classic!;
}
