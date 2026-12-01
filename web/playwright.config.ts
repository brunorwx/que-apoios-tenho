import { defineConfig, devices } from '@playwright/test';

// Run against the same base path the site is built with (see vite.config.ts).
const base = (process.env.BASE_PATH ?? '').replace(/\/$/, '');

export default defineConfig({
	testDir: 'tests',
	fullyParallel: true,
	reporter: [['list']],
	webServer: {
		command: 'npm run build && npm run preview',
		port: 4173,
		reuseExistingServer: !process.env.CI,
		timeout: 120_000
	},
	use: { baseURL: `http://localhost:4173${base}/` },
	projects: [
		{ name: 'mobile', use: { ...devices['Pixel 7'] } },
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] } }
	]
});
