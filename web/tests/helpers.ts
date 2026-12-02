import type { Page } from '@playwright/test';

/** Fills the questionnaire for a young tenant in Lisboa and opens the results. */
export async function fillYoungTenant(page: Page, opts: { income?: string; area?: string | RegExp } = {}) {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();

	// 1. Onde vive
	await page.getByLabel('Concelho onde vive').fill('Lisboa');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 2. Agregado: 1 adulto, sem crianças
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 3. Idade
	await page.getByLabel(/Idade a 31 de dezembro/).fill('28');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 4. Rendimentos
	await page.getByLabel(/Salário \(categoria A\)/).fill(opts.income ?? '24000');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 5. IRS Jovem
	await page.getByLabel(/anos anteriores com rendimentos declarados/).fill('2');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 6. Habitação
	await page.getByLabel('Arrendo a casa onde vivo').check();
	await page.getByLabel('Renda mensal, €').fill('900');
	await page.getByLabel('Data do contrato de arrendamento').fill('2021-06-01');
	await page.getByLabel('Tipologia').selectOption('1');
	if (opts.area) await page.getByLabel(opts.area).check();
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 7. Energia
	await page.getByLabel(/potência contratada/).selectOption('3.45');
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 8. Prestações
	await page.getByRole('button', { name: 'Seguinte' }).click();
	// 9. Rever
	await page.getByRole('button', { name: 'Ver resultados' }).click();
	await page.getByRole('heading', { name: /Os seus resultados/ }).waitFor();
}
