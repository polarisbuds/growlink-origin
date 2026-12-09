<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { api } from "$lib/api";
    import { uploadUrl } from "$lib/path";
    import { showToast } from "$lib/toast";
    import Users from "lucide-svelte/icons/users";
    import Building2 from "lucide-svelte/icons/building-2";
    import Bell from "lucide-svelte/icons/bell";
    import Briefcase from "lucide-svelte/icons/briefcase";
    import Search from "lucide-svelte/icons/search";
    import ChevronsUpDown from "lucide-svelte/icons/chevrons-up-down";
    import ChevronsDownUp from "lucide-svelte/icons/chevrons-down-up";
    import ChevronRight from "lucide-svelte/icons/chevron-right";
    import ChevronDown from "lucide-svelte/icons/chevron-down";
    import Info from "lucide-svelte/icons/info";
    import MemberPickModal from "$lib/components/MemberPickModal.svelte";
    import OrgListPickModal from "$lib/components/OrgListPickModal.svelte";
    import MultiCheckSelect from "$lib/components/MultiCheckSelect.svelte";
    import { fade } from "svelte/transition";
    import { typewriter } from "$lib/transition/typewriter";
    import Logo from "$lib/components/Logo.svelte";
    import Icon from "$lib/components/Icon.svelte";
    import Trash2 from "lucide-svelte/icons/trash-2";
    import OrgTreeDnDList from "$lib/components/org-tree/OrgTreeDnDList.svelte";
    import {
        buildManagementUsersQuery,
        lastPageForTotal,
        visiblePageNumbers,
        type ManagementUsersPageResponse,
        type ManagementUserListQuery,
        type UserAccountStatusFilter,
    } from "$lib/management-users-pager";

    const USER_ACCOUNT_STATUS_OPTIONS: {
        value: UserAccountStatusFilter;
        label: string;
    }[] = [
        { value: "all", label: "すべて" },
        { value: "active", label: "有効のみ" },
        { value: "suspended", label: "停止済み" },
    ];

    const AUTHORITY_OPTIONS = [
        { value: "general", label: "メンバー" },
        { value: "boss", label: "ボス" },
        { value: "owner", label: "オーナー" },
    ];
    const SYSTEM_ROLE_OPTIONS = [
        { value: "none", label: "なし" },
        { value: "system_admin", label: "システム管理者" },
        { value: "analyst", label: "分析者" },
    ];
    type DeptAssignment = {
        departmentUuid: string;
        roleUuid: string;
        departmentName?: string;
    };
    type TeamAssignment = {
        teamUuid: string;
        isLeader?: boolean;
    };

    type ManagementUser = {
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
        imageUri?: string;
    };

    type OrgTreeNode = {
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

    type OrgMember = { userUuid: string; userName: string; title: string };

    type OrgDetail = {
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

    type UserForm = {
        uuid: string;
        name: string;
        authority: string;
        systemRole: string;
        imageUri: string | undefined;
        departments: DeptAssignment[];
        teams: TeamAssignment[];
        suspended: boolean;
    };

    type Options = {
        departments: { uuid: string; name: string; isRoot: boolean }[];
        teams: {
            uuid: string;
            name: string;
            departmentName: string;
            departmentUuid: string;
        }[];
        roles: { uuid: string; name: string }[];
    };

    type RoleItem = { uuid: string; name: string };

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

    let tab = $state<"users" | "departments" | "roles" | "remind">("users");
    let users = $state<ManagementUser[]>([]);
    let orgTree = $state<OrgTreeNode[]>([]);
    let options = $state<Options>({ departments: [], teams: [], roles: [] });
    let selectedUserUuids = $state<string[]>([]);
    let nameOrMailSearch = $state("");
    let nameOrMailSearchDebounced = $state("");
    let userDeptFilter = $state<string[]>([]);
    let userAccountStatus = $state<UserAccountStatusFilter>("all");
    let currentUserPage = $state(1);
    const USER_PAGE_SIZE = 20;
    let usersDirectoryLoading = $state(true);
    let userListLoading = $state(true);
    let userListTotal = $state(0);
    let userPageCache = $state<Map<number, ManagementUser[]>>(new Map());
    let userLoadGeneration = 0;
    let orgLoading = $state(true);
    const REMIND_WEEKDAY_ITEMS = [
        { uuid: "monday", label: "月" },
        { uuid: "tuesday", label: "火" },
        { uuid: "wednesday", label: "水" },
        { uuid: "thursday", label: "木" },
        { uuid: "friday", label: "金" },
    ];
    let remind = $state({
        notifyStartWeek: 5,
        notifyTime: "10:00",
        notifyAtMonday: false,
        notifyAtTuesday: false,
        notifyAtWednesday: false,
        notifyAtThursday: false,
        notifyAtFriday: false,
    });
    let remindWeekdaySelectedUuids = $state<string[]>([
        "monday",
        "tuesday",
        "wednesday",
        "thursday",
        "friday",
    ]);

    function remindWeekdayUuidsFromFlags(flags: {
        notifyAtMonday: boolean;
        notifyAtTuesday: boolean;
        notifyAtWednesday: boolean;
        notifyAtThursday: boolean;
        notifyAtFriday: boolean;
    }): string[] {
        const out: string[] = [];
        if (flags.notifyAtMonday) out.push("monday");
        if (flags.notifyAtTuesday) out.push("tuesday");
        if (flags.notifyAtWednesday) out.push("wednesday");
        if (flags.notifyAtThursday) out.push("thursday");
        if (flags.notifyAtFriday) out.push("friday");
        return out;
    }

    function syncRemindFlagsFromWeekdaySelection(uuids: string[]) {
        const selected = new Set(uuids);
        remind.notifyAtMonday = selected.has("monday");
        remind.notifyAtTuesday = selected.has("tuesday");
        remind.notifyAtWednesday = selected.has("wednesday");
        remind.notifyAtThursday = selected.has("thursday");
        remind.notifyAtFriday = selected.has("friday");
    }
    const LINE_WORKS_MESSAGE_META = [
        {
            title: "未提出",
            description:
                "回答の未提出を通知する通知文です。「メンティーにのみ」通知が送信されます。",
            allowsCtrl: false,
        },
        {
            title: "未実施",
            description:
                "面談の未実施を通知する通知文です。「メンターにのみ」通知が送信されます。",
            allowsCtrl: false,
        },
        {
            title: "提出",
            description:
                "回答を記入し提出したことを通知する通知文です。「メンターにのみ」通知が送信されます。",
            allowsCtrl: false,
        },
        {
            title: "提出取消",
            description:
                "回答済みを取り消したことを通知する通知文です。「メンターにのみ」通知が送信されます。",
            allowsCtrl: false,
        },
        {
            title: "面談作成",
            description: `面談計画が作成されたことを通知する通知文です。作成者により通知先は以下に分岐します。
・「メンティー」が作成した場合は、「メンターにのみ」に通知が送信されます。
・「メンター」が作成した場合は、「メンティーにのみ」に通知が送信されます。
・どちらでもない場合（毎月の自動作成含む）は、「メンター」・「メンティー」ともに通知が送信されます。`,
            allowsCtrl: true,
        },
        {
            title: "面談日設定",
            description: `面談の実施日を設定したことを通知する通知文です。
・「メンター」が削除した場合は「メンティーにのみ」通知が送信されます。
・「メンティー」が削除した場合は「メンターにのみ」通知が送信されます。`,
            allowsCtrl: true,
        },
        {
            title: "面談日初期化",
            description: `面談の実施日を手動で削除したことを通知する通知文です。
・「メンター」が削除した場合は「メンティーにのみ」通知が送信されます。
・「メンティー」が削除した場合は「メンターにのみ」通知が送信されます。`,
            allowsCtrl: true,
        },
    ] as const;
    type LineWorksMessageRow = {
        uuid: string;
        title: string;
        content: string;
        description: string;
        allowsCtrl: boolean;
    };
    let remindSection = $state<"send" | "messages">("send");
    let lineWorksMessageTab = $state("");
    let lineWorksMessages = $state<LineWorksMessageRow[]>([]);
    let lineWorksMessageBodyEl = $state<HTMLTextAreaElement | null>(null);
    type LineWorksPreviewAudience = "mentor" | "mentee";
    let lineWorksPreviewAudience = $state<LineWorksPreviewAudience>("mentor");
    let lineWorksPreviewText = $state("");
    let lineWorksPreviewCutFailed = $state(false);
    let lineWorksMessagesLoaded = $state(false);
    let lineWorksPreviewRequest = 0;
    const LINE_WORKS_PLACEHOLDERS = [
        { label: "メンター", token: "[mentor]" },
        { label: "メンティー", token: "[mentee]" },
        { label: "実施年", token: "[year]" },
        { label: "実施月", token: "[month]" },
        { label: "実施日", token: "[day]" },
        { label: "URL", token: "[url]" },
        { label: `更新者名`, token: "[upd_name]" },
        { label: `更新者アドレス`, token: "[upd_mail]" },
    ] as const;
    const LINE_WORKS_CTRL_PLACEHOLDERS = [
        {
            label: "メンター限定範囲",
            token: "{#mentor}{/mentor}",
            backCnt: "{/mentor}".length,
            tip: "メンターにのみ表示される文章を設定します",
        },
        {
            label: "メンティ限定範囲",
            token: "{#mentee}{/mentee}",
            backCnt: "{/mentee}".length,
            tip: "メンティにのみ表示される文章を設定します",
        },
    ] as const;
    let orgChildSearch = $state("");
    let orgTeamSearch = $state("");
    let orgMemberSearch = $state("");
    let userModalOpen = $state(false);
    let userForm = $state<UserForm | null>(null);
    let authoritySelect = $state("general");
    let systemRoleSelect = $state("none");
    type BulkDeptMode = "transfer" | "add" | "exclude";
    let bulkDeptTransferOpen = $state(false);
    let bulkDeptMode = $state<BulkDeptMode>("transfer");
    let bulkDeptFromUuid = $state("");
    let bulkDeptToUuid = $state("");
    let createUserOpen = $state(false);
    let createUserForm = $state({
        name: "",
        email: "",
        password: "",
        departments: [] as DeptAssignment[],
        teams: [] as TeamAssignment[],
    });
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
    let roles = $state<RoleItem[]>([]);
    let rolesLoading = $state(true);
    let createRoleOpen = $state(false);
    let createRoleForm = $state({ name: "" });
    let editRoleOpen = $state(false);
    let editRoleForm = $state({ uuid: "", name: "" });
    let expandedDeptUuids = $state<Set<string>>(new Set());

    function orgTreeDepartmentUuids(tree: OrgTreeNode[]): string[] {
        return tree.filter((n) => n.kind === "department").map((n) => n.uuid);
    }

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

    let memberPickerUsers = $derived(
        users.map((u) => ({
            uuid: u.uuid,
            name: u.name,
            email: u.email,
            imageUri: u.imageUri,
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
            if (u.departmentUuid === departmentUuid) return true;
            return (u.departments || []).some(
                (d) => d.departmentUuid === departmentUuid,
            );
        });
    }

    function toPickerUsers(candidates: ManagementUser[]) {
        return candidates.map((u) => ({
            uuid: u.uuid,
            name: u.name,
            email: u.email,
            imageUri: u.imageUri,
        }));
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
        return (options.teams || []).map((t) => ({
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
        return options.departments.find((d) => d.uuid === uuid)?.name || uuid;
    }

    function teamNameByUuid(uuid: string): string {
        return options.teams.find((t) => t.uuid === uuid)?.name || uuid;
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

    function plainDepartmentMemberUuids(detail: OrgDetail): string[] {
        const head = detail.headUserUuid || "";
        const managers = new Set(detail.managerUserUuids || []);
        return (detail.userUuids || []).filter(
            (id) => id && id !== head && !managers.has(id),
        );
    }

    function plainTeamMemberUuids(detail: OrgDetail): string[] {
        const leader = detail.leaderUuid || "";
        return (detail.memberUuids || []).filter((id) => id && id !== leader);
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
        })),
    );
    let teamLeaderCandidates = $derived(users);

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

    type BulkRoleAuthorityKind = "authority" | "systemRole";
    let bulkRoleAuthorityConfirmOpen = $state(false);
    let bulkConfirmKind = $state<BulkRoleAuthorityKind | null>(null);
    let bulkConfirmValue = $state("");
    let bulkConfirmMessage = $state("");

    let displayedUsers = $derived(userPageCache.get(currentUserPage) ?? []);

    let userLastPage = $derived(
        lastPageForTotal(userListTotal, USER_PAGE_SIZE),
    );
    let userPagerPages = $derived(
        visiblePageNumbers(currentUserPage, userLastPage),
    );
    let lineworksNotifyMessageIsInvalid = $derived(
        isInvalidLineworksMessageContent(
            lineWorksMessageContent(lineWorksMessageTab),
        ),
    );
    let selectedLineWorksMessage = $derived(
        lineWorksMessages.find((m) => m.uuid === lineWorksMessageTab) ?? null,
    );
    let lineworksNotifyMessage = $derived(
        selectedLineWorksMessage?.description ?? "",
    );

    function isInvalidLineworksMessageContent(text: string): boolean {
        const tagPattern = /\{#mentor\}|\{\/mentor\}|\{#mentee\}|\{\/mentee\}/g;
        const stack: ("mentor" | "mentee")[] = [];
        for (const match of text.matchAll(tagPattern)) {
            const tag = match[0];
            switch (tag) {
                case "{#mentor}":
                    if (stack.length > 0) return true;
                    stack.push("mentor");
                    break;
                case "{#mentee}":
                    if (stack.length > 0) return true;
                    stack.push("mentee");
                    break;
                case "{/mentor}":
                    if (stack.pop() !== "mentor") return true;
                    break;
                case "{/mentee}":
                    if (stack.pop() !== "mentee") return true;
                    break;
            }
        }
        return stack.length !== 0;
    }

    function userListQuery(page: number): ManagementUserListQuery {
        return {
            page,
            text: nameOrMailSearchDebounced,
            departmentUuids: userDeptFilter,
            accountStatus: userAccountStatus,
        };
    }

    function trimUserPageCache(around: number) {
        const next = new Map<number, ManagementUser[]>();
        for (const p of [around - 1, around, around + 1]) {
            const rows = userPageCache.get(p);
            if (p >= 1 && rows) next.set(p, rows);
        }
        userPageCache = next;
    }

    async function fetchUserPage(
        page: number,
        gen: number,
    ): Promise<ManagementUsersPageResponse | null> {
        const qs = buildManagementUsersQuery(userListQuery(page));
        try {
            const res = await api<ManagementUsersPageResponse>(
                "GET",
                `/api/v1/management/users?${qs}`,
            );
            if (gen !== userLoadGeneration) return null;
            return res;
        } catch {
            if (gen !== userLoadGeneration) return null;
            return null;
        }
    }

    async function storeUserPage(page: number, gen: number) {
        const res = await fetchUserPage(page, gen);
        if (!res || gen !== userLoadGeneration) return;
        userListTotal = res.total;
        const next = new Map(userPageCache);
        next.set(page, res.items as ManagementUser[]);
        userPageCache = next;
    }

    async function prefetchUserNeighbors(page: number, gen: number) {
        const last = lastPageForTotal(userListTotal, USER_PAGE_SIZE);
        const tasks: Promise<void>[] = [];
        if (page > 1) tasks.push(storeUserPage(page - 1, gen));
        if (page < last) tasks.push(storeUserPage(page + 1, gen));
        await Promise.all(tasks);
        if (gen !== userLoadGeneration) return;
        trimUserPageCache(page);
    }

    async function goToUserPage(page: number) {
        if (
            page < 1 ||
            page > lastPageForTotal(userListTotal, USER_PAGE_SIZE)
        ) {
            return;
        }
        const gen = ++userLoadGeneration;
        const cached = userPageCache.get(page);
        if (cached) {
            currentUserPage = page;
            void prefetchUserNeighbors(page, gen);
            return;
        }
        userListLoading = true;
        currentUserPage = page;
        await storeUserPage(page, gen);
        userListLoading = false;
        if (gen !== userLoadGeneration) return;
        await prefetchUserNeighbors(page, gen);
    }

    async function reloadUsersFromPageOne() {
        const gen = ++userLoadGeneration;
        userPageCache = new Map();
        currentUserPage = 1;
        userListLoading = true;
        await storeUserPage(1, gen);
        userListLoading = false;
        if (gen !== userLoadGeneration) return;
        await prefetchUserNeighbors(1, gen);
    }

    async function refreshUserList() {
        const gen = ++userLoadGeneration;
        let page = currentUserPage;
        userPageCache = new Map();
        await storeUserPage(page, gen);
        if (gen !== userLoadGeneration) return;
        const last = lastPageForTotal(userListTotal, USER_PAGE_SIZE);
        if (page > last) {
            page = Math.max(1, last);
            currentUserPage = page;
            await storeUserPage(page, gen);
        }
        if (gen !== userLoadGeneration) return;
        await prefetchUserNeighbors(page, gen);
    }

    async function refreshUserData() {
        await loadAllUsers();
        await refreshUserList();
    }

    function departmentLabels(u: ManagementUser): string[] {
        const fromRows = (u.departments || [])
            .map((d) => d.departmentName || "")
            .filter((name) => name !== "");
        const names =
            fromRows.length > 0
                ? fromRows
                : u.departmentName
                  ? [u.departmentName]
                  : [];
        return [...new Set(names)];
    }

    function teamLabels(u: ManagementUser): string[] {
        const byUuid = new Map(options.teams.map((t) => [t.uuid, t.name]));
        return [
            ...new Set(
                (u.teams || [])
                    .map((t) => byUuid.get(t.teamUuid) || "")
                    .filter((name) => name !== ""),
            ),
        ];
    }

    let allUsersSelected = $derived(
        displayedUsers.length > 0 &&
            displayedUsers.every((u) => selectedUserUuids.includes(u.uuid)),
    );

    let selectedUsers = $derived(
        users.filter((u) => selectedUserUuids.includes(u.uuid)),
    );
    let canBulkChangeDept = $derived(selectedUserUuids.length > 0);
    let canSuspendSelected = $derived(selectedUsers.some((u) => !u.suspended));
    let canUnsuspendSelected = $derived(selectedUsers.some((u) => u.suspended));
    let bulkDeptFromChoices = $derived(
        (() => {
            const set = new Set<string>();
            for (const u of selectedUsers) {
                const rows = userDepartmentRows(u);
                for (let i = 0; i < rows.length; i++) {
                    const id = rows[i].departmentUuid;
                    if (id) set.add(id);
                }
            }
            return options.departments.filter((d) => set.has(d.uuid));
        })(),
    );
    let canSubmitBulkDeptTransfer = $derived(
        bulkDeptMode === "transfer"
            ? bulkDeptFromUuid.trim() !== "" &&
                  bulkDeptToUuid.trim() !== "" &&
                  bulkDeptFromUuid !== bulkDeptToUuid
            : bulkDeptMode === "add"
              ? bulkDeptToUuid.trim() !== ""
              : bulkDeptFromUuid.trim() !== "",
    );

    let userFilterSignature = $derived(
        JSON.stringify({
            name: nameOrMailSearchDebounced.trim(),
            dept: userDeptFilter,
            accountStatus: userAccountStatus,
        }),
    );
    let userFilterSignatureMounted = "";

    $effect(() => {
        const text = nameOrMailSearch;
        const t = setTimeout(() => {
            nameOrMailSearchDebounced = text;
        }, 300);
        return () => clearTimeout(t);
    });

    $effect(() => {
        const sig = userFilterSignature;
        if (userFilterSignatureMounted === "") return;
        if (sig === userFilterSignatureMounted) return;
        userFilterSignatureMounted = sig;
        void reloadUsersFromPageOne();
    });

    function authorityLabel(v: string) {
        return AUTHORITY_OPTIONS.find((o) => o.value === v)?.label || v;
    }

    function systemRoleLabel(v: string) {
        return SYSTEM_ROLE_OPTIONS.find((o) => o.value === v)?.label || v;
    }

    function userName(uuid: string) {
        const u = users.find((x) => x.uuid === uuid);
        return u ? u.name : "";
    }

    function managerNames(uuids: string[] | undefined): string {
        const ids = uuids || [];
        if (ids.length === 0) return "未設定";
        return ids
            .map((id) => userName(id))
            .filter(Boolean)
            .join("、");
    }

    function selectedDepartmentUuids(rows: DeptAssignment[]) {
        return rows.map((row) => row.departmentUuid).filter((id) => id !== "");
    }

    function departmentsHaveTeams(departments: DeptAssignment[]) {
        const deptIds = new Set(selectedDepartmentUuids(departments));
        return options.teams.some((team) => deptIds.has(team.departmentUuid));
    }

    function departmentChoices(rows: DeptAssignment[], index: number) {
        const taken = new Set(
            rows
                .map((row, i) => (i === index ? "" : row.departmentUuid))
                .filter((id) => id !== ""),
        );
        const current = rows[index]?.departmentUuid || "";
        return options.departments.filter(
            (dept) => !taken.has(dept.uuid) || dept.uuid === current,
        );
    }

    function teamChoices(
        departments: DeptAssignment[],
        teams: TeamAssignment[],
        index: number,
    ) {
        const deptIds = new Set(selectedDepartmentUuids(departments));
        const taken = new Set(
            teams
                .map((row, i) => (i === index ? "" : row.teamUuid))
                .filter((id) => id !== ""),
        );
        const current = teams[index]?.teamUuid || "";
        return options.teams.filter(
            (team) =>
                deptIds.has(team.departmentUuid) &&
                (!taken.has(team.uuid) || team.uuid === current),
        );
    }

    function pruneTeamRows(
        departments: DeptAssignment[],
        teams: TeamAssignment[],
    ) {
        const deptIds = new Set(selectedDepartmentUuids(departments));
        return teams.filter((row) => {
            const team = options.teams.find(
                (item) => item.uuid === row.teamUuid,
            );
            return !!team && deptIds.has(team.departmentUuid);
        });
    }

    function nextDepartmentRow(rows: DeptAssignment[]): DeptAssignment | null {
        const taken = new Set(rows.map((row) => row.departmentUuid));
        const dept = options.departments.find((item) => !taken.has(item.uuid));
        if (!dept) return null;
        return {
            departmentUuid: dept.uuid,
            roleUuid: "",
        };
    }

    function nextTeamRow(
        departments: DeptAssignment[],
        teams: TeamAssignment[],
    ): TeamAssignment | null {
        const choices = teamChoices(
            departments,
            [...teams, { teamUuid: "" }],
            teams.length,
        );
        const team = choices[0];
        if (!team) return null;
        return { teamUuid: team.uuid };
    }

    function onUserDepartmentChange() {
        if (!userForm) return;
        userForm = {
            ...userForm,
            teams: pruneTeamRows(userForm.departments, userForm.teams),
        };
    }

    function setUserDepartmentUuid(index: number, departmentUuid: string) {
        if (!userForm) return;
        userForm = {
            ...userForm,
            departments: userForm.departments.map((row, j) =>
                j === index ? { ...row, departmentUuid } : row,
            ),
        };
        onUserDepartmentChange();
    }

    function setUserDepartmentRole(index: number, roleUuid: string) {
        if (!userForm) return;
        userForm = {
            ...userForm,
            departments: userForm.departments.map((row, j) =>
                j === index ? { ...row, roleUuid } : row,
            ),
        };
    }

    function addUserDepartmentRow() {
        if (!userForm) return;
        const row = nextDepartmentRow(userForm.departments);
        if (!row) return;
        userForm.departments = [...userForm.departments, row];
    }

    function removeUserDepartmentRow(index: number) {
        if (!userForm) return;
        userForm.departments = userForm.departments.filter(
            (_, i) => i !== index,
        );
        onUserDepartmentChange();
    }

    function addUserTeamRow() {
        if (!userForm) return;
        const row = nextTeamRow(userForm.departments, userForm.teams);
        if (!row) return;
        userForm.teams = [...userForm.teams, row];
    }

    function removeUserTeamRow(index: number) {
        if (!userForm) return;
        userForm.teams = userForm.teams.filter((_, i) => i !== index);
    }

    function onCreateDepartmentChange() {
        createUserForm.teams = pruneTeamRows(
            createUserForm.departments,
            createUserForm.teams,
        );
    }

    function addCreateDepartmentRow() {
        const row = nextDepartmentRow(createUserForm.departments);
        if (!row) return;
        createUserForm.departments = [...createUserForm.departments, row];
    }

    function removeCreateDepartmentRow(index: number) {
        createUserForm.departments = createUserForm.departments.filter(
            (_, i) => i !== index,
        );
        onCreateDepartmentChange();
    }

    function addCreateTeamRow() {
        const row = nextTeamRow(
            createUserForm.departments,
            createUserForm.teams,
        );
        if (!row) return;
        createUserForm.teams = [...createUserForm.teams, row];
    }

    function removeCreateTeamRow(index: number) {
        createUserForm.teams = createUserForm.teams.filter(
            (_, i) => i !== index,
        );
    }

    function userAvatar(u: ManagementUser) {
        return u.imageUri ? uploadUrl(u.imageUri) : null;
    }

    function userAvatarByUri(uri: string | undefined) {
        return uri ? uploadUrl(uri) : undefined;
    }

    function userInitial(u: ManagementUser) {
        return (u.name || "?").slice(0, 1);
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

    function syncExpandedAfterOrgTreeLoad() {
        const deptUuids = orgTreeDepartmentUuids(orgTree);
        if (deptUuids.length === 0) {
            expandedDeptUuids = new Set();
            return;
        }
        const valid = new Set(deptUuids);
        const hadAll = deptUuids.every((uuid) => expandedDeptUuids.has(uuid));
        if (hadAll) {
            expandedDeptUuids = new Set(deptUuids);
            return;
        }
        const next = new Set<string>();
        for (const uuid of expandedDeptUuids) {
            if (valid.has(uuid)) next.add(uuid);
        }
        expandedDeptUuids = next;
    }

    function toggleExpandAllDept() {
        if (expandedAllDept) collapseDeptToRootLevel();
        else expandAllDept();
    }

    async function loadAllUsers() {
        usersDirectoryLoading = true;
        try {
            const res = await api<ManagementUsersPageResponse>(
                "GET",
                "/api/v1/management/users?all=1",
            );
            users = (res.items || []) as ManagementUser[];
        } catch {
            users = [];
        }
        usersDirectoryLoading = false;
    }

    async function loadOptions() {
        try {
            options = await api<Options>("GET", "/api/v1/management/options");
        } catch {
            /* keep defaults */
        }
    }

    async function loadRoles() {
        rolesLoading = true;
        try {
            roles = await api<RoleItem[]>("GET", "/api/v1/management/roles");
        } catch {
            roles = [];
        }
        rolesLoading = false;
    }

    async function loadOrgTree(silent = false) {
        if (!silent) orgLoading = true;
        try {
            orgTree = await api<OrgTreeNode[]>(
                "GET",
                "/api/v1/management/org/tree",
            );
        } catch {
            if (!silent) orgTree = [];
        }
        syncExpandedAfterOrgTreeLoad();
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

    async function loadRemind() {
        try {
            const data = await api<{
                notifyStartWeek?: number;
                notifyTime?: string;
                notifyAtMonday?: boolean;
                notifyAtTuesday?: boolean;
                notifyAtWednesday?: boolean;
                notifyAtThursday?: boolean;
                notifyAtFriday?: boolean;
            }>("GET", "/api/v1/management/settings/remind");
            remind = {
                notifyStartWeek:
                    data.notifyStartWeek && data.notifyStartWeek >= 1
                        ? data.notifyStartWeek
                        : 1,
                notifyTime: (data.notifyTime || "09:00").slice(0, 5),
                notifyAtMonday: data.notifyAtMonday ?? true,
                notifyAtTuesday: data.notifyAtTuesday ?? true,
                notifyAtWednesday: data.notifyAtWednesday ?? true,
                notifyAtThursday: data.notifyAtThursday ?? true,
                notifyAtFriday: data.notifyAtFriday ?? true,
            };
            remindWeekdaySelectedUuids = remindWeekdayUuidsFromFlags(remind);
        } catch {
            /* keep defaults */
        }
    }

    function lineWorksMessageMeta(title: string) {
        const idx = LINE_WORKS_MESSAGE_META.findIndex((m) => m.title === title);
        const meta = idx >= 0 ? LINE_WORKS_MESSAGE_META[idx] : undefined;
        return {
            order: idx >= 0 ? idx : LINE_WORKS_MESSAGE_META.length,
            description: meta?.description ?? "",
            allowsCtrl: meta?.allowsCtrl ?? false,
        };
    }

    async function loadLineWorksMessages() {
        try {
            const data = await api<{
                messages?: { uuid: string; title: string; content: string }[];
            }>("GET", "/api/v1/management/settings/line-works-messages");
            const rows = (data.messages ?? []).map((row) => {
                const meta = lineWorksMessageMeta(row.title);
                return { ...row, ...meta };
            });
            rows.sort((a, b) => a.order - b.order);
            lineWorksMessages = rows.map(({ order: _order, ...row }) => row);
            if (!rows.some((row) => row.uuid === lineWorksMessageTab)) {
                lineWorksMessageTab = rows[0]?.uuid ?? "";
            }
        } catch {
            lineWorksMessages = [];
            lineWorksMessageTab = "";
        }
    }

    function updateLineWorksMessageContent(uuid: string, content: string) {
        const idx = lineWorksMessages.findIndex((m) => m.uuid === uuid);
        if (idx < 0) return;
        lineWorksMessages = lineWorksMessages.map((m, i) =>
            i === idx ? { ...m, content } : m,
        );
    }

    function lineWorksMessageContent(uuid: string) {
        return lineWorksMessages.find((m) => m.uuid === uuid)?.content ?? "";
    }

    async function refreshLineWorksPreview() {
        const uuid = lineWorksMessageTab;
        const row = lineWorksMessages.find((m) => m.uuid === uuid);
        const audience = lineWorksPreviewAudience;
        const request = ++lineWorksPreviewRequest;
        if (!row) return;
        try {
            const preview = await api<{ text: string; cutFailed: boolean }>(
                "POST",
                "/api/v1/management/settings/line-works-messages/preview",
                {
                    title: row.title,
                    content: row.content,
                    audience,
                },
            );
            if (request !== lineWorksPreviewRequest) return;
            lineWorksPreviewText = preview.text ?? "";
            lineWorksPreviewCutFailed = preview.cutFailed;
        } catch (e) {
            if (request !== lineWorksPreviewRequest) return;
            showToast(
                apiErrorMessage(e, "プレビューの取得に失敗しました"),
                "error",
            );
        }
    }

    $effect(() => {
        if (lineWorksMessages.length > 0) lineWorksMessagesLoaded = true;
    });

    $effect(() => {
        lineWorksMessageTab;
        lineWorksPreviewAudience;
        if (!lineWorksMessagesLoaded || lineWorksMessageTab === "") return;
        untrack(() => {
            refreshLineWorksPreview();
        });
    });

    async function insertLineWorksPlaceholder(token: string) {
        const uuid = lineWorksMessageTab;
        const el = lineWorksMessageBodyEl;
        const current = lineWorksMessageContent(uuid);
        if (!el) {
            updateLineWorksMessageContent(uuid, current + token);
            return;
        }
        const start = el.selectionStart ?? current.length;
        const end = el.selectionEnd ?? current.length;
        const next = current.slice(0, start) + token + current.slice(end);
        updateLineWorksMessageContent(uuid, next);
        const pos = start + token.length;
        await tick();
        el.focus();
        el.setSelectionRange(pos, pos);
    }

    async function insertLineWorksCtrlPlaceholder(
        token: string,
        backCnt: number,
    ) {
        const uuid = lineWorksMessageTab;
        const el = lineWorksMessageBodyEl;
        const current = lineWorksMessageContent(uuid);
        if (!el) {
            updateLineWorksMessageContent(uuid, current + token);
            return;
        }
        const start = el.selectionStart ?? current.length;
        const end = el.selectionEnd ?? current.length;
        const next = current.slice(0, start) + token + current.slice(end);
        updateLineWorksMessageContent(uuid, next);
        await tick();
        const pos = start + token.length - backCnt;
        el.focus();
        el.setSelectionRange(pos, pos);
    }

    function toggleAllUsers(checked: boolean) {
        const pageUuids = displayedUsers.map((u) => u.uuid);
        if (checked) {
            const set = new Set(selectedUserUuids);
            for (const id of pageUuids) set.add(id);
            selectedUserUuids = [...set];
        } else {
            const pageSet = new Set(pageUuids);
            selectedUserUuids = selectedUserUuids.filter(
                (id) => !pageSet.has(id),
            );
        }
    }

    function openUserModal(u: ManagementUser) {
        const departments = (
            u.departments && u.departments.length
                ? u.departments
                : [
                      {
                          departmentUuid: u.departmentUuid || "",
                          roleUuid: u.roleUuid || "",
                      },
                  ]
        ).map((row) => ({
            departmentUuid: row.departmentUuid,
            roleUuid: row.roleUuid,
        }));
        const teams = (u.teams || []).map((row) => ({
            teamUuid: row.teamUuid,
            isLeader: !!row.isLeader,
        }));
        userForm = {
            uuid: u.uuid,
            name: u.name,
            authority: u.authority,
            systemRole: u.systemRole,
            imageUri: u.imageUri,
            departments,
            teams: pruneTeamRows(departments, teams),
            suspended: u.suspended,
        };
        authoritySelect = u.authority;
        systemRoleSelect = u.systemRole;
        userModalOpen = true;
    }

    function onAuthoritySelectChange() {
        if (!userForm) return;
        const newVal = authoritySelect;
        const oldVal = userForm.authority;
        if (newVal === oldVal) return;
        confirmDanger = false;
        confirmTitle = "権限の変更";
        confirmMessage = `権限を「${authorityLabel(newVal)}」に変更しますか？`;
        confirmAction = () => {
            if (userForm) userForm.authority = newVal;
        };
        confirmOnCancel = () => {
            authoritySelect = userForm?.authority ?? authoritySelect;
        };
        confirmOpen = true;
    }

    function onSystemRoleSelectChange() {
        if (!userForm) return;
        const newVal = systemRoleSelect;
        const oldVal = userForm.systemRole;
        if (newVal === oldVal) return;
        confirmDanger = false;
        confirmTitle = "ロールの変更";
        confirmMessage = `ロールを「${systemRoleLabel(newVal)}」に変更しますか？`;
        confirmAction = () => {
            if (userForm) userForm.systemRole = newVal;
        };
        confirmOnCancel = () => {
            systemRoleSelect = userForm?.systemRole ?? systemRoleSelect;
        };
        confirmOpen = true;
    }

    function openCreateUserModal() {
        const row = nextDepartmentRow([]);
        createUserForm = {
            name: "",
            email: "",
            password: "",
            departments: row ? [row] : [],
            teams: [],
        };
        createUserOpen = true;
    }

    async function submitCreateUser() {
        const departments = createUserForm.departments.map((row) => ({
            departmentUuid: row.departmentUuid,
            roleUuid: row.roleUuid,
        }));
        if (
            departments.length === 0 ||
            departments.some((row) => !row.departmentUuid || !row.roleUuid)
        ) {
            showToast("所属部署と役職を選択してください", "error");
            return;
        }
        const teams = createUserForm.teams.map((row) => ({
            teamUuid: row.teamUuid,
        }));
        if (teams.some((row) => !row.teamUuid)) {
            showToast("チームを選択してください", "error");
            return;
        }
        try {
            await api("POST", "/api/v1/management/users", {
                name: createUserForm.name,
                email: createUserForm.email,
                password: createUserForm.password,
                departments,
                teams,
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "作成に失敗しました"), "error");
            return;
        }
        createUserOpen = false;
        await Promise.all([refreshUserData(), loadOrgTree()]);
        showToast("ユーザを追加しました");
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

    async function saveUser() {
        if (!userForm) return;
        const departments = userForm.departments.map((row) => ({
            departmentUuid: row.departmentUuid,
            roleUuid: row.roleUuid,
        }));
        if (
            departments.length === 0 ||
            departments.some((row) => !row.departmentUuid || !row.roleUuid)
        ) {
            showToast("所属部署と役職を選択してください", "error");
            return;
        }
        const teams = userForm.teams.map((row) => ({
            teamUuid: row.teamUuid,
        }));
        if (teams.some((row) => !row.teamUuid)) {
            showToast("チームを選択してください", "error");
            return;
        }
        const body = {
            authority: userForm.authority,
            systemRole: userForm.systemRole,
            departments,
            teams,
            suspended: userForm.suspended,
        };
        try {
            await api("PUT", `/api/v1/management/users/${userForm.uuid}`, body);
        } catch (e) {
            showToast(apiErrorMessage(e, "保存に失敗しました"), "error");
            return;
        }
        userModalOpen = false;
        await Promise.all([refreshUserData(), loadOrgTree()]);
        showToast("ユーザ情報を保存しました");
    }

    async function deleteUserIcon() {
        if (!userForm) return;
        try {
            await api(
                "DELETE",
                `/api/v1/management/users/${userForm.uuid}/icon`,
            );
        } catch {
            showToast("アイコンの削除に失敗しました", "error");
            return;
        }
        await refreshUserData();
        showToast("アイコンを削除しました");
    }

    async function setSuspendedForUsers(uuids: string[], suspended: boolean) {
        try {
            await api("POST", "/api/v1/management/users/suspend", {
                uuids,
                suspended,
            });
        } catch {
            showToast(
                suspended ? "停止に失敗しました" : "停止解除に失敗しました",
                "error",
            );
            return false;
        }
        return true;
    }

    async function toggleSuspendInModal(unsuspend: boolean) {
        if (!userForm) return;
        const ok = await setSuspendedForUsers([userForm.uuid], !unsuspend);
        if (!ok) return;
        userForm.suspended = !unsuspend;
        await refreshUserData();
        showToast(
            unsuspend
                ? "アカウントの停止を解除しました"
                : "アカウントを停止しました",
        );
    }

    function askSuspend() {
        confirmDanger = true;
        confirmOnCancel = null;
        confirmTitle = "アカウント停止";
        confirmMessage = `選択した ${selectedUserUuids.length} 件のアカウントを停止しますか？`;
        confirmAction = async () => {
            const ok = await setSuspendedForUsers(selectedUserUuids, true);
            if (!ok) return;
            selectedUserUuids = [];
            await refreshUserData();
            showToast("アカウントを停止しました");
        };
        confirmOpen = true;
    }

    function askUnsuspend() {
        confirmDanger = false;
        confirmOnCancel = null;
        confirmTitle = "停止解除";
        confirmMessage = `選択した ${selectedUserUuids.length} 件のアカウントの停止を解除しますか？`;
        confirmAction = async () => {
            const ok = await setSuspendedForUsers(selectedUserUuids, false);
            if (!ok) return;
            selectedUserUuids = [];
            await refreshUserData();
            showToast("アカウントの停止を解除しました");
        };
        confirmOpen = true;
    }

    function openBulkAuthorityConfirm(value: string) {
        bulkConfirmKind = "authority";
        bulkConfirmValue = value;
        bulkConfirmMessage = `本当に${authorityLabel(value)}へ権限を変更しますか？`;
        bulkRoleAuthorityConfirmOpen = true;
    }

    function openBulkSystemRoleConfirm(value: string) {
        bulkConfirmKind = "systemRole";
        bulkConfirmValue = value;
        bulkConfirmMessage = `本当に${systemRoleLabel(value)}へロールを変更しますか？`;
        bulkRoleAuthorityConfirmOpen = true;
    }

    function closeBulkRoleAuthorityConfirm() {
        bulkRoleAuthorityConfirmOpen = false;
        bulkConfirmKind = null;
        bulkConfirmValue = "";
        bulkConfirmMessage = "";
    }

    async function submitBulkRoleAuthorityConfirm() {
        if (!bulkConfirmKind || selectedUserUuids.length === 0) return;
        const uuids = [...selectedUserUuids];
        const kind = bulkConfirmKind;
        const value = bulkConfirmValue;
        closeBulkRoleAuthorityConfirm();
        try {
            if (kind === "authority") {
                await api("POST", "/api/v1/management/users/authority", {
                    uuids,
                    authority: value,
                });
            } else {
                await api("POST", "/api/v1/management/users/system-role", {
                    uuids,
                    systemRole: value,
                });
            }
        } catch {
            showToast(
                kind === "authority"
                    ? "権限の更新に失敗しました"
                    : "ロールの更新に失敗しました",
                "error",
            );
            return;
        }
        selectedUserUuids = [];
        await refreshUserData();
        showToast(
            kind === "authority"
                ? "権限を更新しました"
                : "ロールを更新しました",
        );
    }

    function userDepartmentRows(u: ManagementUser): DeptAssignment[] {
        if (u.departments && u.departments.length) {
            return u.departments.map((d) => ({
                departmentUuid: d.departmentUuid,
                roleUuid: d.roleUuid,
            }));
        }
        if (u.departmentUuid && u.roleUuid) {
            return [
                {
                    departmentUuid: u.departmentUuid,
                    roleUuid: u.roleUuid,
                },
            ];
        }
        return [];
    }

    type BulkDeptAffiliationPayload = {
        departments: DeptAssignment[];
        teams: TeamAssignment[];
    };

    function firstRoleUuidFromUser(u: ManagementUser): string {
        const rows = userDepartmentRows(u);
        for (let i = 0; i < rows.length; i++) {
            if (rows[i].roleUuid) return rows[i].roleUuid;
        }
        return "";
    }

    function userTeamsPayload(u: ManagementUser): TeamAssignment[] {
        return (u.teams || []).map((t) => ({ teamUuid: t.teamUuid }));
    }

    function buildDeptTransferUpdate(
        u: ManagementUser,
        fromUuid: string,
        toUuid: string,
    ): BulkDeptAffiliationPayload | null {
        const rows = userDepartmentRows(u);
        const fromRow = rows.find((r) => r.departmentUuid === fromUuid);
        if (!fromRow?.roleUuid) return null;

        const nextDepts = rows.filter((r) => r.departmentUuid !== fromUuid);
        if (!rows.some((r) => r.departmentUuid === toUuid)) {
            nextDepts.push({
                departmentUuid: toUuid,
                roleUuid: fromRow.roleUuid,
            });
        }

        const teams = (u.teams || [])
            .filter((t) => {
                const meta = options.teams.find(
                    (opt) => opt.uuid === t.teamUuid,
                );
                if (!meta) return true;
                return meta.departmentUuid !== fromUuid;
            })
            .map((t) => ({ teamUuid: t.teamUuid }));

        return { departments: nextDepts, teams };
    }

    function buildDeptTransferAddOnly(
        u: ManagementUser,
        toUuid: string,
    ): BulkDeptAffiliationPayload | null {
        const rows = userDepartmentRows(u);
        if (rows.some((r) => r.departmentUuid === toUuid)) return null;
        const roleUuid = firstRoleUuidFromUser(u);
        if (!roleUuid) return null;
        return {
            departments: [...rows, { departmentUuid: toUuid, roleUuid }],
            teams: userTeamsPayload(u),
        };
    }

    function buildDeptAddUpdate(
        u: ManagementUser,
        deptUuid: string,
    ): BulkDeptAffiliationPayload | null {
        const rows = userDepartmentRows(u);
        if (rows.some((r) => r.departmentUuid === deptUuid)) return null;
        const roleUuid = firstRoleUuidFromUser(u);
        if (!roleUuid) return null;
        return {
            departments: [...rows, { departmentUuid: deptUuid, roleUuid }],
            teams: userTeamsPayload(u),
        };
    }

    function buildDeptExcludeUpdate(
        u: ManagementUser,
        deptUuid: string,
    ): BulkDeptAffiliationPayload | null {
        const rows = userDepartmentRows(u);
        if (!rows.some((r) => r.departmentUuid === deptUuid)) return null;
        const nextDepts = rows.filter((r) => r.departmentUuid !== deptUuid);
        const teams = (u.teams || [])
            .filter((t) => {
                const meta = options.teams.find(
                    (opt) => opt.uuid === t.teamUuid,
                );
                if (!meta) return true;
                return meta.departmentUuid !== deptUuid;
            })
            .map((t) => ({ teamUuid: t.teamUuid }));
        return { departments: nextDepts, teams };
    }

    function setBulkDeptMode(mode: BulkDeptMode) {
        bulkDeptMode = mode;
        bulkDeptFromUuid = "";
        bulkDeptToUuid = "";
    }

    function openBulkDeptTransferModal() {
        bulkDeptMode = "transfer";
        bulkDeptFromUuid = "";
        bulkDeptToUuid = "";
        bulkDeptTransferOpen = true;
    }

    function bulkDeptNeedsRoleForAdd(u: ManagementUser, deptUuid: string) {
        const rows = userDepartmentRows(u);
        return !rows.some((r) => r.departmentUuid === deptUuid);
    }

    function buildBulkDeptPayloadForUser(
        u: ManagementUser,
        mode: BulkDeptMode,
        fromUuid: string,
        toUuid: string,
    ): BulkDeptAffiliationPayload | null {
        if (mode === "transfer") {
            const inFrom = userDepartmentRows(u).some(
                (r) => r.departmentUuid === fromUuid,
            );
            return inFrom
                ? buildDeptTransferUpdate(u, fromUuid, toUuid)
                : buildDeptTransferAddOnly(u, toUuid);
        }
        if (mode === "add") {
            return buildDeptAddUpdate(u, toUuid);
        }
        return buildDeptExcludeUpdate(u, fromUuid);
    }

    function validateBulkDeptBeforeSubmit(
        mode: BulkDeptMode,
        fromUuid: string,
        toUuid: string,
    ): string | null {
        if (mode === "transfer") {
            if (!fromUuid || !toUuid || fromUuid === toUuid) {
                return "異動元と異動先を選択してください";
            }
            for (const u of selectedUsers) {
                const inFrom = userDepartmentRows(u).some(
                    (r) => r.departmentUuid === fromUuid,
                );
                if (
                    !inFrom &&
                    bulkDeptNeedsRoleForAdd(u, toUuid) &&
                    !firstRoleUuidFromUser(u)
                ) {
                    return "役職を取得できないユーザが含まれています";
                }
            }
            return null;
        }
        if (mode === "add") {
            if (!toUuid) return "追加先の部署を選択してください";
            for (const u of selectedUsers) {
                if (
                    bulkDeptNeedsRoleForAdd(u, toUuid) &&
                    !firstRoleUuidFromUser(u)
                ) {
                    return "役職を取得できないユーザが含まれています";
                }
            }
            return null;
        }
        if (!fromUuid) return "除外する部署を選択してください";
        for (const u of selectedUsers) {
            const rows = userDepartmentRows(u);
            if (
                rows.some((r) => r.departmentUuid === fromUuid) &&
                rows.length === 1
            ) {
                return "所属部署をすべて外せるユーザが含まれています";
            }
        }
        return null;
    }

    function collectBulkDeptUpdates(
        mode: BulkDeptMode,
        fromUuid: string,
        toUuid: string,
    ): { u: ManagementUser; payload: BulkDeptAffiliationPayload }[] {
        const out: {
            u: ManagementUser;
            payload: BulkDeptAffiliationPayload;
        }[] = [];
        for (const u of selectedUsers) {
            const payload = buildBulkDeptPayloadForUser(
                u,
                mode,
                fromUuid,
                toUuid,
            );
            if (payload) out.push({ u, payload });
        }
        return out;
    }

    function payloadHasInvalidDepartments(
        items: { payload: BulkDeptAffiliationPayload }[],
    ): boolean {
        return items.some(
            ({ payload }) =>
                payload.departments.length === 0 ||
                payload.departments.some(
                    (d) => !d.departmentUuid || !d.roleUuid,
                ),
        );
    }

    async function submitBulkDeptTransfer() {
        const mode = bulkDeptMode;
        const fromUuid = bulkDeptFromUuid.trim();
        const toUuid = bulkDeptToUuid.trim();
        const validationError = validateBulkDeptBeforeSubmit(
            mode,
            fromUuid,
            toUuid,
        );
        if (validationError) {
            showToast(validationError, "error");
            return;
        }

        const toUpdate = collectBulkDeptUpdates(mode, fromUuid, toUuid);
        if (toUpdate.length === 0) {
            showToast("変更が必要なユーザがいません", "error");
            return;
        }
        if (payloadHasInvalidDepartments(toUpdate)) {
            showToast("役職を取得できないユーザが含まれています", "error");
            return;
        }

        for (const { u, payload } of toUpdate) {
            try {
                await api("PUT", `/api/v1/management/users/${u.uuid}`, {
                    authority: u.authority,
                    systemRole: u.systemRole,
                    departments: payload.departments,
                    teams: payload.teams,
                });
            } catch (e) {
                showToast(
                    apiErrorMessage(e, "所属部署の変更に失敗しました"),
                    "error",
                );
                await Promise.all([refreshUserData(), loadOrgTree()]);
                return;
            }
        }

        bulkDeptTransferOpen = false;
        selectedUserUuids = [];
        await Promise.all([refreshUserData(), loadOrgTree()]);
        showToast("所属部署を変更しました");
    }

    async function openOrgModal(n: OrgTreeNode) {
        orgEditMode = false;
        orgChildSearch = "";
        orgTeamSearch = "";
        orgMemberSearch = "";
        orgManagerSearch = "";
        const url =
            n.kind === "team"
                ? `/api/v1/management/teams/${n.uuid}`
                : `/api/v1/management/departments/${n.uuid}`;
        let detail: OrgDetail;
        try {
            detail = await api<OrgDetail>("GET", url);
        } catch {
            showToast("詳細の取得に失敗しました", "error");
            return;
        }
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

    function openCreateRoleModal() {
        createRoleForm = { name: "" };
        createRoleOpen = true;
    }

    async function saveCreateRole() {
        try {
            await api("POST", "/api/v1/management/roles", createRoleForm);
        } catch (e) {
            showToast(apiErrorMessage(e, "役職の登録に失敗しました"), "error");
            return;
        }
        createRoleOpen = false;
        await Promise.all([loadRoles(), loadOptions()]);
        showToast("役職を登録しました");
    }

    function openEditRoleModal(role: RoleItem) {
        editRoleForm = { uuid: role.uuid, name: role.name };
        editRoleOpen = true;
    }

    async function saveEditRole() {
        try {
            await api("PUT", `/api/v1/management/roles/${editRoleForm.uuid}`, {
                name: editRoleForm.name,
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "役職の更新に失敗しました"), "error");
            return;
        }
        editRoleOpen = false;
        await Promise.all([loadRoles(), loadOptions()]);
        showToast("役職を更新しました");
    }

    function askDeleteRole(role: RoleItem) {
        confirmDanger = true;
        confirmOnCancel = null;
        confirmTitle = "削除の確認";
        confirmMessage = `役職「${role.name}」を削除しますか？`;
        confirmAction = async () => {
            try {
                await api("DELETE", `/api/v1/management/roles/${role.uuid}`);
            } catch (e) {
                showToast(apiErrorMessage(e, "削除に失敗しました"), "error");
                return;
            }
            await Promise.all([loadRoles(), loadOptions()]);
            showToast("役職を削除しました");
        };
        confirmOpen = true;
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
        await Promise.all([loadOrgTree(), refreshUserData()]);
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

    async function saveRemind() {
        syncRemindFlagsFromWeekdaySelection(remindWeekdaySelectedUuids);
        try {
            await api("PUT", "/api/v1/management/settings/remind", remind);
        } catch {
            showToast("保存に失敗しました", "error");
            return;
        }
        showToast("通知設定を保存しました");
    }

    async function saveLineWorksMessages() {
        const payload = lineWorksMessages.map((row) => ({
            uuid: row.uuid,
            content: row.content,
        }));
        try {
            await api(
                "PUT",
                "/api/v1/management/settings/line-works-messages",
                {
                    messages: payload,
                },
            );
        } catch (e) {
            showToast(apiErrorMessage(e, "保存に失敗しました"), "error");
            return;
        }
        showToast("通知文を保存しました");
        await loadLineWorksMessages();
    }

    function switchTab(name: "users" | "departments" | "roles" | "remind") {
        tab = name;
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
        if (bulkRoleAuthorityConfirmOpen) {
            closeBulkRoleAuthorityConfirm();
            return;
        }
        if (confirmOpen) {
            cancelConfirm();
            return;
        }
        userModalOpen = false;
        orgModalOpen = false;
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (e.key === "Escape") closeModals();
    }

    onMount(async () => {
        await Promise.all([
            loadAllUsers(),
            loadOptions(),
            loadOrgTree(),
            loadRoles(),
            loadRemind(),
            loadLineWorksMessages(),
        ]);
        expandAllDept();
        userFilterSignatureMounted = userFilterSignature;
        await reloadUsersFromPageOne();
    });
</script>

<svelte:window onkeydown={onWindowKeydown} />

<svelte:head><title>管理 - Growlink</title></svelte:head>

<h1 class="font-display text-2xl font-semibold">管理</h1>
<p class="mt-1 text-sm text-base-content/60">
    ユーザ・組織・通知・役職名の設定を行います
</p>

<div role="tablist" class="tabs tabs-bordered mt-6 max-w-3xl">
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={tab === "users"}
        onclick={() => switchTab("users")}>
        <Users class="h-4 w-4" />ユーザ一覧
    </button>
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={tab === "departments"}
        onclick={() => switchTab("departments")}>
        <Building2 class="h-4 w-4" />組織一覧
    </button>
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={tab === "roles"}
        onclick={() => switchTab("roles")}>
        <Briefcase class="h-4 w-4" />役職
    </button>
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={tab === "remind"}
        onclick={() => switchTab("remind")}>
        <Bell class="h-4 w-4" />通知
    </button>
</div>

{#if tab === "users"}
    <div class="mt-4">
        <div
            class="flex flex-col sm:flex-row sm:items-end gap-3 mb-3 justify-between">
            <div class="flex flex-1 flex-col sm:flex-row gap-3 max-w-4xl">
                <div class="form-control flex-1 min-w-0">
                    <div class="label py-0 pb-1">
                        <span class="label-text text-xs">
                            氏名・メールアドレス検索
                        </span>
                    </div>
                    <label
                        class="input input-bordered flex items-center gap-2 min-w-0">
                        <Search class="h-4 w-4 opacity-50 shrink-0" />
                        <input
                            type="search"
                            class="grow placeholder-current min-w-0"
                            placeholder="氏名・アドレスで検索"
                            bind:value={nameOrMailSearch} />
                    </label>
                </div>
                <div class="form-control w-full sm:w-52 shrink-0">
                    <div class="label py-0 pb-1">
                        <span class="label-text text-xs">部署</span>
                    </div>
                    <MultiCheckSelect
                        pickRootId="management-user-dept"
                        items={options.departments}
                        bind:selectedUuids={userDeptFilter}
                        labelOf={(d) => d.name}
                        placeholder="すべての部署" />
                </div>
                <div class="form-control w-full sm:w-40 shrink-0">
                    <div class="label py-0 pb-1">
                        <span class="label-text text-xs">アカウント状態</span>
                    </div>
                    <select
                        class="select select-bordered w-full"
                        bind:value={userAccountStatus}
                        aria-label="アカウント状態">
                        {#each USER_ACCOUNT_STATUS_OPTIONS as opt (opt.value)}
                            <option value={opt.value}>{opt.label}</option>
                        {/each}
                    </select>
                </div>
            </div>
            <div class="flex justify-end gap-3 items-center">
                {#if selectedUserUuids.length > 0}
                    <span class="text-sm text-base-content/60" transition:fade>
                        {selectedUserUuids.length} 件選択中
                    </span>
                {/if}
                <div class="dropdown dropdown-end">
                    <button
                        type="button"
                        tabindex="0"
                        class="btn btn-outline btn-sm gap-1 shrink-0">
                        操作
                        <ChevronDown class="h-4 w-4 opacity-60" />
                    </button>
                    <ul
                        role="menu"
                        tabindex="0"
                        class="menu dropdown-content z-50 mt-2 w-52 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg">
                        <li>
                            <button
                                type="button"
                                disabled={!canBulkChangeDept}
                                onclick={openBulkDeptTransferModal}>
                                部署変更
                            </button>
                        </li>
                        <li>
                            <details class:opacity-50={!canBulkChangeDept}>
                                <summary
                                    class:pointer-events-none={!canBulkChangeDept}>
                                    権限更新
                                </summary>
                                <ul>
                                    {#each AUTHORITY_OPTIONS as opt (opt.value)}
                                        <li>
                                            <button
                                                type="button"
                                                disabled={!canBulkChangeDept}
                                                onclick={() =>
                                                    openBulkAuthorityConfirm(
                                                        opt.value,
                                                    )}>
                                                {opt.label}
                                            </button>
                                        </li>
                                    {/each}
                                </ul>
                            </details>
                        </li>
                        <li>
                            <details class:opacity-50={!canBulkChangeDept}>
                                <summary
                                    class:pointer-events-none={!canBulkChangeDept}>
                                    ロール更新
                                </summary>
                                <ul>
                                    {#each SYSTEM_ROLE_OPTIONS as opt (opt.value)}
                                        <li>
                                            <button
                                                type="button"
                                                disabled={!canBulkChangeDept}
                                                onclick={() =>
                                                    openBulkSystemRoleConfirm(
                                                        opt.value,
                                                    )}>
                                                {opt.label}
                                            </button>
                                        </li>
                                    {/each}
                                </ul>
                            </details>
                        </li>
                        <li>
                            <button
                                type="button"
                                class="text-error"
                                disabled={!canSuspendSelected}
                                onclick={askSuspend}>
                                アカウント停止
                            </button>
                        </li>
                        <li>
                            <button
                                type="button"
                                disabled={!canUnsuspendSelected}
                                onclick={askUnsuspend}>
                                停止解除
                            </button>
                        </li>
                    </ul>
                </div>
                <button
                    type="button"
                    class="btn btn-primary btn-sm shrink-0"
                    onclick={openCreateUserModal}>
                    ユーザを追加
                </button>
            </div>
        </div>
        <div
            class="overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm">
            {#if userListLoading && displayedUsers.length === 0}
                <div class="p-6 space-y-3">
                    {#each Array(5) as _, i (i)}
                        <div class="skeleton h-10 w-full rounded-xl"></div>
                    {/each}
                </div>
            {:else if userListTotal === 0}
                <div class="p-12 text-center text-base-content/50 text-sm">
                    該当するユーザがいません
                </div>
            {:else}
                <table class="table">
                    <thead>
                        <tr class="text-base-content/70">
                            <th class="w-10">
                                <input
                                    type="checkbox"
                                    class="checkbox checkbox-sm"
                                    checked={allUsersSelected}
                                    onchange={(e) =>
                                        toggleAllUsers(
                                            (
                                                e.currentTarget as HTMLInputElement
                                            ).checked,
                                        )} />
                            </th>
                            <th>部署</th>
                            <th>チーム</th>
                            <th>ユーザ</th>
                            <th>権限</th>
                            <th>ロール</th>
                            <th>状態</th><th class="w-8"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each displayedUsers as u (u.uuid)}
                            {@const deptNames = departmentLabels(u)}
                            {@const teamNames = teamLabels(u)}
                            <tr
                                class="hover:bg-base-200/50 cursor-pointer"
                                onclick={() => openUserModal(u)}>
                                <!-- svelte-ignore a11y_no_static_element_interactions -->
                                <td onclick={(e) => e.stopPropagation()}>
                                    <input
                                        type="checkbox"
                                        class="checkbox checkbox-sm"
                                        value={u.uuid}
                                        bind:group={selectedUserUuids} />
                                </td>
                                <td>
                                    <span title={deptNames.join("、")}>
                                        {deptNames[0] || ""}
                                        {#if deptNames.length > 1}
                                            <span class="text-base-content/50">
                                                +{deptNames.length - 1}
                                            </span>
                                        {/if}
                                    </span>
                                </td>
                                <td>
                                    <span title={teamNames.join("、")}>
                                        {teamNames[0] || ""}
                                        {#if teamNames.length > 1}
                                            <span class="text-base-content/50">
                                                +{teamNames.length - 1}
                                            </span>
                                        {/if}
                                    </span>
                                </td>
                                <td>
                                    <div class="flex items-center gap-3">
                                        {#if userAvatar(u)}
                                            <img
                                                src={userAvatar(u)!}
                                                alt=""
                                                class="h-9 w-9 rounded-full object-cover border border-base-300" />
                                        {:else}
                                            <span
                                                class="grid h-9 w-9 place-items-center rounded-full bg-primary text-sm font-semibold text-primary-content">
                                                {userInitial(u)}
                                            </span>
                                        {/if}
                                        <div>
                                            <div class="font-medium">
                                                {u.name}
                                            </div>
                                            <div
                                                class="text-xs text-base-content/50">
                                                {u.email}
                                            </div>
                                        </div>
                                    </div>
                                </td>
                                <td>
                                    <span class="badge badge-outline badge-sm">
                                        {authorityLabel(u.authority)}
                                    </span>
                                </td>
                                <td>
                                    <span class="badge badge-ghost badge-sm">
                                        {systemRoleLabel(u.systemRole)}
                                    </span>
                                </td>
                                <td>
                                    <span
                                        class="badge badge-sm"
                                        class:badge-error={u.suspended}
                                        class:badge-success={!u.suspended}>
                                        {u.suspended ? "停止" : "有効"}
                                    </span>
                                </td>
                                <td>
                                    <ChevronRight class="h-4 w-4 opacity-40" />
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {/if}
        </div>
        {#if userListTotal > 0}
            <div
                class="mt-4 flex flex-wrap items-center justify-center gap-2 text-sm">
                <button
                    type="button"
                    class="btn btn-sm btn-ghost"
                    disabled={currentUserPage <= 1}
                    onclick={() => goToUserPage(currentUserPage - 1)}>
                    前へ
                </button>
                {#each userPagerPages.entries() as [idx, p] (typeof p === "number" ? p : `e-${p}-${idx}`)}
                    {#if p === "ellipsis"}
                        <span class="px-1 w-8 text-base-content/50">…</span>
                    {:else}
                        <button
                            type="button"
                            class="btn btn-sm {p === currentUserPage
                                ? 'btn-primary'
                                : 'btn-ghost'}"
                            onclick={() => goToUserPage(p)}>
                            {p}
                        </button>
                    {/if}
                {/each}
                <button
                    type="button"
                    class="btn btn-sm btn-ghost"
                    disabled={currentUserPage >= userLastPage}
                    onclick={() => goToUserPage(currentUserPage + 1)}>
                    次へ
                </button>
                <span class="ml-2 text-base-content/60">
                    全 {userListTotal} 件
                </span>
            </div>
        {/if}
    </div>
{/if}

{#if tab === "departments"}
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
{/if}

{#if tab === "roles"}
    <div class="mt-6 max-w-7xl">
        <div class="flex justify-end mb-4">
            <button
                type="button"
                class="btn btn-primary btn-sm"
                onclick={openCreateRoleModal}>
                役職を追加
            </button>
        </div>
        <div
            class="overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm">
            {#if rolesLoading}
                <div class="p-6 space-y-3">
                    {#each Array(3) as _, i (i)}
                        <div class="skeleton h-10 w-full rounded-xl"></div>
                    {/each}
                </div>
            {:else if roles.length === 0}
                <div class="p-12 text-center text-base-content/50 text-sm">
                    役職が登録されていません
                </div>
            {:else}
                <table class="table">
                    <thead>
                        <tr class="text-base-content/70">
                            <th>役職名</th>
                            <th class="w-40 text-right">操作</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each roles as role (`role-${role.uuid}`)}
                            <tr>
                                <td class="font-medium">{role.name}</td>
                                <td class="text-right">
                                    <div class="flex justify-end gap-2">
                                        <button
                                            type="button"
                                            class="btn btn-ghost btn-sm"
                                            onclick={() =>
                                                openEditRoleModal(role)}>
                                            名称変更
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-ghost btn-sm text-error"
                                            onclick={() => askDeleteRole(role)}
                                            aria-label="削除">
                                            <Trash2 class="h-4 w-4" />
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {/if}
        </div>
    </div>
{/if}

{#if tab === "remind"}
    <div
        class="mt-6"
        class:max-w-3xl={remindSection === "send"}
        class:max-w-6xl={remindSection === "messages"}>
        <div role="tablist" class="tabs tabs-bordered mb-4 max-w-3xl">
            <button
                type="button"
                role="tab"
                class="tab"
                class:tab-active={remindSection === "send"}
                onclick={() => (remindSection = "send")}>
                送信設定
            </button>
            <button
                type="button"
                role="tab"
                class="tab"
                class:tab-active={remindSection === "messages"}
                onclick={() => (remindSection = "messages")}>
                通知文
            </button>
        </div>

        {#if remindSection === "send"}
            <div
                class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm space-y-5">
                <div class="flex gap-4">
                    <label class="form-control w-full">
                        <span class="label-text text-xs mb-1">送信開始週</span>
                        <select
                            class="select select-bordered w-full"
                            bind:value={remind.notifyStartWeek}
                            aria-label="リマインド通知の開始週">
                            {#each [1, 2, 3, 4, 5] as n (n)}
                                <option value={n}>第{n}週から</option>
                            {/each}
                        </select>
                    </label>
                    <div class="form-control w-full">
                        <span class="label-text text-xs mb-1">
                            送信曜日 ※祝日の場合は翌日に送信されます
                        </span>
                        <MultiCheckSelect
                            pickRootId="management-remind-weekday"
                            items={REMIND_WEEKDAY_ITEMS}
                            bind:selectedUuids={remindWeekdaySelectedUuids}
                            labelOf={(item) => item.label}
                            placeholder="通知を送信する曜日を選択"
                            summaryLabelJoinedItems={true}
                            inputClass="input input-bordered w-full text-left font-normal placeholder-current" />
                    </div>
                </div>
                <label class="form-control">
                    <span class="label-text font-medium">送信時刻</span>
                    <input
                        type="time"
                        class="input input-bordered"
                        bind:value={remind.notifyTime} />
                </label>
                <div class="flex justify-end pt-2">
                    <button
                        type="button"
                        class="btn btn-primary"
                        onclick={saveRemind}>
                        保存
                    </button>
                </div>
            </div>
        {:else}
            <div class="grid items-start gap-4 lg:grid-cols-5">
                <div
                    class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm lg:col-span-3">
                    <div
                        role="tablist"
                        class="tabs tabs-boxed bg-base-200/60 mb-4">
                        {#each lineWorksMessages as m (m.uuid)}
                            <button
                                type="button"
                                role="tab"
                                class="tab"
                                class:tab-active={lineWorksMessageTab ===
                                    m.uuid}
                                disabled={lineworksNotifyMessageIsInvalid}
                                onclick={() => (lineWorksMessageTab = m.uuid)}>
                                {m.title}
                            </button>
                        {/each}
                    </div>
                    <p
                        class="text-sm text-base-content/60 whitespace-pre-wrap break-all mb-4">
                        {lineworksNotifyMessage}
                    </p>
                    <div class="space-y-3">
                        <div class="flex flex-wrap items-center gap-2">
                            <span
                                class="text-sm font-medium text-base-content/70">
                                挿入
                            </span>
                            {#each LINE_WORKS_PLACEHOLDERS as ph (ph.token)}
                                <button
                                    type="button"
                                    class="btn btn-outline btn-xs"
                                    onclick={() =>
                                        insertLineWorksPlaceholder(ph.token)}>
                                    {ph.label}
                                </button>
                            {/each}
                        </div>
                        <div class="flex flex-wrap items-center gap-2">
                            <span
                                class="text-sm font-medium text-base-content/70">
                                制御
                            </span>
                            {#each LINE_WORKS_CTRL_PLACEHOLDERS as ph (ph.token)}
                                <button
                                    type="button"
                                    class="btn btn-outline btn-xs tooltip"
                                    data-tip={ph.tip}
                                    disabled={!selectedLineWorksMessage?.allowsCtrl}
                                    onclick={() =>
                                        insertLineWorksCtrlPlaceholder(
                                            ph.token,
                                            ph.backCnt,
                                        )}>
                                    {ph.label}
                                </button>
                            {/each}
                        </div>
                        <label class="form-control">
                            <span class="label-text font-medium">本文</span>
                            <textarea
                                class="textarea textarea-bordered min-h-[10rem] font-mono text-sm leading-relaxed"
                                value={lineWorksMessageContent(
                                    lineWorksMessageTab,
                                )}
                                oninput={(e) =>
                                    updateLineWorksMessageContent(
                                        lineWorksMessageTab,
                                        (e.currentTarget as HTMLTextAreaElement)
                                            .value,
                                    )}
                                bind:this={lineWorksMessageBodyEl}></textarea>
                        </label>
                    </div>
                    <div class="flex justify-between gap-3 pt-4">
                        <div class="items-center">
                            {#if lineworksNotifyMessageIsInvalid}
                                <p class="text-sm text-error" transition:fade>
                                    制御タグが閉じられていないか、入れ子になっています。修正するまでタブの移動と保存はできません。
                                </p>
                            {/if}
                        </div>
                        <div class="flex shrink-0 gap-2">
                            <button
                                type="button"
                                class="btn"
                                disabled={lineworksNotifyMessageIsInvalid}
                                onclick={refreshLineWorksPreview}>
                                プレビュー
                            </button>
                            <button
                                type="button"
                                class="btn btn-primary"
                                disabled={lineworksNotifyMessageIsInvalid}
                                onclick={saveLineWorksMessages}>
                                保存
                            </button>
                        </div>
                    </div>
                </div>
                <div
                    class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm h-full lg:col-span-2">
                    <div class="join">
                        <button
                            type="button"
                            class="btn btn-xs join-item"
                            class:btn-active={lineWorksPreviewAudience ===
                                "mentor"}
                            onclick={() =>
                                (lineWorksPreviewAudience = "mentor")}
                            disabled={!selectedLineWorksMessage?.allowsCtrl}>
                            メンター向け
                        </button>
                        <button
                            type="button"
                            class="btn btn-xs join-item"
                            class:btn-active={lineWorksPreviewAudience ===
                                "mentee"}
                            onclick={() =>
                                (lineWorksPreviewAudience = "mentee")}
                            disabled={!selectedLineWorksMessage?.allowsCtrl}>
                            メンティー向け
                        </button>
                    </div>
                    {#if lineWorksPreviewCutFailed && !lineworksNotifyMessageIsInvalid}
                        <p class="mt-4 text-sm text-error">
                            この向きは送信時に制御タグの置換に失敗します
                        </p>
                    {:else if !lineworksNotifyMessageIsInvalid && lineWorksPreviewText.trim() !== ""}
                        {#key lineWorksPreviewText}
                            <div class="chat chat-start mt-4">
                                <div class="chat-header">
                                    growlink
                                    <time class="text-xs opacity-50">
                                        {new Intl.DateTimeFormat("sv-SE", {
                                            timeZone: "Asia/Tokyo",
                                            year: "numeric",
                                            month: "2-digit",
                                            day: "2-digit",
                                            hour: "2-digit",
                                            minute: "2-digit",
                                        }).format(new Date())}
                                    </time>
                                </div>
                                <div class="chat-image avatar self-start">
                                    <div class="w-10 rounded-full">
                                        <Logo class="h-10 w-10 rounded-full" />
                                    </div>
                                </div>
                                <div
                                    class="chat-bubble chat-bubble-info whitespace-pre-wrap break-all">
                                    <span in:typewriter={{ speed: 10 }}>
                                        {lineWorksPreviewText}
                                    </span>
                                </div>
                            </div>
                        {/key}
                    {/if}
                </div>
            </div>
        {/if}
    </div>
{/if}

<dialog class="modal backdrop-blur-sm" class:modal-open={userModalOpen}>
    <div
        class="modal-box flex min-h-[50vh] max-h-[85vh] max-w-3xl flex-col overflow-hidden! p-0">
        <div
            class="flex justify-between items-start gap-2 p-6 pb-2 border-b border-base-200 shrink-0">
            <div>
                <h3 class="font-bold text-lg">{userForm?.name}</h3>
                <p class="text-sm text-base-content/60 mt-0.5">権限・所属</p>
            </div>
        </div>
        {#if userForm}
            <div
                class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-5 flex justify-around gap-2">
                <div class="flex flex-col w-1/3 items-around gap-2 h-full">
                    <div class="flex justify-center w-full">
                        <Icon
                            url={userAvatarByUri(userForm.imageUri)}
                            text={userForm.name}
                            height="200px"
                            width="200px"
                            alt={userForm.name}></Icon>
                    </div>
                    <div class="pt-4 flex flex-wrap gap-2 justify-around">
                        <button
                            type="button"
                            class="btn btn-ghost btn-sm text-error hover:bg-error/10"
                            onclick={deleteUserIcon}>
                            <Trash2 class="h-4 w-4" />
                            アイコンを削除
                        </button>
                        {#if !userForm.suspended}
                            <button
                                type="button"
                                class="btn btn-warning btn-sm"
                                onclick={() => toggleSuspendInModal(false)}>
                                アカウント停止
                            </button>
                        {/if}
                        {#if userForm.suspended}
                            <button
                                type="button"
                                class="btn btn-success btn-sm"
                                onclick={() => toggleSuspendInModal(true)}>
                                停止解除
                            </button>
                        {/if}
                    </div>
                </div>
                <div class="flex flex-col w-2/3">
                    <div class="grid sm:grid-cols-2 gap-4">
                        <label class="form-control">
                            <span class="label-text font-medium">権限</span>
                            <select
                                class="select select-bordered select-sm mt-1"
                                bind:value={authoritySelect}
                                onchange={onAuthoritySelectChange}>
                                {#each AUTHORITY_OPTIONS as opt (opt.value)}
                                    <option value={opt.value}>
                                        {opt.label}
                                    </option>
                                {/each}
                            </select>
                        </label>
                        <label class="form-control">
                            <span class="label-text font-medium">ロール</span>
                            <select
                                class="select select-bordered select-sm mt-1"
                                bind:value={systemRoleSelect}
                                onchange={onSystemRoleSelectChange}>
                                {#each SYSTEM_ROLE_OPTIONS as opt (opt.value)}
                                    <option value={opt.value}>
                                        {opt.label}
                                    </option>
                                {/each}
                            </select>
                        </label>
                    </div>
                    <div class="flex flex-col mt-4 gap-1">
                        <div class="flex items-center justify-between mt-1">
                            <span class="label-text font-medium">所属部署</span>
                            <button
                                type="button"
                                class="btn btn-outline btn-xs"
                                onclick={addUserDepartmentRow}>
                                行を追加
                            </button>
                        </div>
                        {#each userForm.departments as row, i (`user-dept-${i}`)}
                            <div class="flex items-center gap-1">
                                <select
                                    class="select select-bordered select-sm flex-1"
                                    value={row.departmentUuid}
                                    onchange={(e) =>
                                        setUserDepartmentUuid(
                                            i,
                                            (
                                                e.currentTarget as HTMLSelectElement
                                            ).value,
                                        )}>
                                    <option value="">部署を選択</option>
                                    {#each departmentChoices(userForm.departments, i) as d (`user-dept-opt-${i}-${d.uuid}`)}
                                        <option value={d.uuid}>{d.name}</option>
                                    {/each}
                                </select>
                                <select
                                    class="select select-bordered select-sm flex-1"
                                    value={row.roleUuid}
                                    onchange={(e) =>
                                        setUserDepartmentRole(
                                            i,
                                            (
                                                e.currentTarget as HTMLSelectElement
                                            ).value,
                                        )}>
                                    <option value="">役職を選択</option>
                                    {#each options.roles as r (`user-role-opt-${i}-${r.uuid}`)}
                                        <option value={r.uuid}>{r.name}</option>
                                    {/each}
                                </select>
                                <button
                                    type="button"
                                    class="btn btn-ghost btn-sm"
                                    onclick={() => removeUserDepartmentRow(i)}>
                                    削除
                                </button>
                            </div>
                        {/each}
                    </div>
                    {#if departmentsHaveTeams(userForm.departments)}
                        <div class="flex flex-col gap-1 mt-4">
                            <div
                                class="flex items-center justify-between gap-2">
                                <span class="label-text font-medium">
                                    所属チーム
                                </span>
                                <button
                                    type="button"
                                    class="btn btn-outline btn-xs"
                                    onclick={addUserTeamRow}>
                                    行を追加
                                </button>
                            </div>
                            {#each userForm.teams as row, i (`user-team-${i}`)}
                                <div class="flex items-center gap-2">
                                    <select
                                        class="select select-bordered select-sm flex-1"
                                        bind:value={row.teamUuid}>
                                        <option value={0} selected>
                                            チームを選択
                                        </option>
                                        {#each teamChoices(userForm.departments, userForm.teams, i) as t (`user-team-opt-${i}-${t.uuid}`)}
                                            <option value={t.uuid}>
                                                {`${t.departmentName} ${t.name}`}
                                            </option>
                                        {/each}
                                    </select>
                                    <button
                                        type="button"
                                        class="btn btn-ghost btn-sm"
                                        onclick={() => removeUserTeamRow(i)}>
                                        削除
                                    </button>
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>
        {/if}
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (userModalOpen = false)}>
                閉じる
            </button>
            <button type="button" class="btn btn-primary" onclick={saveUser}>
                保存
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (userModalOpen = false)}>
            close
        </button>
    </form>
</dialog>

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
                    <div
                        class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm">
                        <span class="text-base-content/60">責任者</span>
                        <span class="ml-2 font-medium">
                            {orgDetail.headUserUuid
                                ? userName(orgDetail.headUserUuid)
                                : "未設定"}
                        </span>
                    </div>
                    <div
                        class="rounded-xl border border-base-300 bg-base-200/30 px-3 py-2 text-sm">
                        <span class="text-base-content/60">管理職</span>
                        <span class="ml-2 font-medium">
                            {managerNames(orgDetail.managerUserUuids)}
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

<dialog class="modal backdrop-blur-sm" class:modal-open={bulkDeptTransferOpen}>
    <div
        class="modal-box flex min-h-[40vh] max-h-[85vh] max-w-lg flex-col overflow-hidden! p-0">
        <div class="p-6 pb-2 border-b border-base-200 shrink-0">
            <h3 class="font-bold text-lg">部署変更</h3>
            <p class="text-sm text-base-content/60 mt-0.5">
                {#if bulkDeptMode === "transfer"}
                    選択した {selectedUserUuids.length}
                    件のユーザの所属部署を異動します
                {:else if bulkDeptMode === "add"}
                    選択した {selectedUserUuids.length}
                    件のユーザに部署を追加します
                {:else}
                    選択した {selectedUserUuids.length}
                    件のユーザから部署を除外します
                {/if}
            </p>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            <fieldset class="form-control">
                <span class="label-text font-medium">操作</span>
                <div class="mt-2 flex flex-wrap gap-4">
                    <label
                        class="label cursor-pointer gap-2 justify-start py-0">
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "transfer"}
                            onchange={() => setBulkDeptMode("transfer")} />
                        <span class="label-text">異動</span>
                    </label>
                    <label
                        class="label cursor-pointer gap-2 justify-start py-0">
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "add"}
                            onchange={() => setBulkDeptMode("add")} />
                        <span class="label-text">追加</span>
                    </label>
                    <label
                        class="label cursor-pointer gap-2 justify-start py-0">
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "exclude"}
                            onchange={() => setBulkDeptMode("exclude")} />
                        <span class="label-text">除外</span>
                    </label>
                </div>
            </fieldset>
            {#if bulkDeptMode === "transfer"}
                <label class="form-control">
                    <span class="label-text font-medium">異動元</span>
                    <select
                        class="select select-bordered mt-1"
                        bind:value={bulkDeptFromUuid}>
                        <option value="">部署を選択</option>
                        {#each bulkDeptFromChoices as d (`bulk-dept-from-${d.uuid}`)}
                            <option value={d.uuid}>{d.name}</option>
                        {/each}
                    </select>
                </label>
                <label class="form-control">
                    <span class="label-text font-medium">異動先</span>
                    <select
                        class="select select-bordered mt-1"
                        bind:value={bulkDeptToUuid}>
                        <option value="">部署を選択</option>
                        {#each options.departments as d (`bulk-dept-to-${d.uuid}`)}
                            <option value={d.uuid}>{d.name}</option>
                        {/each}
                    </select>
                </label>
            {:else if bulkDeptMode === "add"}
                <label class="form-control">
                    <span class="label-text font-medium">追加先</span>
                    <select
                        class="select select-bordered mt-1"
                        bind:value={bulkDeptToUuid}>
                        <option value="">部署を選択</option>
                        {#each options.departments as d (`bulk-dept-add-${d.uuid}`)}
                            <option value={d.uuid}>{d.name}</option>
                        {/each}
                    </select>
                </label>
            {:else}
                <label class="form-control">
                    <span class="label-text font-medium">除外する部署</span>
                    <select
                        class="select select-bordered mt-1"
                        bind:value={bulkDeptFromUuid}>
                        <option value="">部署を選択</option>
                        {#each bulkDeptFromChoices as d (`bulk-dept-exclude-${d.uuid}`)}
                            <option value={d.uuid}>{d.name}</option>
                        {/each}
                    </select>
                </label>
            {/if}
        </div>
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (bulkDeptTransferOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={!canSubmitBulkDeptTransfer}
                onclick={submitBulkDeptTransfer}>
                変更
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (bulkDeptTransferOpen = false)}>
            close
        </button>
    </form>
</dialog>

<dialog class="modal backdrop-blur-sm" class:modal-open={createUserOpen}>
    <div
        class="modal-box flex min-h-[40vh] max-h-[85vh] max-w-lg flex-col overflow-hidden! p-0">
        <div class="p-6 pb-2 border-b border-base-200 shrink-0">
            <h3 class="font-bold text-lg">ユーザを追加</h3>
            <p class="text-sm text-base-content/60 mt-0.5">
                権限はメンバー、ロールはなしで作成されます
            </p>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            <label class="form-control">
                <span class="label-text font-medium">氏名</span><input
                    class="input input-bordered"
                    bind:value={createUserForm.name} />
            </label>
            <label class="form-control">
                <span class="label-text font-medium">メール</span><input
                    type="email"
                    class="input input-bordered"
                    bind:value={createUserForm.email} />
            </label>
            <div class="space-y-3">
                <div class="flex items-center justify-between gap-2">
                    <span class="label-text font-medium">部署</span>
                    <button
                        type="button"
                        class="btn btn-outline btn-xs"
                        onclick={addCreateDepartmentRow}>
                        行を追加
                    </button>
                </div>
                {#each createUserForm.departments as row, i (`new-user-dept-${i}`)}
                    <div class="flex items-center gap-2">
                        <select
                            class="select select-bordered select-sm flex-1"
                            bind:value={row.departmentUuid}
                            onchange={onCreateDepartmentChange}>
                            <option value="">部署を選択</option>
                            {#each departmentChoices(createUserForm.departments, i) as d (`new-dept-opt-${i}-${d.uuid}`)}
                                <option value={d.uuid}>{d.name}</option>
                            {/each}
                        </select>
                        <select
                            class="select select-bordered select-sm flex-1"
                            bind:value={row.roleUuid}>
                            <option value="">役職を選択</option>
                            {#each options.roles as r (`new-role-opt-${i}-${r.uuid}`)}
                                <option value={r.uuid}>{r.name}</option>
                            {/each}
                        </select>
                        <button
                            type="button"
                            class="btn btn-ghost btn-sm"
                            onclick={() => removeCreateDepartmentRow(i)}>
                            削除
                        </button>
                    </div>
                {/each}
            </div>
            {#if departmentsHaveTeams(createUserForm.departments)}
                <div class="space-y-3">
                    <div class="flex items-center justify-between gap-2">
                        <span class="label-text font-medium">チーム</span>
                        <button
                            type="button"
                            class="btn btn-outline btn-xs"
                            onclick={addCreateTeamRow}>
                            行を追加
                        </button>
                    </div>
                    {#each createUserForm.teams as row, i (`new-user-team-${i}`)}
                        <div class="flex items-center gap-2">
                            <select
                                class="select select-bordered select-sm flex-1"
                                bind:value={row.teamUuid}>
                                <option value={0} selected>チームを選択</option>
                                {#each teamChoices(createUserForm.departments, createUserForm.teams, i) as t (`new-team-opt-${i}-${t.uuid}`)}
                                    <option value={t.uuid}>{t.name}</option>
                                {/each}
                            </select>
                            <button
                                type="button"
                                class="btn btn-ghost btn-sm"
                                onclick={() => removeCreateTeamRow(i)}>
                                削除
                            </button>
                        </div>
                    {/each}
                </div>
            {/if}
            <label class="form-control">
                <span class="label-text font-medium">
                    パスワード（BASIC認証専用）
                </span><input
                    type="password"
                    class="input input-bordered"
                    bind:value={createUserForm.password}
                    autocomplete="new-password" />
            </label>
        </div>
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createUserOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={submitCreateUser}>
                作成
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (createUserOpen = false)}>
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

<dialog
    class="modal backdrop-blur-sm"
    class:modal-open={bulkRoleAuthorityConfirmOpen}>
    <div class="modal-box max-w-lg">
        <h3 class="font-bold">確認</h3>
        <p class="pt-4 text-sm text-base-content/80">{bulkConfirmMessage}</p>
        <ul
            class="mt-3 max-h-48 overflow-y-auto rounded-lg border border-base-300 bg-base-200/40 px-4 py-2 text-sm space-y-1">
            {#each selectedUsers as u (u.uuid)}
                <li>{u.name}</li>
            {/each}
        </ul>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={closeBulkRoleAuthorityConfirm}>
                いいえ
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={submitBulkRoleAuthorityConfirm}>
                はい
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={closeBulkRoleAuthorityConfirm}>
            close
        </button>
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

<dialog class="modal backdrop-blur-sm" class:modal-open={createRoleOpen}>
    <div class="modal-box max-w-md">
        <h3 class="font-bold text-lg">役職を追加</h3>
        <label class="form-control mt-4">
            <span class="label-text font-medium">役職名</span>
            <input
                class="input input-bordered"
                bind:value={createRoleForm.name} />
        </label>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createRoleOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={saveCreateRole}>
                追加
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (createRoleOpen = false)}>
            close
        </button>
    </form>
</dialog>

<dialog class="modal backdrop-blur-sm" class:modal-open={editRoleOpen}>
    <div class="modal-box max-w-md">
        <h3 class="font-bold text-lg">役職名の変更</h3>
        <label class="form-control mt-4">
            <span class="label-text font-medium">役職名</span>
            <input
                class="input input-bordered"
                bind:value={editRoleForm.name} />
        </label>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (editRoleOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={saveEditRole}>
                保存
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (editRoleOpen = false)}>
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

<style>
    .chat-bubble:before {
        bottom: auto;
        height: 1rem;
        width: 1rem;
    }
    .chat-start .chat-bubble {
        border-end-start-radius: 1rem;
    }
</style>
