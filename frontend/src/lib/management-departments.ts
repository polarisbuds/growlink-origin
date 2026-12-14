import { api } from "$lib/api";
import { showToast } from "$lib/toast";
import {
    buildManagementUsersQuery,
    type ManagementUsersPageResponse,
    type ManagementUserListQuery,
} from "$lib/management-users-pager";

export type DeptAssignment = {
    departmentUuid: string;
    roleUuid: string;
    departmentName?: string;
};
export type TeamAssignment = {
    teamUuid: string;
    isLeader?: boolean;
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

export type OrgMember = { userUuid: string; userName: string; title: string; suspended: boolean };

export type OrgDetail = {
    uuid: string;
    departmentUuid?: string;
    name: string;
    kind: "team" | "department";
    isRoot?: boolean;
    members?: OrgMember[];
    childDepartmentUuids?: string[];
    teamUuids?: string[];
    userUuids?: string[];
    memberUuids?: string[];
    leaderUuid?: string;
    headUserUuid?: string;
    managerUserUuids?: string[];
};

export type OptionDepartment = { uuid: string; name: string; isRoot: boolean }
export type OptionTeam = {
    uuid: string;
    name: string;
    departmentName: string;
    departmentUuid: string;
}
export type OptionRole = { uuid: string; name: string }

export type Options = {
    departments: OptionDepartment[];
    teams: OptionTeam[];
    roles: OptionRole[];
};

export function orgTreeDepartmentUuids(tree: OrgTreeNode[]): string[] {
    return tree.filter((n) => n.kind === "department").map((n) => n.uuid);
}

export function plainDepartmentMemberUuids(detail: OrgDetail): string[] {
    const head = detail.headUserUuid || "";
    const managers = new Set(detail.managerUserUuids || []);
    return (detail.userUuids || []).filter(
        (id) => id && id !== head && !managers.has(id),
    );
}

export function plainTeamMemberUuids(detail: OrgDetail): string[] {
    const leader = detail.leaderUuid || "";
    return (detail.memberUuids || []).filter((id) => id && id !== leader);
}

export function syncExpandedAfterOrgTreeLoad(
    orgTree: OrgTreeNode[],
    expandedDeptUuids: Set<string>,
): Set<string> {
    const deptUuids = orgTreeDepartmentUuids(orgTree);
    if (deptUuids.length === 0) return new Set();
    const valid = new Set(deptUuids);
    const hadAll = deptUuids.every((uuid) => expandedDeptUuids.has(uuid));
    if (hadAll) return new Set(deptUuids);
    const next = new Set<string>();
    for (const uuid of expandedDeptUuids) {
        if (valid.has(uuid)) next.add(uuid);
    }
    return next;
}

export async function loadOptions(): Promise<Options | null> {
    try {
        return await api<Options>("GET", "/api/v1/management/options");
    } catch {
        return null;
    }
}

export async function loadOrgTree(): Promise<OrgTreeNode[] | null> {
    try {
        return await api<OrgTreeNode[]>(
            "GET",
            "/api/v1/management/org/tree",
        );
    } catch {
        return null;
    }
}

export async function loadOrgDetail(n: OrgTreeNode): Promise<OrgDetail | null> {
    const url =
        n.kind === "team"
            ? `/api/v1/management/teams/${n.uuid}`
            : `/api/v1/management/departments/${n.uuid}`;
    try {
        return await api<OrgDetail>("GET", url);
    } catch {
        showToast("詳細の取得に失敗しました", "error");
        return null;
    }
}
