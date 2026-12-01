// Mirrors api.Response / domain.Result (Go). Money is a decimal string.
export type Status = 'eligible' | 'likely' | 'not_eligible' | 'need_more_info';
export type Mode = 'automatic' | 'apply' | 'optional';
export type Period = 'annual' | 'one_off' | 'pregnancy';

export interface Range {
	min: string;
	max: string;
}

export interface Reason {
	code: string;
	text: string;
	ref?: string;
}

export interface Result {
	rule_id: string;
	name: string;
	agency: string;
	mode: Mode;
	status: Status;
	period: Period;
	estimate_eur: Range;
	reasons: Reason[];
	near_miss?: { code: string; text: string; threshold?: string };
	deadline?: string;
	how_to_apply: { label: string; url: string };
	sources: { label: string; url: string; verified_on: string }[];
}

export interface EngineResponse {
	year: number;
	total_annual_eur: Range;
	total_one_off_eur: Range;
	results: Result[];
	rules_last_verified: string;
	disclaimer: string;
	total_notes?: string[];
}

export interface EngineMeta {
	years: number[];
	rules_last_verified: string;
	municipalities: string[];
	benefits: string[];
}
