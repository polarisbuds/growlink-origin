import { api } from "$lib/api";
import {
    buildManagementUsersQuery,
    type ManagementUsersPageResponse,
    type ManagementUserListQuery,
} from "$lib/management-users-pager";

import type { DeptAssignment, TeamAssignment } from "./management-departments";

export type ManagementUser = {
    uuid: string;
    name: string;
    email: string;
    authority: string;
    systemRole: string;
    departmentName: string;
    departmentUuid: string;
    roleUuid: string;
    departments?: DeptAssignment[];
    teams?: TeamAssignment[];
    suspended: boolean;
    deleted?: boolean;
    imageUri?: string;
};

export type OrgTreeNode = {
    kind: "team" | "department";
    uuid: string;
    name: string;
    depth: number;
    parentUuid?: string;
    memberCount?: number;
    teamMemberCount?: number;
    leaderName?: string;
    leaderRole?: string;
    headUserName?: string;
    headUserRole?: string;
    teamCount?: number;
    departmentCount?: number;
};

export async function fetchUserPage(
    query: ManagementUserListQuery,
): Promise<ManagementUsersPageResponse | null> {
    const qs = buildManagementUsersQuery(query);
    try {
        return await api<ManagementUsersPageResponse>(
            "GET",
            `/api/v1/management/users?${qs}`,
        );
    } catch {
        return null;
    }
}

export async function loadAllUsers(): Promise<ManagementUser[]> {
    try {
        const res = await api<ManagementUsersPageResponse>(
            "GET",
            "/api/v1/management/users?all=1",
        );
        return (res.items || []) as ManagementUser[];
    } catch {
        return [];
    }
}