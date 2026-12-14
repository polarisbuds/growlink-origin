<script lang="ts">
    import { api } from "$lib/api";
    import { uploadUrl } from "$lib/path";
    import { showToast } from "$lib/toast";
    import ChevronsUpDown from "lucide-svelte/icons/chevrons-up-down";
    import ChevronsDownUp from "lucide-svelte/icons/chevrons-down-up";
    import Icon from "$lib/components/Icon.svelte";
    import OrgTreeDnDList from "$lib/components/org-tree/OrgTreeDnDList.svelte";
    import MemberPickModal from "$lib/components/MemberPickModal.svelte";
    import OrgListPickModal from "$lib/components/OrgListPickModal.svelte";
    import {
        loadOptions as loadOptionsApi,
        loadOrgTree as loadOrgTreeApi,
        loadOrgDetail,
        orgTreeDepartmentUuids,
        plainDepartmentMemberUuids,
        plainTeamMemberUuids,
        syncExpandedAfterOrgTreeLoad,
        type OrgTreeNode,
        type OrgDetail,
        type Options,
        type OptionDepartment,
        type OptionTeam,
    } from "$lib/management-departments";
    import type { ManagementUser } from "$lib/management-users";
    import UserStatusBadge from "$lib/components/UserStatusBadge.svelte";

    type Props = {
        users: ManagementUser[];
        options: Options;
        orgTree: OrgTreeNode[];
        orgLoading: boolean;
    };

    let {
        users = $bindable<ManagementUser[]>([]),
        options = $bindable<Options>({
            departments: [],
            teams: [],
            roles: [],
        }),
        orgTree = $bindable<OrgTreeNode[]>([]),
        orgLoading = $bindable(true),
    }: Props = $props();

    function apiErrorMessage(e: unknown, fallback: string): string {
        if (e instanceof Error) {
            try {
                const j = JSON.parse(e.message) as { error?: string };
                if (j?.error) return j.error;
            } catch {
                /* not json */
            }
            if (e.message && e.message !== "unauthorized") return e.message;
        }
        return fallback;
    }

    let orgChildSearch = $state("");
    let orgTeamSearch = $state("");
    let orgMemberSearch = $state("");
    let createDeptOpen = $state(false);
    let createDeptForm = $state({
        name: "",
        parentDepartmentUuid: "",
        headUserUuid: "",
        managerUserUuids: [] as string[],
        memberUserUuids: [] as string[],
    });
    let createTeamOpen = $state(false);
    let createTeamForm = $state({
        name: "",
        departmentUuid: "",
        leaderUuid: "",
        memberUserUuids: [] as string[],
    });
    let expandedDeptUuids = $state<Set<string>>(new Set());

    let expandedAllDept = $derived.by(() => {
        const deptUuids = orgTreeDepartmentUuids(orgTree);
        if (deptUuids.length === 0) return false;
        return deptUuids.every((uuid) => expandedDeptUuids.has(uuid));
    });
    let orgModalOpen = $state(false);
    let orgDetail = $state<OrgDetail | null>(null);
    let orgEditMode = $state(false);
    let orgEdit = $state({
        name: "",
        childDepartmentUuids: [] as string[],
        teamUuids: [] as string[],
        leaderUuid: "",
        headUserUuid: "",
        managerUserUuids: [] as string[],
        memberUserUuids: [] as string[],
    });
    type OrgPickTarget = "member" | "manager" | "head" | "leader";
    type OrgPickOwner = "edit" | "createDept" | "createTeam";
    let orgMemberPickOpen = $state(false);
    let orgMemberPickTarget = $state<OrgPickTarget>("member");
    let orgPickOwner = $state<OrgPickOwner>("edit");
    let orgManagerSearch = $state("");

    let memberPickerUsers = $derived<
        {
            uuid: string;
            name: string;
            email: string;
            imageUri: string | undefined;
            suspended: boolean;
        }[]
    >(
        users.map((u) => ({
            uuid: u.uuid,
            name: u.name,
            email: u.email,
            imageUri: u.imageUri,
            suspended: u.suspended,
        })),
    );

    function openOrgPick(target: OrgPickTarget, owner: OrgPickOwner = "edit") {
        orgMemberPickTarget = target;
        orgPickOwner = owner;
        orgMemberPickOpen = true;
    }

    function createTeamLeaderCandidates(departmentUuid: string) {
        if (!departmentUuid) return [];
        return teamLeaderCandidates.filter((u) => {
            if (u.deleted) return false;
            if (u.departmentUuid === departmentUuid) return true;
            return (u.departments || []).some((d) => {
                if (d) return d.departmentUuid === departmentUuid;
            });
        });
    }

    function toPickerUsers(candidates: ManagementUser[]) {
        return candidates.map((u) => ({
            uuid: u.uuid,
            name: u.name,
            email: u.email,
            imageUri: u.imageUri,
            suspended: u.suspended,
        }));
    }

    function managerUuids(uuids: string[] | undefined): ManagementUser[] {
        const ids = uuids || [];
        if (ids.length === 0) return [];
        return ids
            .map(
                (id) =>
                    userByUuid(id) ??
                    ({} as {
                        name: "未指定";
                        suspended: false;
                        deleted: false;
                    } as ManagementUser),
            )
            .filter(Boolean);
    }

    function managerNames(uuids: string[] | undefined): string {
        const ids = uuids || [];
        if (ids.length === 0) return "未設定";
        return ids
            .map((id) => userName(id))
            .filter(Boolean)
            .join("、");
    }

    function uuidList(uuid: string): string[] {
        return uuid ? [uuid] : [];
    }

    let orgMemberPickUsers = $derived.by(() => {
        if (
            orgMemberPickTarget === "manager" ||
            orgMemberPickTarget === "head"
        ) {
            return managerPickerUsers;
        }
        if (
            orgMemberPickTarget === "leader" ||
            (orgDetail?.kind === "team" && orgMemberPickTarget === "member")
        ) {
            const deptUuid =
                orgPickOwner === "createTeam"
                    ? createTeamForm.departmentUuid
                    : orgDetail?.departmentUuid || "";
            return toPickerUsers(createTeamLeaderCandidates(deptUuid));
        }
        return memberPickerUsers;
    });

    let orgMemberPickMultiple = $derived(
        orgMemberPickTarget !== "head" && orgMemberPickTarget !== "leader",
    );

    let orgMemberPickTitle = $derived.by(() => {
        switch (orgMemberPickTarget) {
            case "head":
                return "責任者を選択";
            case "leader":
                return "チームリーダーを選択";
            case "manager":
                return "管理職を選択";
            default:
                return "メンバーを選択";
        }
    });

    let orgMemberPickSelectedUuids = $derived.by(() => {
        if (orgPickOwner === "createDept") {
            if (orgMemberPickTarget === "head") {
                return uuidList(createDeptForm.headUserUuid);
            }
            if (orgMemberPickTarget === "manager") {
                return createDeptForm.managerUserUuids;
            }
            return createDeptForm.memberUserUuids;
        }
        if (orgPickOwner === "createTeam") {
            if (orgMemberPickTarget === "leader") {
                return uuidList(createTeamForm.leaderUuid);
            }
            return createTeamForm.memberUserUuids;
        }
        if (orgMemberPickTarget === "head") {
            return uuidList(orgEdit.headUserUuid);
        }
        if (orgMemberPickTarget === "leader") {
            return uuidList(orgEdit.leaderUuid);
        }
        if (orgMemberPickTarget === "manager") {
            return orgEdit.managerUserUuids;
        }
        return orgEdit.memberUserUuids;
    });

    let orgMemberPickExcludeUuids = $derived.by(() => {
        if (
            orgMemberPickTarget === "head" ||
            orgMemberPickTarget === "leader"
        ) {
            return [] as string[];
        }
        if (orgPickOwner === "createDept") {
            if (orgMemberPickTarget === "manager") {
                return createDeptForm.headUserUuid
                    ? [createDeptForm.headUserUuid]
                    : [];
            }
            return [
                createDeptForm.headUserUuid,
                ...createDeptForm.managerUserUuids,
            ].filter((id): id is string => !!id);
        }
        if (orgPickOwner === "createTeam") {
            return createTeamForm.leaderUuid ? [createTeamForm.leaderUuid] : [];
        }
        if (orgMemberPickTarget === "manager") {
            return orgEdit.headUserUuid ? [orgEdit.headUserUuid] : [];
        }
        return [
            orgEdit.headUserUuid,
            ...orgEdit.managerUserUuids,
            orgEdit.leaderUuid,
        ].filter((id): id is string => !!id);
    });

    function applyOrgMemberPick(uuids: string[]) {
        const single = uuids[0] || "";
        if (orgMemberPickTarget === "head") {
            if (orgPickOwner === "createDept") {
                createDeptForm.headUserUuid = single;
            } else {
                orgEdit.headUserUuid = single;
            }
        } else if (orgMemberPickTarget === "leader") {
            if (orgPickOwner === "createTeam") {
                createTeamForm.leaderUuid = single;
            } else {
                orgEdit.leaderUuid = single;
            }
        } else if (orgPickOwner === "createDept") {
            if (orgMemberPickTarget === "manager") {
                createDeptForm.managerUserUuids = uuids;
            } else {
                createDeptForm.memberUserUuids = uuids;
            }
        } else if (orgPickOwner === "createTeam") {
            createTeamForm.memberUserUuids = uuids;
        } else if (orgMemberPickTarget === "manager") {
            orgEdit.managerUserUuids = uuids;
        } else {
            orgEdit.memberUserUuids = uuids;
        }
        orgMemberPickOpen = false;
    }

    type OrgListPickTarget = "child" | "team";
    let orgListPickOpen = $state(false);
    let orgListPickTarget = $state<OrgListPickTarget>("child");

    function openOrgListPick(target: OrgListPickTarget) {
        orgListPickTarget = target;
        orgListPickOpen = true;
    }

    let orgListPickItems = $derived.by(() => {
        if (orgListPickTarget === "child") {
            const selfUuid = orgDetail?.uuid || "";
            return (options.departments || [])
                .filter((d) => d.uuid !== selfUuid)
                .map((d) => ({ uuid: d.uuid, name: d.name }));
        }
        return ((options.teams as OptionTeam[]) || []).map((t) => ({
            uuid: t.uuid,
            name: t.name,
            subLabel: t.departmentName,
        }));
    });

    let orgListPickTitle = $derived(
        orgListPickTarget === "child" ? "子部署を選択" : "チームを選択",
    );

    let orgListPickUnitLabel = $derived(
        orgListPickTarget === "child" ? "部署" : "チーム",
    );

    let orgListPickSelectedUuids = $derived(
        orgListPickTarget === "child"
            ? orgEdit.childDepartmentUuids
            : orgEdit.teamUuids,
    );

    function applyOrgListPick(uuids: string[]) {
        if (orgListPickTarget === "child") {
            orgEdit.childDepartmentUuids = uuids;
        } else {
            orgEdit.teamUuids = uuids;
        }
        orgListPickOpen = false;
    }

    function departmentNameByUuid(uuid: string): string {
        return (
            options.departments.find((d: OptionDepartment) => d.uuid === uuid)
                ?.name || uuid
        );
    }

    function teamNameByUuid(uuid: string): string {
        return (
            options.teams.find((t: OptionTeam) => t.uuid === uuid)?.name || uuid
        );
    }

    function filteredListedOrgUuids(
        uuids: string[],
        search: string,
        kind: "child" | "team",
    ): string[] {
        const q = search.trim().toLowerCase();
        if (!q) return uuids;
        return uuids.filter((id) => {
            const label =
                kind === "child"
                    ? departmentNameByUuid(id)
                    : teamNameByUuid(id);
            return label.toLowerCase().includes(q);
        });
    }

    function uniqueUuids(groups: (string | undefined | null)[][]): string[] {
        return [...new Set(groups.flat().filter((id): id is string => !!id))];
    }

    function filteredListedUuids(uuids: string[], search: string): string[] {
        const q = search.trim().toLowerCase();
        if (!q) return uuids;
        return uuids.filter((id) => {
            const u = users.find((x) => x.uuid === id);
            if (!u) return false;
            return (
                (u.name || "").toLowerCase().includes(q) ||
                (u.email || "").toLowerCase().includes(q)
            );
        });
    }

    function userByUuid(uuid: string): ManagementUser | undefined {
        return users.find((x) => x.uuid === uuid);
    }

    function isDepartmentLeaderCandidate(u: ManagementUser): boolean {
        return u.authority !== "general";
    }

    let departmentLeaderCandidates = $derived(
        users.filter(isDepartmentLeaderCandidate),
    );
    let managerPickerUsers = $derived(
        departmentLeaderCandidates.map((u) => ({
            uuid: u.uuid,
            name: u.name,
            email: u.email,
            imageUri: u.imageUri,
            suspended: u.suspended,
        })),
    );
    let teamLeaderCandidates = $derived<ManagementUser[]>(users);

    let visibleOrgNodes = $derived.by(() => {
        const visibleNode: OrgTreeNode[] = [];
        let hiddenBelow: number | null = null;

        for (const n of orgTree) {
            if (hiddenBelow != null && n.depth > hiddenBelow) continue;
            hiddenBelow = null;

            visibleNode.push(n);
            if (n.kind === "department" && !expandedDeptUuids.has(n.uuid)) {
                hiddenBelow = n.depth;
            }
        }
        return visibleNode;
    });

    function toggleDeptExpand(uuid: string) {
        const next = new Set(expandedDeptUuids);
        if (next.has(uuid)) next.delete(uuid);
        else next.add(uuid);
        expandedDeptUuids = next;
    }
    let confirmOpen = $state(false);
    let confirmTitle = $state("");
    let confirmMessage = $state("");
    let confirmAction = $state<(() => void | Promise<void>) | null>(null);
    let confirmOnCancel = $state<(() => void) | null>(null);
    let confirmDanger = $state(false);

    function userName(uuid: string) {
        const u = users.find((x) => x.uuid === uuid);
        return u ? u.name : "";
    }
    function userAvatar(u: ManagementUser) {
        return u.imageUri ? uploadUrl(u.imageUri) : null;
    }

    function collapseDeptToRootLevel() {
        expandedDeptUuids = new Set(
            orgTree
                .filter((n) => n.kind === "department" && n.depth < 1)
                .map((n) => n.uuid),
        );
    }

    function expandAllDept() {
        expandedDeptUuids = new Set(orgTreeDepartmentUuids(orgTree));
    }

    function toggleExpandAllDept() {
        if (expandedAllDept) collapseDeptToRootLevel();
        else expandAllDept();
    }

    async function loadOptions() {
        const o = await loadOptionsApi();
        if (o) options = o;
    }

    async function loadOrgTree(silent = false) {
        if (!silent) orgLoading = true;
        const tree = await loadOrgTreeApi();
        if (tree) {
            orgTree = tree;
            expandedDeptUuids = syncExpandedAfterOrgTreeLoad(
                orgTree,
                expandedDeptUuids,
            );
        } else if (!silent) {
            orgTree = [];
            expandedDeptUuids = new Set();
        }
        if (!silent) orgLoading = false;
    }

    async function moveOrgOrder(
        kind: "department" | "team",
        uuid: string,
        index: number,
    ) {
        try {
            await api("POST", "/api/v1/management/org/order", {
                kind,
                uuid,
                index,
            });
            await loadOrgTree(true);
        } catch (e) {
            showToast(apiErrorMessage(e, "順序の変更に失敗しました"), "error");
            await loadOrgTree(true);
            throw e;
        }
    }
    function openCreateDeptModal(parentDepartmentUuid = "") {
        orgManagerSearch = "";
        orgMemberSearch = "";
        createDeptForm = {
            name: "",
            parentDepartmentUuid,
            headUserUuid: "",
            managerUserUuids: [],
            memberUserUuids: [],
        };
        createDeptOpen = true;
    }

    async function submitCreateDept() {
        const headUuid = createDeptForm.headUserUuid;
        const managerUserUuids = createDeptForm.managerUserUuids.filter(
            (id) => id && id !== headUuid,
        );
        const userUuids = uniqueUuids([
            createDeptForm.memberUserUuids,
            headUuid ? [headUuid] : [],
            managerUserUuids,
        ]);
        try {
            await api("POST", "/api/v1/management/departments", {
                name: createDeptForm.name,
                parentDepartmentUuid:
                    createDeptForm.parentDepartmentUuid || undefined,
                headUserUuid: headUuid || undefined,
                managerUserUuids,
                userUuids,
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "作成に失敗しました"), "error");
            return;
        }
        createDeptOpen = false;
        await Promise.all([loadOrgTree(), loadOptions()]);
        toggleExpandAllDept();
        showToast("部署を追加しました");
    }
    async function openOrgModal(n: OrgTreeNode) {
        orgEditMode = false;
        orgChildSearch = "";
        orgTeamSearch = "";
        orgMemberSearch = "";
        orgManagerSearch = "";
        const detail = await loadOrgDetail(n);
        if (!detail) return;
        orgDetail = detail;
        orgEdit = {
            name: detail.name,
            childDepartmentUuids: detail.childDepartmentUuids || [],
            teamUuids: detail.teamUuids || [],
            leaderUuid: detail.leaderUuid || "",
            headUserUuid: detail.headUserUuid || "",
            managerUserUuids: [...(detail.managerUserUuids || [])],
            memberUserUuids:
                detail.kind === "team"
                    ? plainTeamMemberUuids(detail)
                    : plainDepartmentMemberUuids(detail),
        };
        orgModalOpen = true;
    }

    async function saveCreateTeam() {
        if (!createTeamForm.departmentUuid) {
            showToast("部署を選択してください", "error");
            return;
        }
        const leaderUuid = createTeamForm.leaderUuid;
        const memberUuids = uniqueUuids([
            createTeamForm.memberUserUuids,
            leaderUuid ? [leaderUuid] : [],
        ]);
        try {
            await api("POST", "/api/v1/management/teams", {
                name: createTeamForm.name,
                departmentUuid: createTeamForm.departmentUuid,
                leaderUuid: leaderUuid || undefined,
                memberUuids,
            });
        } catch (e) {
            showToast(
                apiErrorMessage(e, "チームの作成に失敗しました"),
                "error",
            );
            return;
        }
        createTeamOpen = false;
        await Promise.all([loadOrgTree(), loadOptions()]);
        toggleExpandAllDept();
        showToast("チームを追加しました");
    }

    function openCreateTeamModal(departmentUuid = "") {
        orgMemberSearch = "";
        createTeamForm = {
            name: "",
            departmentUuid,
            leaderUuid: "",
            memberUserUuids: [],
        };
        createTeamOpen = true;
    }

    function onCreateTeamDepartmentChange(event: Event) {
        const value = (event.currentTarget as HTMLSelectElement).value;
        createTeamForm.departmentUuid = value;
        createTeamForm.leaderUuid = "";
        createTeamForm.memberUserUuids = [];
    }

    async function saveOrg() {
        if (!orgDetail) return;
        try {
            if (orgDetail.kind === "team") {
                const leaderUuid = orgEdit.leaderUuid;
                const memberUuids = uniqueUuids([
                    orgEdit.memberUserUuids,
                    leaderUuid ? [leaderUuid] : [],
                ]);
                await api("PUT", `/api/v1/management/teams/${orgDetail.uuid}`, {
                    name: orgEdit.name,
                    leaderUuid,
                    memberUuids,
                });
            } else {
                const headUuid = orgEdit.headUserUuid;
                const managerUserUuids = orgEdit.managerUserUuids.filter(
                    (id) => id && id !== headUuid,
                );
                const userUuids = uniqueUuids([
                    orgEdit.memberUserUuids,
                    headUuid ? [headUuid] : [],
                    managerUserUuids,
                ]);
                await api(
                    "PUT",
                    `/api/v1/management/departments/${orgDetail.uuid}`,
                    {
                        name: orgEdit.name,
                        childDepartmentUuids: orgEdit.childDepartmentUuids,
                        teamUuids: orgEdit.teamUuids,
                        headUserUuid: headUuid,
                        managerUserUuids,
                        userUuids,
                    },
                );
            }
        } catch (e) {
            showToast(apiErrorMessage(e, "保存に失敗しました"), "error");
            return;
        }
        orgModalOpen = false;
        await Promise.all([loadOrgTree()]);
        showToast("保存しました");
    }

    function askDeleteOrg() {
        if (!orgDetail) return;
        confirmDanger = true;
        confirmOnCancel = null;
        confirmTitle = "削除の確認";
        confirmMessage = `${orgDetail.name} を削除しますか？`;
        confirmAction = async () => {
            if (!orgDetail) return;
            const url =
                orgDetail.kind === "team"
                    ? `/api/v1/management/teams/${orgDetail.uuid}`
                    : `/api/v1/management/departments/${orgDetail.uuid}`;
            try {
                await api("DELETE", url);
            } catch (e) {
                showToast(apiErrorMessage(e, "削除に失敗しました"), "error");
                return;
            }
            orgModalOpen = false;
            await loadOrgTree();
            showToast("削除しました");
        };
        confirmOpen = true;
    }

    async function runConfirm() {
        confirmOpen = false;
        const action = confirmAction;
        confirmAction = null;
        confirmOnCancel = null;
        if (action) await action();
    }

    function cancelConfirm() {
        confirmOpen = false;
        if (confirmOnCancel) confirmOnCancel();
        confirmAction = null;
        confirmOnCancel = null;
    }

    function closeModals() {
        if (confirmOpen) {
            cancelConfirm();
            return;
        }
        orgModalOpen = false;
        createDeptOpen = false;
        createTeamOpen = false;
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (e.key === "Escape") closeModals();
    }

    let orgTreeExpandedOnce = false;

    $effect(() => {
        if (orgLoading || orgTreeExpandedOnce) return;
        orgTreeExpandedOnce = true;
        expandAllDept();
    });
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="mt-6">
    <div class="flex justify-between mb-4 items-center">
        <div class="flex justfy-start gap-2 items-center">
            {#if expandedAllDept}
                <button
                    type="button"
                    class="btn btn-ghost btn-xs btn-square shrink-0 btn-outline"
                    aria-label="部署を展開"
                    onclick={() => toggleExpandAllDept()}>
                    <ChevronsDownUp
                        class="h-4 w-4 transition-transform {expandedAllDept
                            ? 'rotate-180'
                            : ''}" />
                </button>
                閉じる
            {:else}
                <button
                    type="button"
                    class="btn btn-ghost btn-xs btn-square shrink-0 btn-outline"
                    aria-label="部署を展開"
                    onclick={() => toggleExpandAllDept()}>
                    <ChevronsUpDown
                        class="h-4 w-4 transition-transform {expandedAllDept
                            ? 'rotate-180'
                            : ''}" />
                </button>
                全て展開
            {/if}
        </div>
        <div class="flex gap-2">
            <button
                type="button"
                class="btn btn-primary btn-sm"
                onclick={() => openCreateDeptModal()}>
                部署を追加
            </button>
            <button
                type="button"
                class="btn btn-outline btn-sm"
                onclick={() => openCreateTeamModal()}>
                チームを追加
            </button>
        </div>
    </div>
    <div
        class="rounded-3xl border border-base-300 bg-base-100 shadow-sm overflow-hidden">
        {#if orgLoading}
            <div class="p-6 space-y-3">
                {#each Array(6) as _, i (i)}
                    <div class="skeleton h-10 w-full rounded-xl"></div>
                {/each}
            </div>
        {:else if orgTree.length === 0}
            <div class="p-12 text-center text-base-content/50 text-sm">
                部署・チームが登録されていません
            </div>
        {:else}
            <OrgTreeDnDList
                {orgTree}
                visibleNodes={visibleOrgNodes}
                {expandedDeptUuids}
                onToggleExpand={toggleDeptExpand}
                onOpen={openOrgModal}
                onCreateDept={openCreateDeptModal}
                onCreateTeam={openCreateTeamModal}
                onReorder={moveOrgOrder} />
        {/if}
    </div>
</div>

{#snippet orgUserListBlock(
    heading: string,
    pickButtonLabel: string,
    uuids: string[],
    editable: boolean,
    searchKind: "member" | "manager" | "head" | "leader",
    onPick: () => void,
)}
    {@const listSearch =
        searchKind === "member" || searchKind === "leader"
            ? orgMemberSearch
            : orgManagerSearch}
    {@const visibleUuids = filteredListedUuids(uuids, listSearch)}
    <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
            <span class="label-text font-medium">
                {heading}
                {#if uuids.length > 0 && searchKind !== "head"}
                    <span class="text-base-content/60 font-normal ml-1">
                        {visibleUuids.length}人
                    </span>
                {/if}
            </span>
            {#if editable}
                <button
                    type="button"
                    class="btn btn-outline btn-xs"
                    onclick={onPick}>
                    {pickButtonLabel}
                </button>
            {/if}
        </div>
        {#if uuids.length === 0}
            <div
                class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm text-base-content/50">
                未設定
            </div>
        {:else}
            {#if searchKind === "manager"}
                <input
                    type="search"
                    class="input input-bordered input-sm w-full placeholder-current"
                    placeholder="氏名で検索"
                    bind:value={orgManagerSearch}
                    autocomplete="off" />
            {:else if searchKind !== "head"}
                <input
                    type="search"
                    class="input input-bordered input-sm w-full placeholder-current"
                    placeholder="氏名で検索"
                    bind:value={orgMemberSearch}
                    autocomplete="off" />
            {/if}
            <div
                class="border border-base-300 rounded-2xl max-h-44 overflow-y-auto p-2">
                {#each visibleUuids as uid (`org-${searchKind}-${uid}`)}
                    {@const u = userByUuid(uid)}
                    <div
                        class="flex items-center gap-2 px-2 py-1.5 rounded-lg text-sm">
                        <Icon
                            url={u ? userAvatar(u) : null}
                            text={u?.name ?? userName(uid)}
                            width={28}
                            height={28}
                            alt={u?.name ?? ""}></Icon>
                        <span class="truncate">{u?.name ?? userName(uid)}</span>
                        {#if u?.deleted}
                            <UserStatusBadge
                                status={"deleted"}
                                badgeCss={"shrink-0"}></UserStatusBadge>
                        {:else if u?.suspended}
                            <UserStatusBadge
                                status={"suspended"}
                                badgeCss={"shrink-0"}></UserStatusBadge>
                        {/if}
                    </div>
                {:else}
                    <p
                        class="px-2 py-3 text-center text-sm text-base-content/50">
                        該当するユーザがありません
                    </p>
                {/each}
            </div>
        {/if}
    </div>
{/snippet}

{#snippet orgListBlock(
    heading: string,
    pickButtonLabel: string,
    uuids: string[],
    editable: boolean,
    searchKind: "child" | "team",
    onPick: () => void,
)}
    {@const listSearch =
        searchKind === "child" ? orgChildSearch : orgTeamSearch}
    {@const visibleUuids = filteredListedOrgUuids(
        uuids,
        listSearch,
        searchKind,
    )}
    <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
            <span class="label-text font-medium">
                {heading}
                {#if uuids.length > 0}
                    <span class="text-base-content/60 font-normal ml-1">
                        {visibleUuids.length}件
                    </span>
                {/if}
            </span>
            {#if editable}
                <button
                    type="button"
                    class="btn btn-outline btn-xs"
                    onclick={onPick}>
                    {pickButtonLabel}
                </button>
            {/if}
        </div>
        {#if uuids.length === 0}
            <div
                class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm text-base-content/50">
                未設定
            </div>
        {:else}
            {#if searchKind === "child"}
                <input
                    type="search"
                    class="input input-bordered input-sm w-full placeholder-current"
                    placeholder="名前で検索"
                    bind:value={orgChildSearch}
                    autocomplete="off" />
            {:else}
                <input
                    type="search"
                    class="input input-bordered input-sm w-full placeholder-current"
                    placeholder="名前で検索"
                    bind:value={orgTeamSearch}
                    autocomplete="off" />
            {/if}
            <div
                class="border border-base-300 rounded-2xl max-h-44 overflow-y-auto p-2">
                {#each visibleUuids as uid (`org-${searchKind}-${uid}`)}
                    <div
                        class="flex items-center gap-2 px-2 py-1.5 rounded-lg text-sm">
                        <span class="truncate">
                            {searchKind === "child"
                                ? departmentNameByUuid(uid)
                                : teamNameByUuid(uid)}
                        </span>
                    </div>
                {:else}
                    <p
                        class="px-2 py-3 text-center text-sm text-base-content/50">
                        該当する項目がありません
                    </p>
                {/each}
            </div>
        {/if}
    </div>
{/snippet}

<dialog class="modal backdrop-blur-sm" class:modal-open={orgModalOpen}>
    <div
        class="modal-box flex min-h-[50vh] max-h-[85vh] max-w-3xl flex-col overflow-hidden! p-0">
        <div
            class="flex justify-between items-start gap-2 p-6 pb-2 border-b border-base-200 shrink-0">
            <div>
                <h3 class="font-bold text-lg">{orgDetail?.name}</h3>
                <p class="text-sm text-base-content/60">
                    {orgDetail?.kind === "team" ? "チーム" : "部署"}
                </p>
            </div>
            <div class="flex gap-1">
                {#if !orgEditMode}
                    <button
                        type="button"
                        class="btn btn-sm btn-outline"
                        onclick={() => (orgEditMode = true)}>
                        編集
                    </button>
                {/if}
            </div>
        </div>
        {#if !orgEditMode}
            <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
                {#if orgDetail?.kind === "department"}
                    {@const headUser =
                        userByUuid(orgDetail.headUserUuid ?? "") ??
                        ({
                            name: "未指定",
                            suspended: false,
                            deleted: false,
                        } as ManagementUser)}
                    {@const managers = managerUuids(orgDetail.managerUserUuids)}
                    <div
                        class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm">
                        <span class="text-base-content/60">責任者</span>
                        <span class="ml-2 font-medium">
                            {headUser.name}
                        </span>
                        {#if headUser?.deleted}
                            <UserStatusBadge
                                status={"deleted"}
                                badgeCss="shrink-0"></UserStatusBadge>
                        {:else if headUser?.suspended}
                            <UserStatusBadge
                                status={"suspended"}
                                badgeCss="shrink-0"></UserStatusBadge>
                        {/if}
                    </div>
                    <div
                        class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm">
                        <span class="text-base-content/60">管理職</span>
                        <span class="ml-2 font-medium">
                            {#each managers.entries() as [idx, manager] (manager.uuid)}
                                {manager.name}
                                {#if manager.deleted}
                                    <UserStatusBadge
                                        status={"deleted"}
                                        badgeCss={"shrink-0"}></UserStatusBadge>
                                {:else if manager.suspended}
                                    <UserStatusBadge
                                        status={"suspended"}
                                        badgeCss={"shrink-0"}></UserStatusBadge>
                                {/if}
                                {#if idx < managers.length - 1}、{/if}
                            {/each}
                        </span>
                    </div>
                    {@render orgUserListBlock(
                        "メンバー",
                        "メンバーを選択",
                        plainDepartmentMemberUuids(orgDetail),
                        false,
                        "member",
                        () => openOrgPick("member"),
                    )}
                {/if}
                {#if orgDetail?.kind === "team"}
                    <div
                        class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm">
                        <span class="text-base-content/60">チームリーダー</span>
                        <span class="ml-2 font-medium">
                            {orgDetail.leaderUuid
                                ? userName(orgDetail.leaderUuid)
                                : "未設定"}
                        </span>
                    </div>
                    {@render orgUserListBlock(
                        "メンバー",
                        "メンバーを選択",
                        plainTeamMemberUuids(orgDetail),
                        false,
                        "member",
                        () => openOrgPick("member"),
                    )}
                {/if}
            </div>
        {/if}
        {#if orgEditMode}
            <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
                <label class="form-control">
                    <span class="label-text font-medium">名前</span><input
                        class="input input-bordered"
                        bind:value={orgEdit.name} />
                </label>
                {#if orgDetail?.kind === "department"}
                    <div class="space-y-4">
                        {@render orgUserListBlock(
                            "責任者",
                            "責任者を選択",
                            uuidList(orgEdit.headUserUuid),
                            true,
                            "head",
                            () => openOrgPick("head"),
                        )}
                        {@render orgUserListBlock(
                            "管理職",
                            "管理職を選択",
                            orgEdit.managerUserUuids,
                            true,
                            "manager",
                            () => openOrgPick("manager"),
                        )}
                        {@render orgUserListBlock(
                            "メンバー",
                            "メンバーを選択",
                            orgEdit.memberUserUuids,
                            true,
                            "member",
                            () => openOrgPick("member"),
                        )}
                        {@render orgListBlock(
                            "子部署",
                            "子部署を選択",
                            orgEdit.childDepartmentUuids,
                            true,
                            "child",
                            () => openOrgListPick("child"),
                        )}
                        {@render orgListBlock(
                            "チーム",
                            "チームを選択",
                            orgEdit.teamUuids,
                            true,
                            "team",
                            () => openOrgListPick("team"),
                        )}
                    </div>
                {/if}
                {#if orgDetail?.kind === "team"}
                    {@render orgUserListBlock(
                        "チームリーダー",
                        "チームリーダーを選択",
                        uuidList(orgEdit.leaderUuid),
                        true,
                        "leader",
                        () => openOrgPick("leader"),
                    )}
                    {@render orgUserListBlock(
                        "メンバー",
                        "メンバーを選択",
                        orgEdit.memberUserUuids,
                        true,
                        "member",
                        () => openOrgPick("member"),
                    )}
                {/if}
            </div>
        {/if}
        {#if !orgEditMode}
            <div class="modal-action border-t border-base-200 p-4 shrink-0">
                <button
                    type="button"
                    class="btn btn-ghost"
                    onclick={() => (orgModalOpen = false)}>
                    閉じる
                </button>
            </div>
        {/if}
        {#if orgEditMode}
            <div
                class="modal-action border-t border-base-200 p-4 shrink-0 flex justify-between">
                <button
                    type="button"
                    class="btn btn-error btn-outline"
                    onclick={askDeleteOrg}>
                    削除
                </button>
                <div>
                    <button
                        type="button"
                        class="btn btn-ghost"
                        onclick={() => (orgModalOpen = false)}>
                        閉じる
                    </button>
                    <button
                        type="button"
                        class="btn btn-primary"
                        onclick={saveOrg}>
                        保存
                    </button>
                </div>
            </div>
        {/if}
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (orgModalOpen = false)}>
            close
        </button>
    </form>
</dialog>
<dialog class="modal backdrop-blur-sm" class:modal-open={createDeptOpen}>
    <div
        class="modal-box flex min-h-[50vh] max-h-[85vh] max-w-3xl flex-col overflow-hidden! p-0">
        <div class="p-6 pb-2 border-b border-base-200 shrink-0">
            <h3 class="font-bold text-lg">部署を追加</h3>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            <label class="form-control">
                <span class="label-text font-medium">部署名</span><input
                    class="input input-bordered"
                    bind:value={createDeptForm.name} />
            </label>
            <label class="form-control">
                <span class="label-text font-medium">親部署（任意）</span>
                <select
                    class="select select-bordered"
                    bind:value={createDeptForm.parentDepartmentUuid}>
                    <option value="">なし（ルート）</option>
                    {#each options.departments as d (`parent-${d.uuid}`)}
                        <option value={d.uuid}>{d.name}</option>
                    {/each}
                </select>
            </label>
            {@render orgUserListBlock(
                "責任者",
                "責任者を選択",
                uuidList(createDeptForm.headUserUuid),
                true,
                "head",
                () => openOrgPick("head", "createDept"),
            )}
            {@render orgUserListBlock(
                "管理職",
                "管理職を選択",
                createDeptForm.managerUserUuids,
                true,
                "manager",
                () => openOrgPick("manager", "createDept"),
            )}
            {@render orgUserListBlock(
                "メンバー",
                "メンバーを選択",
                createDeptForm.memberUserUuids,
                true,
                "member",
                () => openOrgPick("member", "createDept"),
            )}
        </div>
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createDeptOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={submitCreateDept}>
                作成
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (createDeptOpen = false)}>
            close
        </button>
    </form>
</dialog>
<dialog class="modal backdrop-blur-sm" class:modal-open={confirmOpen}>
    <div class="modal-box">
        <h3 class="font-bold">{confirmTitle}</h3>
        <p class="py-4 text-sm text-base-content/80">{confirmMessage}</p>
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={cancelConfirm}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn"
                class:btn-error={confirmDanger}
                class:btn-primary={!confirmDanger}
                onclick={runConfirm}>
                {confirmDanger ? "確定" : "変更する"}
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={cancelConfirm}>close</button>
    </form>
</dialog>
<dialog class="modal backdrop-blur-sm" class:modal-open={createTeamOpen}>
    <div
        class="modal-box flex min-h-[50vh] max-h-[85vh] max-w-3xl flex-col overflow-hidden! p-0">
        <div class="p-6 pb-2 border-b border-base-200 shrink-0">
            <h3 class="font-bold text-lg">チームを追加</h3>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            <label class="form-control">
                <span class="label-text font-medium">部署</span>
                <select
                    class="select select-bordered"
                    value={createTeamForm.departmentUuid}
                    onchange={onCreateTeamDepartmentChange}>
                    <option value="" disabled>部署を選択</option>
                    {#each options.departments as d (`create-team-dept-${d.uuid}`)}
                        <option value={d.uuid}>{d.name}</option>
                    {/each}
                </select>
            </label>
            <label class="form-control">
                <span class="label-text font-medium">チーム名</span>
                <input
                    class="input input-bordered"
                    bind:value={createTeamForm.name} />
            </label>
            {@render orgUserListBlock(
                "チームリーダー",
                "チームリーダーを選択",
                uuidList(createTeamForm.leaderUuid),
                true,
                "leader",
                () => openOrgPick("leader", "createTeam"),
            )}
            {@render orgUserListBlock(
                "メンバー",
                "メンバーを選択",
                createTeamForm.memberUserUuids,
                true,
                "member",
                () => openOrgPick("member", "createTeam"),
            )}
        </div>
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createTeamOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={saveCreateTeam}>
                作成
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (createTeamOpen = false)}>
            close
        </button>
    </form>
</dialog>

<MemberPickModal
    class="min-h-[60vh]"
    open={orgMemberPickOpen}
    title={orgMemberPickTitle}
    users={orgMemberPickUsers}
    multiple={orgMemberPickMultiple}
    selectedUuids={orgMemberPickSelectedUuids}
    excludeUuids={orgMemberPickExcludeUuids}
    onApply={applyOrgMemberPick}
    onClose={() => (orgMemberPickOpen = false)} />

<OrgListPickModal
    class="min-h-[60vh]"
    open={orgListPickOpen}
    title={orgListPickTitle}
    items={orgListPickItems}
    selectedUuids={orgListPickSelectedUuids}
    unitLabel={orgListPickUnitLabel}
    onApply={applyOrgListPick}
    onClose={() => (orgListPickOpen = false)} />
