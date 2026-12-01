import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// GitHub Pages serves a project site under /<repo>/; the deploy workflow sets
// BASE_PATH=/que-apoios-tenho. Locally it is empty (served from /).
const rawBase = (process.env.BASE_PATH ?? '').replace(/\/$/, '');
if (rawBase && !rawBase.startsWith('/')) throw new Error('BASE_PATH must start with "/"');
const base = rawBase as '' | `/${string}`;

export default defineConfig({
	plugins: [
		sveltekit({
			adapter: adapter({ strict: true, fallback: '404.html' }),
			paths: { base, relative: true },
			csp: {
				// No third-party origins: scripts, styles, WASM and data are all same-origin.
				directives: {
					'default-src': ['self'],
					'script-src': ['self', 'wasm-unsafe-eval'],
					'style-src': ['self', 'unsafe-inline'],
					'img-src': ['self', 'data:'],
					'connect-src': ['self'],
					'object-src': ['none'],
					'base-uri': ['self'],
					'form-action': ['none']
				}
			}
		})
	]
});
