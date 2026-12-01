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
