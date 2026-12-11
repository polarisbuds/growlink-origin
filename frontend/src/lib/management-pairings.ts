import { api } from "$lib/api";
import {
    type PairingListItem,
    expandUserPairings,
} from "$lib/pairing-helpers";
import type { PlanningDirectoryUser } from "$lib/planning-directory";
import {
    buildPairingsQuery,
    type PairingsPageResponse,
    type PairingListQuery,
} from "$lib/planning-pairings-pager";

export type Dept = { uuid: string; name: string };
export type Team = { uuid: string; name: string; departmentUuid: string };

export type PlanningDirectory = {
    users?: PlanningDirectoryUser[];
    departments?: Dept[];
    teams?: Team[];
};

export async function loadDirectory(): Promise<PlanningDirectory> {
    return await api<PlanningDirectory>("GET", "/api/v1/planning/directory");
}

export async function fetchPaged(
    query: PairingListQuery,
): Promise<PairingsPageResponse | null> {
    const qs = buildPairingsQuery(query);
    try {
        return await api<PairingsPageResponse>(
            "GET",
            `/api/v1/management/pairings?${qs}`,
        );
    } catch {
        return null;
    }
}

export async function loadDepartmentPairings(
    query: Omit<PairingListQuery, "page">,
): Promise<ReturnType<typeof expandUserPairings>> {
    const qs = buildPairingsQuery(query);
    try {
        const res = await api<PairingListItem[]>(
            "GET",
            qs
                ? `/api/v1/management/pairings?${qs}`
                : "/api/v1/management/pairings",
        );
        return expandUserPairings(res);
    } catch {
        return [];
    }
}
