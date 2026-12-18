import { lastPageForTotal, visiblePageNumbers, type PageToken } from "$lib/planning-meetings-pager";

export type ManagementUsersPageResponse = {
    items: unknown[];
    total: number;
    page: number;
    pageSize: number;
};

export type UserAccountStatusFilter = "all" | "active" | "suspended" | "deleted";

export type ManagementUserListQuery = {
    page: number;
    text: string;
    departmentUuids: string[];
    accountStatus: UserAccountStatusFilter;
};

export function buildManagementUsersQuery(q: ManagementUserListQuery): string {
    const params = new URLSearchParams();
    params.set("page", String(q.page));
    const text = q.text.trim();
    if (text) params.set("text", text);
    if (q.departmentUuids.length) {
        params.set("departmentUuids", q.departmentUuids.join(","));
    }
    if (q.accountStatus !== "all") {
        params.set("accountStatus", q.accountStatus);
    }
    return params.toString();
}

export { lastPageForTotal, visiblePageNumbers, type PageToken };
