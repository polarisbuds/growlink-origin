import { resolve } from "$app/paths";

function basePrefix(): string {
    const root = resolve("/");
    return root === "/" ? "" : root.slice(0, -1);
}

export function withBase(path: string): string {
    if (!path.startsWith("/")) path = `/${path}`;
    const base = basePrefix();
    if (!base) return path;
    if (path === "/") return `${base}/`;
    return `${base}${path}`;
}

export function uploadUrl(uri: string): string {
    return withBase(`/uploads/${uri}`);
}

export function appPathName(pathName: string): string {
    const base = basePrefix();
    if (!base) return pathName;
    if (pathName === base || pathName === `${base}/`) return "/";
    const prefix = `${base}/`;
    if (pathName.startsWith(prefix)) return pathName.slice(base.length);
    return pathName;
}
