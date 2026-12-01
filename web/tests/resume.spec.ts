import { expect, test } from '@playwright/test';

test('resume later: encrypted at rest, needs the passphrase, cleared by Apagar tudo', async ({ page }) => {
	await page.goto('./');
	await page.getByRole('button', { name: 'Começar' }).click();
	await page.getByLabel('Concelho onde vive').fill('Lisboa');
	await page.getByText('Continuar mais tarde neste dispositivo').click();
	await page.getByLabel(/Palavra-passe \(mínimo/).fill('curto');
	await page.getByRole('button', { name: 'Guardar cifrado' }).click();
	await expect(page.getByRole('status')).toContainText('pelo menos 8');
	await page.getByLabel(/Palavra-passe \(mínimo/).fill('uma frase secreta');
	await page.getByRole('button', { name: 'Guardar cifrado' }).click();
	await expect(page.getByRole('status')).toContainText('Guardado');

	// Only ciphertext is stored.
	const stored = await page.evaluate(() => Object.values({ ...localStorage }).join(''));
	expect(stored).not.toContain('Lisboa');
	expect(stored).toContain('"ct"');

	await page.reload();
	await expect(page.getByRole('heading', { name: 'Tem respostas guardadas neste browser' })).toBeVisible();
	await page.getByLabel('Palavra-passe', { exact: true }).fill('errada!!');
	await page.getByRole('button', { name: 'Continuar' }).click();
	await expect(page.getByRole('alert')).toContainText('Palavra-passe errada');
	await page.getByLabel('Palavra-passe', { exact: true }).fill('uma frase secreta');
	await page.getByRole('button', { name: 'Continuar' }).click();
	await expect(page.getByLabel('Concelho onde vive')).toHaveValue('Lisboa');

	await page.getByRole('button', { name: 'Apagar tudo' }).click();
	expect(await page.evaluate(() => localStorage.length)).toBe(0);
	await page.reload();
	await expect(page.getByRole('heading', { name: 'Tem respostas guardadas neste browser' })).toHaveCount(0);
});
