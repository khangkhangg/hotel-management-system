// Runs the Playwright specs that skip themselves unless HOTEL_DEMO=1 or E2E_DEMO=1. Extra arguments go to playwright.
import { readdirSync, readFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const specs = readdirSync('e2e')
	.filter((f) => f.endsWith('.spec.ts') && /process\.env\.(HOTEL_DEMO|E2E_DEMO) !== '1'/.test(readFileSync(`e2e/${f}`, 'utf8')))
	.map((f) => `e2e/${f}`);
const run = spawnSync('npx', ['playwright', 'test', ...specs, ...process.argv.slice(2)], {
	stdio: 'inherit',
	shell: true,
	env: { ...process.env, HOTEL_DEMO: '1', E2E_DEMO: '1' },
});
process.exit(run.status ?? 1);
