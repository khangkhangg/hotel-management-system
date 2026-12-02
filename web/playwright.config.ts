import { defineConfig } from '@playwright/test';

// The browser tests run the real API (api/cmd/e2e: a throwaway database and a fake mail sender) and the dev server.
// They use the Edge or Chrome that is already installed, so nothing is downloaded.
// E2E_API_PORT and E2E_WEB_PORT (default 8080 and 5173) let several copies of the app run side by side.
// E2E_REUSE=1 uses a server that is already running on those ports instead of starting one, for single specs while
// iterating. The full suite needs a fresh server each time, because its tests book rooms and are not repeatable.
const reuse = process.env.E2E_REUSE === '1';
const api = process.env.E2E_API_PORT ?? '8080';
const web = process.env.E2E_WEB_PORT ?? '5173';

export default defineConfig({
	testDir: 'e2e',
	globalSetup: './e2e/warmup.ts',
	workers: 1,
	reporter: 'list',
	// The journey and performance specs book guests and leave them in the hotel (stays today, dirty rooms), and the other
	// specs expect the quiet sample hotel. So they run after all the others, in this order.
	projects: [
		{ name: 'screens', testIgnore: /(journeys-.*|performance)\.spec\.ts/ },
		{ name: 'performance', testMatch: /performance\.spec\.ts/, dependencies: ['screens'] },
		{ name: 'journeys', testMatch: /journeys-.*\.spec\.ts/, dependencies: ['performance'] }
	],
	use: { baseURL: `http://127.0.0.1:${web}`, channel: process.env.E2E_BROWSER ?? 'msedge' },
	webServer: [
		{
			command: 'go run ./cmd/e2e',
			cwd: '../api',
			url: `http://127.0.0.1:${api}/api/health`,
			timeout: 180_000,
			reuseExistingServer: reuse,
			// A key for the channel journey: the setting exists, the booking site it is sent to does not (a .invalid address).
			env: { E2E_CHANNEL_KEY: 'e2e-not-a-real-key', SUPERADMIN_EMAILS: 'nobody@hotel.com' }
		},
		{
			command: `npm run dev -- --host 127.0.0.1 --port ${web} --strictPort`,
			url: `http://127.0.0.1:${web}/sign-in`,
			timeout: 120_000,
			reuseExistingServer: reuse,
			env: { API_ORIGIN: `http://127.0.0.1:${api}`, E2E_API_PORT: api }
		}
	]
});
