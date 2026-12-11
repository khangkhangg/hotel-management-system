// Runs the Playwright specs that skip themselves unless HOTEL_DEMO=1 or E2E_DEMO=1. Extra arguments go to playwright.
// The two switches seed the same hotel with clashing booking codes, so each one gets its own run and its own server.
import { readdirSync, readFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const files = readdirSync('e2e').filter((f) => f.endsWith('.spec.ts'));
let status = 0;
for (const flag of ['HOTEL_DEMO', 'E2E_DEMO']) {
	const gate = new RegExp(`process\\.env\\.${flag} !== '1'`);
	const specs = files.filter((f) => gate.test(readFileSync(`e2e/${f}`, 'utf8'))).map((f) => `e2e/${f}`);
	const run = spawnSync('npx', ['playwright', 'test', ...specs, ...process.argv.slice(2)], { stdio: 'inherit', shell: true, env: { ...process.env, [flag]: '1' } });
	status ||= run.status ?? 1;
}
process.exit(status);
