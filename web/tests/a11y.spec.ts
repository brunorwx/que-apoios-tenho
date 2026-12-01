import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { fillYoungTenant } from './helpers';

const wcag = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

for (const path of ['./', './privacidade/', './metodologia/']) {
	test(`axe: ${path}`, async ({ page }) => {
		await page.goto(path);
		const res = await new AxeBuilder({ page }).withTags(wcag).analyze();
		expect(res.violations, JSON.stringify(res.violations, null, 2)).toEqual([]);
	});
}

test('axe: questionnaire steps and results', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	let res = await new AxeBuilder({ page }).withTags(wcag).analyze();
	expect(res.violations, JSON.stringify(res.violations, null, 2)).toEqual([]);

	await fillYoungTenant(page);
	await page.locator('details.na > summary').click();
	res = await new AxeBuilder({ page }).withTags(wcag).analyze();
	expect(res.violations, JSON.stringify(res.violations, null, 2)).toEqual([]);
});
