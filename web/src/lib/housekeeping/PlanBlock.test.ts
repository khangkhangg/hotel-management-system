import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import PlanBlock from './PlanBlock.svelte';

const plan = { asOf: '08:00', applied: false, lanes: [], noCleaner: [], off: [], atLimit: [] };

test('an empty plan blames the missing housekeepers only when there are none', () => {
	render(PlanBlock, { plan: { ...plan, cleaners: 2 }, onchange: () => {} });
	expect(screen.queryByText(/Nobody is on shift/)).not.toBeInTheDocument();
	expect(screen.getByText('No room with an arrival today needs a plan.')).toBeInTheDocument();
});

test('with nobody on shift the plan says so', () => {
	render(PlanBlock, { plan: { ...plan, cleaners: 0 }, onchange: () => {} });
	expect(screen.getByText(/Nobody is on shift for housekeeping/)).toBeInTheDocument();
});

test('with nobody on shift the plan links to the schedule, the next step', () => {
	render(PlanBlock, { plan: { ...plan, cleaners: 0 }, onchange: () => {} });
	expect(screen.getByRole('link', { name: 'Open the schedule' })).toHaveAttribute('href', '/team/schedule');
});
