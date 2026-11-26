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

export function orgSiblingGroupKey(n: OrgTreeNode): string {
    return `${n.kind}::${n.parentUuid ?? ""}`;
}

export function buildOrgSiblingOrders(
    tree: OrgTreeNode[],
): Record<string, string[]> {
    const out: Record<string, string[]> = {};
    for (const n of tree) {
        const key = orgSiblingGroupKey(n);
        if (!out[key]) {
            out[key] = [];
        }
        out[key].push(n.uuid);
    }
    return out;
}

export function siblingIndex(
    orders: Record<string, string[]>,
    n: OrgTreeNode,
): number {
    const ids = orders[orgSiblingGroupKey(n)] ?? [];
    return ids.indexOf(n.uuid);
}

function subtreeEndIndex(visible: OrgTreeNode[], deptRowIndex: number): number {
    const baseDepth = visible[deptRowIndex].depth;
    let end = deptRowIndex;
    for (let i = deptRowIndex + 1; i < visible.length; i++) {
        if (visible[i].depth <= baseDepth) {
            break;
        }
        end = i;
    }
    return end;
}

function visibleTeamRowIndices(
    visible: OrgTreeNode[],
    parentUuid: string,
): number[] {
    const idx: number[] = [];
    for (let i = 0; i < visible.length; i++) {
        const n = visible[i];
        if (n.kind === "team" && (n.parentUuid ?? "") === parentUuid) {
            idx.push(i);
        }
    }
    return idx;
}

function visibleDepartmentSiblingIndices(
    visible: OrgTreeNode[],
    parentUuid: string,
): number[] {
    const idx: number[] = [];
    for (let i = 0; i < visible.length; i++) {
        const n = visible[i];
        if (n.kind !== "department") {
            continue;
        }
        if (parentUuid === "") {
            if (n.depth !== 0) {
                continue;
            }
        } else if ((n.parentUuid ?? "") !== parentUuid) {
            continue;
        }
        idx.push(i);
    }
    return idx;
}

/** 兄弟内の挿入 index を、表示リストへの挿入位置（0..visible.length）に変換する */
export function flatPlaceholderIndex(
    visible: OrgTreeNode[],
    kind: "department" | "team",
    group: string,
    slotIndex: number,
    siblingCount: number,
): number | null {
    if (slotIndex < 0 || slotIndex > siblingCount) {
        return null;
    }

    if (kind === "team") {
        const teamRows = visibleTeamRowIndices(visible, group);
        if (slotIndex >= teamRows.length) {
            if (teamRows.length === 0) {
                const parentIdx = visible.findIndex(
                    (n) => n.kind === "department" && n.uuid === group,
                );
                return parentIdx >= 0 ? parentIdx + 1 : null;
            }
            return teamRows[teamRows.length - 1] + 1;
        }
        return teamRows[slotIndex];
    }

    const deptRows = visibleDepartmentSiblingIndices(visible, group);
    if (deptRows.length === 0) {
        return null;
    }
    if (slotIndex >= deptRows.length) {
        const lastIdx = deptRows[deptRows.length - 1];
        return subtreeEndIndex(visible, lastIdx) + 1;
    }
    return deptRows[slotIndex];
}

export function visibleNodesSignature(nodes: OrgTreeNode[]): string {
    return nodes.map((n) => n.uuid).join("\0");
}

/** チームは 1 行、部署は部分木（自分より depth が深い連続行まで） */
export function visibleBlockRange(
    nodes: OrgTreeNode[],
    uuid: string,
): { start: number; end: number } | null {
    const start = nodes.findIndex((n) => n.uuid === uuid);
    if (start < 0) {
        return null;
    }
    const node = nodes[start];
    if (node.kind === "team") {
        return { start, end: start };
    }
    return { start, end: subtreeEndIndex(nodes, start) };
}

export function removeVisibleBlock(
    nodes: OrgTreeNode[],
    uuid: string,
): OrgTreeNode[] {
    const range = visibleBlockRange(nodes, uuid);
    if (!range) {
        return nodes;
    }
    return [
        ...nodes.slice(0, range.start),
        ...nodes.slice(range.end + 1),
    ];
}

/** 表示リスト上でブロックを insertAt へ移す（切り出し後のインデックス） */
export function moveVisibleBlock(
    nodes: OrgTreeNode[],
    uuid: string,
    insertAt: number,
): OrgTreeNode[] | null {
    const range = visibleBlockRange(nodes, uuid);
    if (!range) {
        return null;
    }
    const block = nodes.slice(range.start, range.end + 1);
    const without = [
        ...nodes.slice(0, range.start),
        ...nodes.slice(range.end + 1),
    ];
    return [...without.slice(0, insertAt), ...block, ...without.slice(insertAt)];
}

export function parseOrgSiblingKey(
    key: string,
): { kind: "department" | "team"; group: string } | null {
    const sep = key.indexOf("::");
    if (sep < 0) {
        return null;
    }
    const kind = key.slice(0, sep);
    if (kind !== "department" && kind !== "team") {
        return null;
    }
    return { kind, group: key.slice(sep + 2) };
}