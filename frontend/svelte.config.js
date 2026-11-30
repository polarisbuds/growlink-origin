import path from 'node:path';
import { fileURLToPath } from 'node:url';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../static/app');

/** @type {import('@sveltejs/kit').Config} */
const config = {
	preprocess: vitePreprocess(),
	kit: {
		adapter: adapter({
			pages: appDir,
			assets: appDir,
			fallback: 'index.html',
			strict: false
		}),
		paths: {
			relative: false
		}
	}
};

export default config;
