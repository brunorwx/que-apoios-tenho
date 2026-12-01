import type { EngineResponse } from './types.ts';

// UI state for the single-page flow (in memory only).
export const session: { view: 'intro' | 'form' | 'results'; response: EngineResponse | undefined } = $state({
	view: 'intro',
	response: undefined
});
