import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

test('English version: questionnaire and results', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'English' }).click();
	await expect(page.locator('html')).toHaveAttribute('lang', 'en');
	await page.getByRole('button', { name: 'Start' }).click();
	await page.getByRole('button', { name: 'Next' }).click(); // where you live
	await page.getByRole('button', { name: 'Next' }).click(); // household
	await page.getByLabel(/Age on 31 December/).fill('28');
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByLabel(/Salary \(category A\)/).fill('24000');
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByLabel(/previous years with declared income/).fill('2');
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByLabel('I own my home').check();
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByRole('button', { name: 'Next' }).click();
	await page.getByRole('button', { name: 'See results' }).click();
	await expect(page.getByRole('heading', { name: 'Your results for 2026' })).toBeVisible();
	await expect(page.getByRole('heading', { name: /You can apply/ })).toBeVisible();
	await expect(page.getByText(/written in Portuguese/)).toBeVisible();
	const res = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze();
	expect(res.violations, JSON.stringify(res.violations, null, 2)).toEqual([]);

	await page.getByRole('button', { name: 'Português' }).click();
	await expect(page.getByRole('heading', { name: /Os seus resultados/ })).toBeVisible();
});
