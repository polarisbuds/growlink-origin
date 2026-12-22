import path from "node:path";
import { fileURLToPath } from "node:url";
import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

function isProductMode() {
    const mode = (process.env.MODE ?? "").trim().toUpperCase();
    return mode === "PRO" || mode === "PROD" || mode === "PRODUCT";
}

const isProduct = isProductMode();

function staticAppDir() {
    const base = path.dirname(fileURLToPath(import.meta.url));
    const rel = isProduct ? "../static/app.prod" : "../static/app";
    return path.resolve(base, rel);
}

const appDir = staticAppDir();

function kitBase(): "" | `/${string}` {
    if (!isProduct) return "";
    const trimmed = (process.env.BASE_PATH ?? "").trim().replace(/^\/+|\/+$/g, "");
    return trimmed === "" ? "" : `/${trimmed}`;
}
export default defineConfig({
    plugins: [
        tailwindcss(),
        sveltekit({
            preprocess: vitePreprocess(),
            outDir: isProduct ? ".svelte-kit-prod" : ".svelte-kit",
            adapter: adapter({
                pages: appDir,
                assets: appDir,
                fallback: "index.html",
                strict: false,
            }),
            paths: {
                base: kitBase(),
                relative: false,
            },
        }),
    ],
    build: {
        minify: "oxc",
        rolldownOptions: {
            output: {
                minify: {
                    compress: { dropConsole: true },
                    mangle: { toplevel: true },
                },
            },
        },
    },
});
