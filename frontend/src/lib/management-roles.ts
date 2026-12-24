import { apiGetCached } from "#lib/api";
import type { Options } from "#lib/management-departments";

export type RoleItem = { uuid: string; name: string };

export async function loadOptions(): Promise<Options | null> {
    try {
        return await apiGetCached<Options>("/api/v1/management/options");
    } catch {
        return null;
    }
}

export async function loadRoles(): Promise<RoleItem[]> {
    try {
        return await apiGetCached<RoleItem[]>("/api/v1/management/roles");
    } catch {
        return [];
    }
}
