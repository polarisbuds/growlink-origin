import { spawnSync } from "node:child_process";
import { access } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), "..");
const devTsconfig = path.join(root, ".svelte-kit", "tsconfig.json");

function isProductMode() {
    const mode = (process.env.MODE ?? "").trim().toUpperCase();
    return mode === "PRO" || mode === "PROD" || mode === "PRODUCT";
}

async function exists(file) {
    try {
        await access(file);
        return true;
    } catch {
        return false;
    }
}

if (isProductMode() && !(await exists(devTsconfig))) {
    const env = { ...process.env };
    delete env.MODE;
    const result = spawnSync("bunx", ["svelte-kit", "sync"], {
        cwd: root,
        env,
        stdio: "inherit",
        shell: true,
    });
    process.exit(result.status ?? 1);
}
