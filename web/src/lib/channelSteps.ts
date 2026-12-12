/** The channel catalogue sends its steps in English. These are the sentences that repeat for every site; the rest stay as sent. */
export function stepKey(sentence: string, name: string): { key: string } | null {
	const known: Record<string, string> = {
		[`List your hotel on ${name}.`]: 'channels.stepList',
		[`Ask a channel manager that serves your country to connect ${name} to your hotel.`]: 'channels.stepAskManager',
		'Connect this system to that channel manager.': 'channels.stepConnectManager',
		[`This system cannot connect to ${name} yet.`]: 'channels.stepNoLink',
		[`Ask ${name} whether it works with a channel manager, then connect through that channel manager.`]: 'channels.stepAskSite',
		'Until then, change rooms and prices in their own extranet.': 'channels.stepExtranet'
	};
	return known[sentence] ? { key: known[sentence] } : null;
}
