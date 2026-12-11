<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { withBase } from "$lib/path";
    import Users from "lucide-svelte/icons/users";
    import Building2 from "lucide-svelte/icons/building-2";
    import Bell from "lucide-svelte/icons/bell";
    import Briefcase from "lucide-svelte/icons/briefcase";
    import UserRound from "lucide-svelte/icons/user-round";
    import UsersPanel from "./Users.svelte";
    import Departments from "./Departments.svelte";
    import Roles from "./Roles.svelte";
    import Notifies from "./Notifies.svelte";
    import Pairings from "./Pairings.svelte";
    import {
        loadAllUsers,
        fetchUserPage,
        type ManagementUser,
        type OrgTreeNode,
    } from "$lib/management-users";
    import {
        loadOptions,
        loadOrgTree,
        type Options,
    } from "$lib/management-departments";
    import { loadRoles, type RoleItem } from "$lib/management-roles";
    import {
        loadRemind,
        loadLineWorksMessages,
        remindWeekdayUuidsFromFlags,
        type RemindSettings,
        type LineWorksMessageRow,
    } from "$lib/management-notifies";
    import {
        loadDirectory,
        fetchPaged,
        type Dept,
        type Team,
    } from "$lib/management-pairings";
    import type { PlanningDirectoryUser } from "$lib/planning-directory";
    import {
        expandUserPairings,
        type PairingListItem,
    } from "$lib/pairing-helpers";

    type ManagementTab =
        | "users"
        | "departments"
        | "roles"
        | "remind"
        | "pairings";

    const TAB_VALUES: ManagementTab[] = [
        "users",
        "departments",
        "roles",
        "remind",
        "pairings",
    ];

    function tabFromSearch(search: string): ManagementTab {
        const value = new URLSearchParams(search).get("tab");
        if (value && TAB_VALUES.includes(value as ManagementTab)) {
            return value as ManagementTab;
        }
        return "users";
    }

    let tab = $state<ManagementTab>("users");

    function switchTab(name: ManagementTab) {
        tab = name;
        goto(withBase(`/management?tab=${name}`), {
            replaceState: true,
            keepFocus: true,
            noScroll: true,
        });
    }

    $effect(() => {
        tab = tabFromSearch(page.url.search);
    });

    let users = $state<ManagementUser[]>([]);
    let options = $state<Options>({
        departments: [],
        teams: [],
        roles: [],
    });
    let orgTree = $state<OrgTreeNode[]>([]);
    let orgLoading = $state(true);

    let userPageCache = $state<Map<number, ManagementUser[]>>(new Map());
    let userListTotal = $state(0);
    let currentUserPage = $state(1);
    let userListLoading = $state(true);

    let roles = $state<RoleItem[]>([]);
    let rolesLoading = $state(true);

    let remind = $state<RemindSettings>({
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
    let lineWorksMessages = $state<LineWorksMessageRow[]>([]);
    let lineWorksMessageTab = $state("");
    let notifiesLoading = $state(true);

    let directoryUsers = $state<PlanningDirectoryUser[]>([]);
    let departments = $state<Dept[]>([]);
    let teams = $state<Team[]>([]);
    let pageCache = $state<Map<number, ReturnType<typeof expandUserPairings>>>(
        new Map(),
    );
    let total = $state(0);
    let currentPage = $state(1);
    let listLoading = $state(true);
    let departmentRows = $state<ReturnType<typeof expandUserPairings>>([]);
    let departmentLoading = $state(false);

    async function loadSharedUserOrgData() {
        const [allUsers, opts, tree] = await Promise.all([
            loadAllUsers(),
            loadOptions(),
            loadOrgTree(),
        ]);
        users = allUsers;
        if (opts) options = opts;
        orgTree = tree ?? [];
        orgLoading = false;
    }

    async function loadInitialUserListPage() {
        userListLoading = true;
        const res = await fetchUserPage({
            page: 1,
            text: "",
            departmentUuids: [],
            accountStatus: "all",
        });
        if (res) {
            userListTotal = res.total;
            userPageCache = new Map([[1, res.items as ManagementUser[]]]);
            currentUserPage = 1;
        }
        userListLoading = false;
    }

    async function loadInitialRoles() {
        rolesLoading = true;
        roles = await loadRoles();
        rolesLoading = false;
    }

    async function loadInitialNotifies() {
        notifiesLoading = true;
        const [remindData, messages] = await Promise.all([
            loadRemind(),
            loadLineWorksMessages(),
        ]);
        if (remindData) {
            remind = remindData;
            remindWeekdaySelectedUuids =
                remindWeekdayUuidsFromFlags(remindData);
        }
        lineWorksMessages = messages;
        if (!messages.some((row) => row.uuid === lineWorksMessageTab)) {
            lineWorksMessageTab = messages[0]?.uuid ?? "";
        }
        notifiesLoading = false;
    }

    async function loadInitialPairings() {
        listLoading = true;
        const dir = await loadDirectory();
        directoryUsers = dir.users || [];
        departments = dir.departments || [];
        teams = dir.teams || [];
        const res = await fetchPaged({
            page: 1,
            mentorUuids: [],
            menteeUuids: [],
            departmentUuids: [],
            teamUuids: [],
        });
        if (res) {
            total = res.total;
            pageCache = new Map([
                [1, expandUserPairings(res.items as PairingListItem[])],
            ]);
            currentPage = 1;
        }
        listLoading = false;
    }

    onMount(async () => {
        await Promise.all([
            loadSharedUserOrgData(),
            loadInitialUserListPage(),
            loadInitialRoles(),
            loadInitialNotifies(),
            loadInitialPairings(),
        ]);
    });
</script>

<svelte:head><title>管理 - Growlink</title></svelte:head>

<h1 class="font-display text-2xl font-semibold">管理</h1>
<p class="mt-1 text-sm text-base-content/60">
    ユーザ・組織・通知・役職名の設定を行います
</p>

<div role="tablist" class="tabs tabs-bordered mt-6 max-w-4xl">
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
        class:tab-active={tab === "pairings"}
        onclick={() => switchTab("pairings")}>
        <UserRound class="h-4 w-4" />ペア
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
    <UsersPanel
        bind:users
        bind:options
        bind:orgTree
        bind:userPageCache
        bind:userListTotal
        bind:currentUserPage
        bind:userListLoading />
{/if}
{#if tab === "departments"}
    <Departments bind:users bind:options bind:orgTree bind:orgLoading />
{/if}
{#if tab === "roles"}
    <Roles bind:roles bind:options bind:rolesLoading />
{/if}
{#if tab === "remind"}
    <Notifies
        bind:remind
        bind:remindWeekdaySelectedUuids
        bind:lineWorksMessages
        bind:lineWorksMessageTab
        bind:notifiesLoading />
{/if}
{#if tab === "pairings"}
    <Pairings
        bind:directoryUsers
        bind:departments
        bind:teams
        bind:pageCache
        bind:total
        bind:currentPage
        bind:listLoading
        bind:departmentRows
        bind:departmentLoading />
{/if}
