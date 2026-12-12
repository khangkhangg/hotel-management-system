import { expect, test } from 'vitest';
import { stepKey } from './channelSteps.ts';

test('the catalogue sentences are recognised, with the site name pulled out', () => {
	expect(stepKey('List your hotel on Traveloka.', 'Traveloka')).toEqual({ key: 'channels.stepList' });
	expect(stepKey('This system cannot connect to Grab yet.', 'Grab')).toEqual({ key: 'channels.stepNoLink' });
	expect(stepKey('Connect this system to that channel manager.', 'Agoda')).toEqual({ key: 'channels.stepConnectManager' });
	expect(stepKey('A sentence only the hotel wrote.', 'Agoda')).toBeNull();
});
