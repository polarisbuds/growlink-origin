type TableCacheEntry<T> = {
    hash: string;
    data: T;
};

const tableCache = new Map<string, TableCacheEntry<unknown>>();

export function readTableCache<T>(key: string): TableCacheEntry<T> | undefined {
    return tableCache.get(key) as TableCacheEntry<T> | undefined;
}

export function writeTableCache<T>(key: string, hash: string, data: T): void {
    if (!hash) return;
    tableCache.set(key, { hash, data });
}

export function invalidateTableCache(prefix?: string): void {
    if (!prefix) {
        tableCache.clear();
        return;
    }
    for (const key of tableCache.keys()) {
        if (key.startsWith(prefix)) tableCache.delete(key);
    }
}

export function withTableHash(path: string, hash?: string): string {
    if (!hash) return path;
    const sep = path.includes("?") ? "&" : "?";
    return `${path}${sep}hash=${encodeURIComponent(hash)}`;
}
