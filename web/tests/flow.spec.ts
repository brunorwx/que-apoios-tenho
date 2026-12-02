import { expect, test } from '@playwright/test';
import { fillYoungTenant } from './helpers';

test('young tenant sees grouped, explained results', async ({ page }) => {
	await fillYoungTenant(page);

	await expect(page.getByRole('heading', { name: /Já deve estar a receber/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /Pode pedir/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Apoio extraordinário à renda' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Porta 65 Jovem (apoio à renda)' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'IRS Jovem' })).toBeVisible();
	await expect(page.getByText(/Estimativa, não vinculativa/)).toBeVisible();
	await expect(page.getByText(/Total estimado por ano/)).toBeVisible();
});

test('delete everything clears answers', async ({ page }) => {
	await fillYoungTenant(page);
	await page.getByRole('button', { name: 'Apagar tudo' }).click();
	await expect(page.getByRole('button', { name: 'Começar' })).toBeVisible();
	await page.getByRole('button', { name: 'Começar' }).click();
	await expect(page.getByLabel('Concelho onde vive')).toHaveValue('');
});

test('validation asks for the age', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await expect(page.getByRole('alert')).toContainText('Indique a idade');
});

test('glossary terms explain jargon', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByRole('button', { name: /renda máxima de referência/ }).click();
	await expect(page.getByRole('note')).toContainText('Porta 65');
});

test('single parent sees Porta 65+ and the abono', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByLabel('Concelho onde vive').fill('Lisboa');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Adicionar criança' }).click();
	await page.getByLabel('Idade da criança 1 (anos)').fill('9');
	await page.getByLabel(/família monoparental/).check();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel(/Idade a 31 de dezembro/).fill('40');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel(/Salário \(categoria A\)/).fill('18000');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel('Arrendo a casa onde vivo').check();
	await page.getByLabel('Renda mensal, €').fill('900');
	await page.getByLabel('Data do contrato de arrendamento').fill('2024-01-01');
	await page.getByLabel('Tipologia').selectOption('2');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Ver resultados' }).click();
	await expect(page.getByRole('heading', { name: /Porta 65\+/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /Abono de família/ })).toBeVisible();
	await expect(page.getByText(/Não se acumula com o Porta 65 Jovem/)).toBeVisible();
});

test('pregnancy and a child needing therapy show the pré-natal and the bonificação', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel('2', { exact: true }).check();
	await page.getByRole('button', { name: 'Adicionar criança' }).click();
	await page.getByLabel('Idade da criança 1 (anos)').fill('4');
	await page.getByLabel(/precisa de apoio pedagógico ou terapêutico/).check();
	await page.getByLabel('Sim, gémeos').check();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel(/Idade a 31 de dezembro/).first().fill('32');
	await page.getByLabel(/Idade a 31 de dezembro/).nth(1).fill('33');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel(/Salário \(categoria A\)/).first().fill('16000');
	await page.getByLabel(/rendimento bruto total do agregado em 2025/).fill('16000');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel('Outra', { exact: true }).check();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await expect(page.getByText('Sim, gémeos')).toBeVisible();
	await page.getByRole('button', { name: 'Ver resultados' }).click();
	// 16 000 / (1 child + 2 babies + 1) = 4 000 → 2.º escalão: 323,30 € a month for 6–7 months
	const prenatal = page.getByRole('article', { name: 'Abono de família pré-natal' });
	await expect(prenatal.getByText('1 939,80 € a 2 263,10 €')).toBeVisible();
	await expect(prenatal.getByText('por gravidez')).toBeVisible();
	const bonif = page.getByRole('article', { name: /Bonificação por deficiência/ });
	await expect(bonif.getByText('890,28 €')).toBeVisible();
	await expect(page.getByText(/Valores únicos/)).toBeVisible();
});

test('a home in a historic area raises Porta 65 Jovem', async ({ page }) => {
	// Same household as the first Porta 65 golden case: 50 % × 900 € × 12 = 5 400 €;
	// +20 % → 60 % (6 480 €) to 70 % (7 560 €).
	await fillYoungTenant(page, { area: /Centro histórico/ });
	const card = page.getByRole('article', { name: 'Porta 65 Jovem (apoio à renda)' });
	await expect(card.getByText('6 480 € a 7 560 €')).toBeVisible();
	await expect(card.getByText(/zona histórica, ARU ou área crítica/)).toBeVisible();
});

test('a child in creche shows Creche Feliz', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Adicionar criança' }).click();
	await page.getByLabel('Idade da criança 1 (anos)').fill('1');
	await page.getByLabel('Frequenta ou vai frequentar creche').check();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByLabel(/Idade a 31 de dezembro/).fill('34');
	// rendimentos → habitação → energia → prestações → rever
	for (let i = 0; i < 5; i++) await page.getByRole('button', { name: 'Seguinte' }).click();
	await page.getByRole('button', { name: 'Ver resultados' }).click();
	// 551,50 € × 12
	const card = page.getByRole('article', { name: 'Creche Feliz (creche gratuita)' });
	await expect(card.getByText('6 618 €', { exact: true })).toBeVisible();
});
