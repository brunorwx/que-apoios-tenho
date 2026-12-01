import { expect, test } from '@playwright/test';
import { fillYoungTenant } from './helpers';

// Definition of done: no network request carries user answers.
test('no request leaves the site or carries answers', async ({ page }) => {
	const requests: { url: string; method: string; body: string | null }[] = [];
	page.on('request', (r) => requests.push({ url: r.url(), method: r.method(), body: r.postData() }));

	await fillYoungTenant(page, { income: '24681' });

	const origin = new URL(page.url()).origin;
	for (const r of requests) {
		expect(new URL(r.url).origin, `third-party request: ${r.url}`).toBe(origin);
		expect(r.method, `non-GET request: ${r.url}`).toBe('GET');
		expect(r.body).toBeNull();
		for (const secret of ['24681', 'Lisboa', '2021-06-01']) {
			expect(r.url, `answer leaked in ${r.url}`).not.toContain(secret);
		}
	}
	// Results were computed locally.
	await expect(page.getByRole('heading', { name: 'IRS Jovem' })).toBeVisible();
	// Nothing persisted.
	const stored = await page.evaluate(() => ({ local: localStorage.length, session: sessionStorage.length, cookies: document.cookie }));
	expect(stored).toEqual({ local: 0, session: 0, cookies: '' });
});
