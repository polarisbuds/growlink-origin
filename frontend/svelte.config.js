import path from 'node:path';
import { fileURLToPath } from 'node:url';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../static/app');

function kitBase() {
	let value = (process.env.BASE_PATH ?? '').trim();
	if (value === '' || value === '/') return '';
	if (!value.startsWith('/')) value = `/${value}`;
	return value.replace(/\/+$/, '');
}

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
			base: kitBase(),
			relative: false
		}
	}
};

export default config;
