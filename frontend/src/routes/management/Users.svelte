<script lang="ts">
    import { onMount, tick } from "svelte";
    import { api } from "$lib/api";
    import { uploadUrl } from "$lib/path";
    import { showToast } from "$lib/toast";
    import Search from "lucide-svelte/icons/search";
    import ChevronRight from "lucide-svelte/icons/chevron-right";
    import ChevronDown from "lucide-svelte/icons/chevron-down";
    import MultiCheckSelect from "$lib/components/MultiCheckSelect.svelte";
    import { fade } from "svelte/transition";
    import Icon from "$lib/components/Icon.svelte";
    import Trash2 from "lucide-svelte/icons/trash-2";
    import {
        lastPageForTotal,
        visiblePageNumbers,
        type ManagementUsersPageResponse,
        type ManagementUserListQuery,
        type UserAccountStatusFilter,
    } from "$lib/management-users-pager";
    import {
        loadAllUsers as loadAllUsersApi,
        fetchUserPage as fetchUserPageApi,
        type ManagementUser,
        type OrgTreeNode,
    } from "$lib/management-users";

    import {
        loadOptions as loadOptionsApi,
        loadOrgTree as loadOrgTreeApi,
        syncExpandedAfterOrgTreeLoad,
        type Options,
        type OptionDepartment,
        type OptionTeam,
        type DeptAssignment,
        type TeamAssignment,
    } from "$lib/management-departments";

    type UserForm = {
        uuid: string;
        name: string;
        authority: string;
        systemRole: string;
        imageUri: string | undefined;
        departments: DeptAssignment[];
        teams: TeamAssignment[];
        suspended: boolean;
        deleted: boolean;
    };

    type Props = {
        users: ManagementUser[];
        options: Options;
        orgTree: OrgTreeNode[];
        userPageCache: Map<number, ManagementUser[]>;
        userListTotal: number;
        currentUserPage: number;
        userListLoading: boolean;
    };

    let {
        users = $bindable<ManagementUser[]>([]),
        options = $bindable<Options>({
            departments: [],
            teams: [],
            roles: [],
        }),
        orgTree = $bindable<OrgTreeNode[]>([]),
        userPageCache = $bindable<Map<number, ManagementUser[]>>(new Map()),
        userListTotal = $bindable(0),
        currentUserPage = $bindable(1),
        userListLoading = $bindable(true),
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

    const USER_ACCOUNT_STATUS_OPTIONS: {
        value: UserAccountStatusFilter;
        label: string;
    }[] = [
        { value: "all", label: "すべて" },
        { value: "active", label: "有効のみ" },
        { value: "suspended", label: "停止済み" },
        { value: "deleted", label: "削除済み" },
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

    let selectedUserUuids = $state<string[]>([]);
    let nameOrMailSearch = $state("");
    let nameOrMailSearchDebounced = $state("");
    let userDeptFilter = $state<string[]>([]);
    let userAccountStatus = $state<UserAccountStatusFilter>("all");
    const USER_PAGE_SIZE = 20;
    let userLoadGeneration = 0;
    let expandedDeptUuids = $state<Set<string>>(new Set());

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
    let displayedUsers = $derived<ManagementUser[]>(
        userPageCache.get(currentUserPage) ?? [],
    );

    let userLastPage = $derived(
        lastPageForTotal(userListTotal, USER_PAGE_SIZE),
    );
    let userPagerPages = $derived(
        visiblePageNumbers(currentUserPage, userLastPage),
    );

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
        const res = await fetchUserPageApi(userListQuery(page));
        if (gen !== userLoadGeneration) return null;
        return res;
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
        selectedUserUuids = [];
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
        const byUuid = new Map<string, string>(
            options.teams.map((t: OptionTeam) => [t.uuid, t.name]),
        );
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
            return options.departments.filter((d: OptionDepartment) =>
                set.has(d.uuid),
            );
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

    onMount(() => {
        void reloadUsersFromPageOne();
    });

    function authorityLabel(v: string) {
        return AUTHORITY_OPTIONS.find((o) => o.value === v)?.label || v;
    }

    function systemRoleLabel(v: string) {
        return SYSTEM_ROLE_OPTIONS.find((o) => o.value === v)?.label || v;
    }

    function selectedDepartmentUuids(rows: DeptAssignment[]) {
        return rows.map((row) => row.departmentUuid).filter((id) => id !== "");
    }

    function departmentsHaveTeams(departments: DeptAssignment[]) {
        const deptIds = new Set(selectedDepartmentUuids(departments));
        return options.teams.some((team: OptionTeam) =>
            deptIds.has(team.departmentUuid),
        );
    }

    function departmentChoices(rows: DeptAssignment[], index: number) {
        const taken = new Set(
            rows
                .map((row, i) => (i === index ? "" : row.departmentUuid))
                .filter((id) => id !== ""),
        );
        const current = rows[index]?.departmentUuid || "";
        return options.departments.filter(
            (dept: OptionDepartment) =>
                !taken.has(dept.uuid) || dept.uuid === current,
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
            (team: OptionTeam) =>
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
                (item: OptionTeam) => item.uuid === row.teamUuid,
            );
            return !!team && deptIds.has(team.departmentUuid);
        });
    }

    function nextDepartmentRow(rows: DeptAssignment[]): DeptAssignment | null {
        const taken = new Set(rows.map((row) => row.departmentUuid));
        const dept = options.departments.find(
            (item: OptionDepartment) => !taken.has(item.uuid),
        );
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
        if (!userForm || userForm.deleted) return;
        userForm = {
            ...userForm,
            teams: pruneTeamRows(userForm.departments, userForm.teams),
        };
    }

    function setUserDepartmentUuid(index: number, departmentUuid: string) {
        if (!userForm || userForm.deleted) return;
        userForm = {
            ...userForm,
            departments: userForm.departments.map((row, j) =>
                j === index ? { ...row, departmentUuid } : row,
            ),
        };
        onUserDepartmentChange();
    }

    function setUserDepartmentRole(index: number, roleUuid: string) {
        if (!userForm || userForm.deleted) return;
        userForm = {
            ...userForm,
            departments: userForm.departments.map((row, j) =>
                j === index ? { ...row, roleUuid } : row,
            ),
        };
    }

    function addUserDepartmentRow() {
        if (!userForm || userForm.deleted) return;
        const row = nextDepartmentRow(userForm.departments);
        if (!row) return;
        userForm.departments = [...userForm.departments, row];
    }

    function removeUserDepartmentRow(index: number) {
        if (!userForm || userForm.deleted) return;
        userForm.departments = userForm.departments.filter(
            (_, i) => i !== index,
        );
        onUserDepartmentChange();
    }

    function addUserTeamRow() {
        if (!userForm || userForm.deleted) return;
        const row = nextTeamRow(userForm.departments, userForm.teams);
        if (!row) return;
        userForm.teams = [...userForm.teams, row];
    }

    function removeUserTeamRow(index: number) {
        if (!userForm || userForm.deleted) return;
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

    async function loadAllUsers() {
        users = await loadAllUsersApi();
    }

    async function loadOrgTree(silent = false) {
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
            deleted: !!u.deleted,
        };
        authoritySelect = u.authority;
        systemRoleSelect = u.systemRole;
        userModalOpen = true;
    }

    function onAuthoritySelectChange() {
        if (!userForm || userForm.deleted) return;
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
        if (!userForm || userForm.deleted) return;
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
    async function saveUser() {
        if (!userForm || userForm.deleted) return;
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
        if (!userForm || userForm.deleted) return;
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
        if (!userForm || userForm.deleted) return;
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

    function askDeleteUserInModal() {
        if (!userForm || userForm.deleted) return;
        const targetUuid = userForm.uuid;
        const targetName = userForm.name;
        confirmDanger = true;
        confirmOnCancel = null;
        confirmTitle = "アカウント削除";
        confirmMessage = `「${targetName}」のアカウントを削除しますか？この操作は元に戻せません。`;
        confirmAction = async () => {
            try {
                await api("DELETE", `/api/v1/management/users/${targetUuid}`);
            } catch (e) {
                showToast(apiErrorMessage(e, "削除に失敗しました"), "error");
                return;
            }
            userModalOpen = false;
            userForm = null;
            selectedUserUuids = selectedUserUuids.filter(
                (id) => id !== targetUuid,
            );
            await Promise.all([refreshUserData(), loadOrgTree()]);
            showToast("アカウントを削除しました");
        };
        confirmOpen = true;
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
                    (opt: OptionTeam) => opt.uuid === t.teamUuid,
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
                    (opt: OptionTeam) => opt.uuid === t.teamUuid,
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
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (e.key === "Escape") closeModals();
    }

    onMount(() => {
        userFilterSignatureMounted = userFilterSignature;
    });
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="mt-4">
    <div
        class="flex flex-col sm:flex-row sm:items-end gap-3 mb-3 justify-between"
    >
        <div class="flex flex-1 flex-col sm:flex-row gap-3 max-w-4xl">
            <div class="form-control flex-1 min-w-0">
                <div class="label py-0 pb-1">
                    <span class="label-text text-xs">
                        氏名・メールアドレス検索
                    </span>
                </div>
                <label
                    class="input input-bordered flex items-center gap-2 min-w-0"
                >
                    <Search class="h-4 w-4 opacity-50 shrink-0" />
                    <input
                        type="search"
                        class="grow placeholder-current min-w-0"
                        placeholder="氏名・アドレスで検索"
                        bind:value={nameOrMailSearch}
                    />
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
                    labelOf={(d: OptionDepartment) => d.name}
                    placeholder="すべての部署"
                />
            </div>
            <div class="form-control w-full sm:w-40 shrink-0">
                <div class="label py-0 pb-1">
                    <span class="label-text text-xs">アカウント状態</span>
                </div>
                <select
                    class="select select-bordered w-full"
                    bind:value={userAccountStatus}
                    aria-label="アカウント状態"
                >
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
                    class="btn btn-outline btn-sm gap-1 shrink-0"
                >
                    操作
                    <ChevronDown class="h-4 w-4 opacity-60" />
                </button>
                <ul
                    role="menu"
                    tabindex="0"
                    class="menu dropdown-content z-50 mt-2 w-52 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg"
                >
                    <li>
                        <button
                            type="button"
                            disabled={!canBulkChangeDept}
                            onclick={openBulkDeptTransferModal}
                        >
                            部署変更
                        </button>
                    </li>
                    <li>
                        <details class:opacity-50={!canBulkChangeDept}>
                            <summary
                                class:pointer-events-none={!canBulkChangeDept}
                            >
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
                                                )}
                                        >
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
                                class:pointer-events-none={!canBulkChangeDept}
                            >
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
                                                )}
                                        >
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
                            onclick={askSuspend}
                        >
                            アカウント停止
                        </button>
                    </li>
                    <li>
                        <button
                            type="button"
                            disabled={!canUnsuspendSelected}
                            onclick={askUnsuspend}
                        >
                            停止解除
                        </button>
                    </li>
                </ul>
            </div>
            <button
                type="button"
                class="btn btn-primary btn-sm shrink-0"
                onclick={openCreateUserModal}
            >
                ユーザを追加
            </button>
        </div>
    </div>
    <div
        class="overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm"
    >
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
                                        (e.currentTarget as HTMLInputElement)
                                            .checked,
                                    )}
                            />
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
                            onclick={() => openUserModal(u)}
                        >
                            <!-- svelte-ignore a11y_no_static_element_interactions -->
                            <td onclick={(e) => e.stopPropagation()}>
                                <input
                                    type="checkbox"
                                    class="checkbox checkbox-sm"
                                    value={u.uuid}
                                    bind:group={selectedUserUuids}
                                />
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
                                            class="h-9 w-9 rounded-full object-cover border border-base-300"
                                        />
                                    {:else}
                                        <span
                                            class="grid h-9 w-9 place-items-center rounded-full bg-primary text-sm font-semibold text-primary-content"
                                        >
                                            {userInitial(u)}
                                        </span>
                                    {/if}
                                    <div>
                                        <div class="font-medium">
                                            {u.name}
                                        </div>
                                        <div
                                            class="text-xs text-base-content/50"
                                        >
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
                                {#if u.deleted}
                                    <span class="badge badge-sm badge-neutral">
                                        削除済み
                                    </span>
                                {:else}
                                    <span
                                        class="badge badge-sm"
                                        class:badge-error={u.suspended}
                                        class:badge-success={!u.suspended}
                                    >
                                        {u.suspended ? "停止" : "有効"}
                                    </span>
                                {/if}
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
    {#if userListTotal > 0 && !userListLoading}
        <div
            class="mt-4 flex flex-wrap items-center justify-center gap-2 text-sm"
        >
            <button
                type="button"
                class="btn btn-sm btn-ghost"
                disabled={currentUserPage <= 1}
                onclick={() => goToUserPage(currentUserPage - 1)}
            >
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
                        onclick={() => goToUserPage(p)}
                    >
                        {p}
                    </button>
                {/if}
            {/each}
            <button
                type="button"
                class="btn btn-sm btn-ghost"
                disabled={currentUserPage >= userLastPage}
                onclick={() => goToUserPage(currentUserPage + 1)}
            >
                次へ
            </button>
            <span class="ml-2 text-base-content/60">
                全 {userListTotal} 件
            </span>
        </div>
    {/if}
</div>

<dialog class="modal backdrop-blur-sm" class:modal-open={userModalOpen}>
    <div
        class="modal-box flex min-h-[50vh] max-h-[85vh] max-w-3xl flex-col overflow-hidden! p-0"
    >
        <div
            class="flex justify-between items-start gap-2 p-6 pb-2 border-b border-base-200 shrink-0"
        >
            <div>
                <h3 class="font-bold text-lg">{userForm?.name}</h3>
                <p class="text-sm text-base-content/60 mt-0.5">
                    {userForm?.deleted ? "削除済み（閲覧のみ）" : "権限・所属"}
                </p>
            </div>
        </div>
        {#if userForm}
            <div
                class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-5 flex justify-around gap-2"
            >
                <div class="flex flex-col w-1/3 items-around gap-2 h-full">
                    <div class="flex justify-center w-full">
                        <Icon
                            url={userAvatarByUri(userForm.imageUri)}
                            text={userForm.name}
                            height="200px"
                            width="200px"
                            alt={userForm.name}
                        ></Icon>
                    </div>
                    {#if !userForm.deleted}
                        <div class="pt-4 flex flex-wrap gap-2 justify-around">
                            <button
                                type="button"
                                class="btn btn-ghost btn-sm text-error hover:bg-error/10"
                                onclick={deleteUserIcon}
                            >
                                <Trash2 class="h-4 w-4" />
                                アイコンを削除
                            </button>
                            {#if !userForm.suspended}
                                <button
                                    type="button"
                                    class="btn btn-warning btn-sm"
                                    onclick={() => toggleSuspendInModal(false)}
                                >
                                    アカウント停止
                                </button>
                            {/if}
                            {#if userForm.suspended}
                                <button
                                    type="button"
                                    class="btn btn-success btn-sm"
                                    onclick={() => toggleSuspendInModal(true)}
                                >
                                    停止解除
                                </button>
                                <button
                                    type="button"
                                    class="btn btn-error btn-sm"
                                    onclick={askDeleteUserInModal}
                                >
                                    アカウント削除
                                </button>
                            {/if}
                        </div>
                    {/if}
                </div>
                <div class="flex flex-col w-2/3">
                    <div class="grid sm:grid-cols-2 gap-4">
                        <label class="form-control">
                            <span class="label-text font-medium">権限</span>
                            <select
                                class="select select-bordered select-sm mt-1"
                                bind:value={authoritySelect}
                                disabled={userForm.deleted}
                                onchange={onAuthoritySelectChange}
                            >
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
                                disabled={userForm.deleted}
                                onchange={onSystemRoleSelectChange}
                            >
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
                            {#if !userForm.deleted}
                                <button
                                    type="button"
                                    class="btn btn-outline btn-xs"
                                    onclick={addUserDepartmentRow}
                                >
                                    行を追加
                                </button>
                            {/if}
                        </div>
                        {#each userForm.departments as row, i (`user-dept-${i}`)}
                            <div class="flex items-center gap-1">
                                <select
                                    class="select select-bordered select-sm flex-1"
                                    value={row.departmentUuid}
                                    disabled={userForm.deleted}
                                    onchange={(e) =>
                                        setUserDepartmentUuid(
                                            i,
                                            (
                                                e.currentTarget as HTMLSelectElement
                                            ).value,
                                        )}
                                >
                                    <option value="">部署を選択</option>
                                    {#each departmentChoices(userForm.departments, i) as d (`user-dept-opt-${i}-${d.uuid}`)}
                                        <option value={d.uuid}>{d.name}</option>
                                    {/each}
                                </select>
                                <select
                                    class="select select-bordered select-sm flex-1"
                                    value={row.roleUuid}
                                    disabled={userForm.deleted}
                                    onchange={(e) =>
                                        setUserDepartmentRole(
                                            i,
                                            (
                                                e.currentTarget as HTMLSelectElement
                                            ).value,
                                        )}
                                >
                                    <option value="">役職を選択</option>
                                    {#each options.roles as r (`user-role-opt-${i}-${r.uuid}`)}
                                        <option value={r.uuid}>{r.name}</option>
                                    {/each}
                                </select>
                                {#if !userForm.deleted}
                                    <button
                                        type="button"
                                        class="btn btn-ghost btn-sm"
                                        onclick={() =>
                                            removeUserDepartmentRow(i)}
                                    >
                                        削除
                                    </button>
                                {/if}
                            </div>
                        {/each}
                    </div>
                    {#if departmentsHaveTeams(userForm.departments)}
                        <div class="flex flex-col gap-1 mt-4">
                            <div
                                class="flex items-center justify-between gap-2"
                            >
                                <span class="label-text font-medium">
                                    所属チーム
                                </span>
                                {#if !userForm.deleted}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs"
                                        onclick={addUserTeamRow}
                                    >
                                        行を追加
                                    </button>
                                {/if}
                            </div>
                            {#each userForm.teams as row, i (`user-team-${i}`)}
                                <div class="flex items-center gap-2">
                                    <select
                                        class="select select-bordered select-sm flex-1"
                                        bind:value={row.teamUuid}
                                        disabled={userForm.deleted}
                                    >
                                        <option value={0} selected>
                                            チームを選択
                                        </option>
                                        {#each teamChoices(userForm.departments, userForm.teams, i) as t (`user-team-opt-${i}-${t.uuid}`)}
                                            <option value={t.uuid}>
                                                {`${t.departmentName} ${t.name}`}
                                            </option>
                                        {/each}
                                    </select>
                                    {#if !userForm.deleted}
                                        <button
                                            type="button"
                                            class="btn btn-ghost btn-sm"
                                            onclick={() => removeUserTeamRow(i)}
                                        >
                                            削除
                                        </button>
                                    {/if}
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
                onclick={() => (userModalOpen = false)}
            >
                閉じる
            </button>
            {#if userForm && !userForm.deleted}
                <button
                    type="button"
                    class="btn btn-primary"
                    onclick={saveUser}
                >
                    保存
                </button>
            {/if}
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (userModalOpen = false)}>
            close
        </button>
    </form>
</dialog>
<dialog class="modal backdrop-blur-sm" class:modal-open={bulkDeptTransferOpen}>
    <div
        class="modal-box flex min-h-[40vh] max-h-[85vh] max-w-lg flex-col overflow-hidden! p-0"
    >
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
                        class="label cursor-pointer gap-2 justify-start py-0"
                    >
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "transfer"}
                            onchange={() => setBulkDeptMode("transfer")}
                        />
                        <span class="label-text">異動</span>
                    </label>
                    <label
                        class="label cursor-pointer gap-2 justify-start py-0"
                    >
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "add"}
                            onchange={() => setBulkDeptMode("add")}
                        />
                        <span class="label-text">追加</span>
                    </label>
                    <label
                        class="label cursor-pointer gap-2 justify-start py-0"
                    >
                        <input
                            type="radio"
                            class="radio radio-sm"
                            name="bulk-dept-mode"
                            checked={bulkDeptMode === "exclude"}
                            onchange={() => setBulkDeptMode("exclude")}
                        />
                        <span class="label-text">除外</span>
                    </label>
                </div>
            </fieldset>
            {#if bulkDeptMode === "transfer"}
                <label class="form-control">
                    <span class="label-text font-medium">異動元</span>
                    <select
                        class="select select-bordered mt-1"
                        bind:value={bulkDeptFromUuid}
                    >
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
                        bind:value={bulkDeptToUuid}
                    >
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
                        bind:value={bulkDeptToUuid}
                    >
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
                        bind:value={bulkDeptFromUuid}
                    >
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
                onclick={() => (bulkDeptTransferOpen = false)}
            >
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={!canSubmitBulkDeptTransfer}
                onclick={submitBulkDeptTransfer}
            >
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
        class="modal-box flex min-h-[40vh] max-h-[85vh] max-w-lg flex-col overflow-hidden! p-0"
    >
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
                    bind:value={createUserForm.name}
                />
            </label>
            <label class="form-control">
                <span class="label-text font-medium">メール</span><input
                    type="email"
                    class="input input-bordered"
                    bind:value={createUserForm.email}
                />
            </label>
            <div class="space-y-3">
                <div class="flex items-center justify-between gap-2">
                    <span class="label-text font-medium">部署</span>
                    <button
                        type="button"
                        class="btn btn-outline btn-xs"
                        onclick={addCreateDepartmentRow}
                    >
                        行を追加
                    </button>
                </div>
                {#each createUserForm.departments as row, i (`new-user-dept-${i}`)}
                    <div class="flex items-center gap-2">
                        <select
                            class="select select-bordered select-sm flex-1"
                            bind:value={row.departmentUuid}
                            onchange={onCreateDepartmentChange}
                        >
                            <option value="">部署を選択</option>
                            {#each departmentChoices(createUserForm.departments, i) as d (`new-dept-opt-${i}-${d.uuid}`)}
                                <option value={d.uuid}>{d.name}</option>
                            {/each}
                        </select>
                        <select
                            class="select select-bordered select-sm flex-1"
                            bind:value={row.roleUuid}
                        >
                            <option value="">役職を選択</option>
                            {#each options.roles as r (`new-role-opt-${i}-${r.uuid}`)}
                                <option value={r.uuid}>{r.name}</option>
                            {/each}
                        </select>
                        <button
                            type="button"
                            class="btn btn-ghost btn-sm"
                            onclick={() => removeCreateDepartmentRow(i)}
                        >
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
                            onclick={addCreateTeamRow}
                        >
                            行を追加
                        </button>
                    </div>
                    {#each createUserForm.teams as row, i (`new-user-team-${i}`)}
                        <div class="flex items-center gap-2">
                            <select
                                class="select select-bordered select-sm flex-1"
                                bind:value={row.teamUuid}
                            >
                                <option value={0} selected>チームを選択</option>
                                {#each teamChoices(createUserForm.departments, createUserForm.teams, i) as t (`new-team-opt-${i}-${t.uuid}`)}
                                    <option value={t.uuid}>{t.name}</option>
                                {/each}
                            </select>
                            <button
                                type="button"
                                class="btn btn-ghost btn-sm"
                                onclick={() => removeCreateTeamRow(i)}
                            >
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
                    autocomplete="new-password"
                />
            </label>
        </div>
        <div class="modal-action border-t border-base-200 p-4 shrink-0">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createUserOpen = false)}
            >
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={submitCreateUser}
            >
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
                onclick={runConfirm}
            >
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
    class:modal-open={bulkRoleAuthorityConfirmOpen}
>
    <div class="modal-box max-w-lg">
        <h3 class="font-bold">確認</h3>
        <p class="pt-4 text-sm text-base-content/80">{bulkConfirmMessage}</p>
        <ul
            class="mt-3 max-h-48 overflow-y-auto rounded-lg border border-base-300 bg-base-200/40 px-4 py-2 text-sm space-y-1"
        >
            {#each selectedUsers as u (u.uuid)}
                <li>{u.name}</li>
            {/each}
        </ul>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={closeBulkRoleAuthorityConfirm}
            >
                いいえ
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={submitBulkRoleAuthorityConfirm}
            >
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
