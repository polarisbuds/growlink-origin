import { api } from "#lib/api";

type AvatarIconResponse = {
    uuid: string;
    imageBase64: string | null;
};

type AvatarIconsBulkResponse = {
    icons: AvatarIconResponse[];
};

const cache = new Map<string, string | null>();
const inflight = new Map<string, Promise<void>>();
const listeners = new Set<() => void>();

function notifyAvatarCache() {
    for (const listener of listeners) {
        listener();
    }
}

export async function refreshAvatarIcon(uuid: string | undefined | null): Promise<void> {
    if (!uuid) return;
    cache.delete(cacheKey(uuid));
    await loadAvatarIcons([uuid]);
}

export function subscribeAvatarIcons(listener: () => void): () => void {
    listeners.add(listener);
    return () => listeners.delete(listener);
}

function cacheKey(uuid: string): string {
    return uuid.trim().toLowerCase();
}

export function getCachedAvatarIcon(uuid: string | undefined | null): string | null | undefined {
    if (!uuid) return undefined;
    const key = cacheKey(uuid);
    if (!cache.has(key)) return undefined;
    return cache.get(key) ?? null;
}

export function invalidateAvatarIcon(uuid: string | undefined | null) {
    if (!uuid) return;
    cache.delete(cacheKey(uuid));
    notifyAvatarCache();
}

export function invalidateAvatarIcons(uuids: Iterable<string>) {
    for (const uuid of uuids) {
        if (!uuid) continue;
        cache.delete(cacheKey(uuid));
    }
    notifyAvatarCache();
}

async function fetchBulk(missing: string[]): Promise<void> {
    if (missing.length === 0) return;
    const body = await api<AvatarIconsBulkResponse>("POST", "/api/v1/avatar/icons", {
        uuids: missing,
    });
    const returned = new Set<string>();
    for (const row of body.icons ?? []) {
        const key = cacheKey(row.uuid);
        returned.add(key);
        cache.set(key, row.imageBase64);
    }
    for (const uuid of missing) {
        const key = cacheKey(uuid);
        if (!returned.has(key)) {
            cache.set(key, null);
        }
    }
    notifyAvatarCache();
}

export async function loadAvatarIcons(uuids: Iterable<string>): Promise<void> {
    const unique: string[] = [];
    const seen = new Set<string>();
    for (const raw of uuids) {
        const uuid = raw?.trim();
        if (!uuid) continue;
        const key = cacheKey(uuid);
        if (seen.has(key) || cache.has(key)) continue;
        seen.add(key);
        unique.push(uuid);
    }
    if (unique.length === 0) return;

    const batches: string[][] = [];
    for (let i = 0; i < unique.length; i += 50) {
        batches.push(unique.slice(i, i + 50));
    }

    await Promise.all(
        batches.map(async (batch) => {
            const batchKey = batch.map(cacheKey).sort().join(",");
            let pending = inflight.get(batchKey);
            if (!pending) {
                pending = fetchBulk(batch).finally(() => inflight.delete(batchKey));
                inflight.set(batchKey, pending);
            }
            await pending;
        }),
    );
}

export async function loadAvatarIcon(uuid: string): Promise<string | null> {
    const cached = getCachedAvatarIcon(uuid);
    if (cached !== undefined) return cached;
    await loadAvatarIcons([uuid]);
    return getCachedAvatarIcon(uuid) ?? null;
}
