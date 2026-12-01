// Questionnaire answers. They live only in this tab's memory: nothing is
// written to storage or sent over the network. reset() wipes them.

export type Tenure = 'renting' | 'buying' | 'owner' | 'other' | '';

export interface AdultAnswers {
	id: string;
	age: number | null;
	irsDependent: boolean;
	incomeA: number | null;
	incomeB: number | null;
	incomePension: number | null;
	/** Years already declared with category A/B income (IRS Jovem); null = "não sei". */
	priorYears: number | null;
}

export interface Answers {
	year: number;
	municipality: string;
	adults: AdultAnswers[];
	childrenAges: (number | null)[];
	singleParent: boolean;
	priorYearIncome: number | null;
	tenure: Tenure;
	rent: number | null;
	rentContractDate: string;
	typology: number | null;
	price: number | null;
	firstHome: boolean;
	buyerIds: string[];
	kva: string;
	hasGas: boolean;
	electricityBill: number | null;
	gasBill: number | null;
	benefits: string[];
}

function newAdult(i: number): AdultAnswers {
	return { id: `a${i + 1}`, age: null, irsDependent: false, incomeA: null, incomeB: null, incomePension: null, priorYears: null };
}

function initial(): Answers {
	return {
		year: 2026,
		municipality: '',
		adults: [newAdult(0)],
		childrenAges: [],
		singleParent: false,
		priorYearIncome: null,
		tenure: '',
		rent: null,
		rentContractDate: '',
		typology: null,
		price: null,
		firstHome: true,
		buyerIds: [],
		kva: '',
		hasGas: false,
		electricityBill: null,
		gasBill: null,
		benefits: []
	};
}

export const answers: Answers = $state(initial());

export function reset(): void {
	Object.assign(answers, initial());
}

export function setAdultCount(n: number): void {
	while (answers.adults.length < n) answers.adults.push(newAdult(answers.adults.length));
	answers.adults.length = n;
	if (n > 1) answers.singleParent = false;
	answers.buyerIds = answers.buyerIds.filter((id) => answers.adults.some((a) => a.id === id));
}

const money = (v: number | null) => (v == null || Number.isNaN(v) ? undefined : String(v));

/** Builds the engine's HouseholdInput JSON from the answers. */
export function toHousehold(a: Answers) {
	return {
		year: a.year,
		municipality: a.municipality || undefined,
		single_parent: a.singleParent || undefined,
		adults: a.adults.map((ad) => ({
			id: ad.id,
			age_on_31_dec: ad.age ?? 0,
			irs_dependent: ad.irsDependent || undefined,
			income_cat_a: money(ad.incomeA) ?? '0',
			income_cat_b: money(ad.incomeB) ?? '0',
			income_pension: money(ad.incomePension) ?? '0',
			prior_years_with_ab_income: ad.priorYears ?? undefined
		})),
		children: a.childrenAges.filter((x): x is number => x != null).map((age) => ({ age })),
		prior_year_income: money(a.priorYearIncome),
		housing: {
			tenure: a.tenure,
			rent:
				a.tenure === 'renting' && a.rent != null
					? { monthly: String(a.rent), contract_date: a.rentContractDate || undefined, typology: a.typology ?? undefined }
					: undefined,
			purchase:
				a.tenure === 'buying' && a.price != null
					? { price: String(a.price), first_own_permanent_home: a.firstHome, buyer_ids: a.buyerIds.length ? a.buyerIds : undefined }
					: undefined
		},
		energy: {
			contracted_power_kva: a.kva || undefined,
			has_natural_gas: a.hasGas || undefined,
			monthly_electricity_bill: money(a.electricityBill),
			monthly_gas_bill: a.hasGas ? money(a.gasBill) : undefined
		},
		current_benefits: a.benefits.length ? a.benefits : undefined
	};
}

/** IRS Jovem question only matters for adults up to 36 with category A/B income. */
export function needsIRSJovemStep(a: Answers): boolean {
	return a.adults.some((ad) => (ad.age ?? 99) <= 36 && ((ad.incomeA ?? 0) > 0 || (ad.incomeB ?? 0) > 0) && !ad.irsDependent);
}
