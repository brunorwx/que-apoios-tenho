// Plain-language definitions for terms that appear in the questions and results.
export const glossary = {
	ias: {
		short: 'IAS',
		text: 'Indexante dos Apoios Sociais: um valor de referência (537,13 € em 2026) usado para calcular limites de muitos apoios.'
	},
	agregado: {
		short: 'agregado',
		text: 'As pessoas que vivem consigo e partilham despesas: normalmente o casal e os filhos ou outros dependentes.'
	},
	esforco: {
		short: 'taxa de esforço',
		text: 'A parte do rendimento mensal que vai para a renda. Por exemplo, renda de 600 € com rendimento de 1 500 € = 40 %.'
	},
	escalao: {
		short: 'escalão',
		text: 'Patamar de rendimento usado para decidir o valor de um apoio: quanto mais baixo o escalão, maior o apoio.'
	},
	rmr: {
		short: 'renda máxima de referência',
		text: 'Valor máximo de renda considerado pelo Porta 65 para o seu concelho e tipologia (T0 a T5).'
	},
	kva: {
		short: 'potência contratada',
		text: 'Aparece na fatura da eletricidade em kVA (por exemplo 3,45 ou 6,9 kVA).'
	},
	catAB: {
		short: 'categorias A e B',
		text: 'A: trabalho por conta de outrem (salário). B: trabalho independente (recibos verdes). Indique valores brutos anuais.'
	},
	dependente: {
		short: 'dependente',
		text: 'Está incluído na declaração de IRS dos pais em vez de entregar a sua própria declaração.'
	}
} as const;

export type GlossaryKey = keyof typeof glossary;

export const glossaryEn: Record<GlossaryKey, { short: string; text: string }> = {
	ias: { short: 'IAS', text: 'Social support index: a reference value (537,13 € in 2026) used to set the limits of many supports.' },
	agregado: { short: 'household', text: 'The people who live with you and share expenses: usually a couple and their children or other dependents.' },
	esforco: { short: 'effort rate', text: 'The share of monthly income spent on rent. E.g. 600 € rent on 1 500 € income = 40 %.' },
	escalao: { short: 'bracket', text: 'Income band used to set a support amount: the lower the bracket, the higher the support.' },
	rmr: { short: 'maximum reference rent', text: 'Maximum rent Porta 65 considers for your municipality and typology (T0 to T5).' },
	kva: { short: 'contracted power', text: 'Shown on your electricity bill in kVA (e.g. 3,45 or 6,9 kVA).' },
	catAB: { short: 'categories A and B', text: 'A: employment (salary). B: self-employment (recibos verdes). Use gross annual amounts.' },
	dependente: { short: 'dependent', text: 'You are included on your parents’ IRS return instead of filing your own.' }
};
