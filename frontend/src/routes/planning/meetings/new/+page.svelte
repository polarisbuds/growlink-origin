<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { withBase } from "#lib/path";
    import { loadAvatarIcons } from "#lib/avatar-icons";
    import { api, apiErrorMessage, apiGetCached } from "#lib/api";
    import { getAvatar } from "#lib/session";
    import { type MeetingPairingItem } from "#lib/meeting-pair-match";
    import { expandUserPairings } from "#lib/pairing-helpers";
    import {
        buildUserDepartmentMaps,
        buildUserTeamMaps,
        departmentNameForUser,
        teamNameForUser,
    } from "#lib/planning-directory";
    import SearchableSelect from "#lib/components/SearchableSelect.svelte";
    import UserSelectModal from "#lib/components/UserSelectModal.svelte";
    import PairSelectModal from "#lib/components/PairSelectModal.svelte";
    import UserIcon from "#lib/components/UserIcon.svelte";
    import TemplateSelectModal, {
        type TemplatePickerTemplate,
    } from "#lib/components/TemplateSelectModal.svelte";
    const MENTEE_PAGE_SIZE = 10;

    type Template = TemplatePickerTemplate;
    type User = {
        uuid: string;
        name: string;
        email: string;
        departmentNames?: string;
        departmentUuids?: string[];
        teamNames?: string;
        imageUri?: string;
    };
    type ManagedTeam = { uuid: string; name: string; members?: User[] };
    type Dept = { uuid: string; name: string };
    type DirectoryTeam = {
        uuid: string;
        name: string;
        departmentUuid: string;
    };
    type CreateTarget = "manual" | "pair";
    type ScheduleKind = "date" | "month" | "monthly";

    function todayISO() {
        const d = new Date();
        return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    }
    function currentMonthISO() {
        const d = new Date();
        return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
    }

    let pairings = $state<MeetingPairingItem[]>([]);
    let pairingsLoaded = $state(false);
    let pairingsLoading = $state(false);
    let selectedPairingUuids = $state<string[]>([]);
    let pairModalOpen = $state(false);
    let selectedPairTablePage = $state(1);
    let templates = $state<Template[]>([]);
    let users = $state<User[]>([]);
    let departments = $state<Dept[]>([]);
    let teams = $state<DirectoryTeam[]>([]);
    let mentorModalOpen = $state(false);
    let menteeModalOpen = $state(false);
    let managedTeamModalOpen = $state(false);
    let departmentModalOpen = $state(false);
    let teamPickModalOpen = $state(false);
    let sharerModalOpen = $state(false);
    let selectedMenteeTablePage = $state(1);
    let selectedSharerTablePage = $state(1);
    let currentUserUuid = $state("");
    let canSpecifyPair = $state(false);
    let managedTeams = $state<ManagedTeam[]>([]);
    let canOrgPick = $state(false);
    let orgPickDepartments = $state<Dept[]>([]);
    let orgPickTeams = $state<ManagedTeam[]>([]);
    let target = $state<CreateTarget>("manual");
    let schedule = $state<ScheduleKind>("date");
    let mentorUuid = $state("");
    let menteeUuids = $state<string[]>([]);
    let sharerUserUuids = $state<string[]>([]);
    let pickableUsers = $derived(mentorUuid ? users.filter((u) => u.uuid !== mentorUuid) : users);
    let selectedMenteeRows = $derived.by(() => {
        const rows = menteeUuids
            .map((uuid) => users.find((u) => u.uuid === uuid))
            .filter((u): u is User => u != null);
        rows.sort((a, b) => {
            const c = (a.departmentNames || "").localeCompare(b.departmentNames || "", "ja");
            if (c !== 0) return c;
            return a.name.localeCompare(b.name, "ja");
        });
        return rows;
    });
    let selectedMenteePageCount = $derived(
        Math.max(1, Math.ceil(selectedMenteeRows.length / MENTEE_PAGE_SIZE)),
    );
    let selectedMenteePageRows = $derived(
        selectedMenteeRows.slice(
            (selectedMenteeTablePage - 1) * MENTEE_PAGE_SIZE,
            selectedMenteeTablePage * MENTEE_PAGE_SIZE,
        ),
    );
    let templateModalOpen = $state(false);
    let selectedTemplate = $derived(templates.find((t) => t.uuid === form.templateUuid));

    $effect(() => {
        if (selectedMenteeTablePage > selectedMenteePageCount) {
            selectedMenteeTablePage = selectedMenteePageCount;
        }
    });

    $effect(() => {
        menteeUuids.length;
        selectedMenteeTablePage = 1;
    });

    let selectedSharerRows = $derived.by(() => {
        const rows = sharerUserUuids
            .map((uuid) => users.find((u) => u.uuid === uuid))
            .filter((u): u is User => u != null);
        rows.sort((a, b) => {
            const c = (a.departmentNames || "").localeCompare(b.departmentNames || "", "ja");
            if (c !== 0) return c;
            return a.name.localeCompare(b.name, "ja");
        });
        return rows;
    });
    let selectedSharerPageCount = $derived(
        Math.max(1, Math.ceil(selectedSharerRows.length / MENTEE_PAGE_SIZE)),
    );
    let selectedSharerPageRows = $derived(
        selectedSharerRows.slice(
            (selectedSharerTablePage - 1) * MENTEE_PAGE_SIZE,
            selectedSharerTablePage * MENTEE_PAGE_SIZE,
        ),
    );

    $effect(() => {
        if (selectedSharerTablePage > selectedSharerPageCount) {
            selectedSharerTablePage = selectedSharerPageCount;
        }
    });

    $effect(() => {
        sharerUserUuids.length;
        selectedSharerTablePage = 1;
    });

    let submitting = $state(false);
    let error = $state("");

    let form = $state({
        templateUuid: "",
        scheduledAt: todayISO(),
        fromMonth: currentMonthISO(),
        toMonth: currentMonthISO(),
        week: 2,
        weekday: 3,
    });

    let managedTeamPickValue = $state("");
    let departmentPickValue = $state("");
    let teamPickValue = $state("");

    let deptMaps = $derived(buildUserDepartmentMaps(users));
    let teamMaps = $derived(buildUserTeamMaps(users));
    let pairTableRows = $derived(expandUserPairings(pairings));

    let selectedPairRows = $derived.by(() => {
        const rows = selectedPairingUuids
            .map((uuid) => pairTableRows.find((r) => r.pairing.uuid === uuid))
            .filter((r): r is NonNullable<typeof r> => r != null);
        rows.sort((a, b) => {
            const da = departmentNameForUser(a.menteeUserUuid, deptMaps) || "";
            const db = departmentNameForUser(b.menteeUserUuid, deptMaps) || "";
            const c = da.localeCompare(db, "ja");
            if (c !== 0) return c;
            return a.menteeName.localeCompare(b.menteeName, "ja");
        });
        return rows;
    });
    let selectedPairPageCount = $derived(
        Math.max(1, Math.ceil(selectedPairRows.length / MENTEE_PAGE_SIZE)),
    );
    let selectedPairPageRows = $derived(
        selectedPairRows.slice(
            (selectedPairTablePage - 1) * MENTEE_PAGE_SIZE,
            selectedPairTablePage * MENTEE_PAGE_SIZE,
        ),
    );

    $effect(() => {
        if (selectedPairTablePage > selectedPairPageCount) {
            selectedPairTablePage = selectedPairPageCount;
        }
    });

    $effect(() => {
        selectedPairingUuids.length;
        selectedPairTablePage = 1;
    });

    $effect(() => {
        const uuids: string[] = [];
        if (mentorUuid) uuids.push(mentorUuid);
        for (let idx = 0; idx < selectedMenteePageRows.length; idx++) {
            uuids.push(selectedMenteePageRows[idx].uuid);
        }
        for (let idx = 0; idx < selectedSharerPageRows.length; idx++) {
            uuids.push(selectedSharerPageRows[idx].uuid);
        }
        for (let idx = 0; idx < selectedPairPageRows.length; idx++) {
            const row = selectedPairPageRows[idx];
            if (row.mentorUserUuid) uuids.push(row.mentorUserUuid);
            if (row.menteeUserUuid) uuids.push(row.menteeUserUuid);
        }
        void loadAvatarIcons(uuids);
    });

    let selectedMentorUser = $derived(
        mentorUuid ? users.find((u) => u.uuid === mentorUuid) : undefined,
    );

    function templateLabelOf(item: Template) {
        return item.title || "";
    }
    function addableMemberCount(members?: User[]) {
        if (!members?.length) return 0;
        return members.filter((m) => m?.uuid && m.uuid !== currentUserUuid).length;
    }
    function managedTeamLabelOf(item: ManagedTeam) {
        const n = addableMemberCount(item.members);
        return `${item.name}（${n}人）`;
    }
    function departmentLabelOf(item: Dept) {
        const n = users.filter(
            (u) => u.uuid !== currentUserUuid && (u.departmentUuids || []).includes(item.uuid),
        ).length;
        return `${item.name}（${n}人）`;
    }
    function pickManagedTeamFromSelect(item: ManagedTeam) {
        pickManagedTeam(item);
        managedTeamModalOpen = false;
    }
    function pickTeamFromSelect(item: ManagedTeam) {
        pickManagedTeam(item);
        teamPickModalOpen = false;
    }
    function pickDepartmentFromSelect(item: Dept) {
        pickDepartment(item);
        departmentModalOpen = false;
    }
    function pickManagedTeam(team: ManagedTeam) {
        const next = new Set(menteeUuids);
        for (const m of team.members || []) {
            if (!m?.uuid) continue;
            if (currentUserUuid && m.uuid === currentUserUuid) continue;
            next.add(m.uuid);
        }
        menteeUuids = [...next];
    }
    function pickDepartment(dept: Dept) {
        const next = new Set(menteeUuids);
        for (const u of users) {
            if (!u.uuid) continue;
            if (currentUserUuid && u.uuid === currentUserUuid) continue;
            if ((u.departmentUuids || []).includes(dept.uuid)) next.add(u.uuid);
        }
        menteeUuids = [...next];
    }
    function submitLabel() {
        if (submitting) return "作成中…";
        return "作成";
    }

    function monthPayloadBase() {
        return {
            templateUuid: form.templateUuid,
            from: `${form.fromMonth}-01`,
            to: `${form.toMonth}-01`,
        };
    }

    function monthlyPayloadBase() {
        return {
            templateUuid: form.templateUuid,
            from: `${form.fromMonth}-01`,
            to: `${form.toMonth}-01`,
            week: form.week,
            weekday: form.weekday,
        };
    }

    function validateMonthSchedule(): boolean {
        if (!form.fromMonth || !form.toMonth) {
            error = "期間を入力してください。";
            return false;
        }
        if (form.fromMonth > form.toMonth) {
            error = "開始月は終了月以前にしてください。";
            return false;
        }
        return true;
    }

    function validateMonthlySchedule(): boolean {
        if (!validateMonthSchedule()) {
            return false;
        }
        if (form.week < 1 || form.week > 5) {
            error = "第N週は 1〜5 で指定してください。";
            return false;
        }
        return true;
    }
    async function loadPairingsIfNeeded() {
        if (pairingsLoaded || pairingsLoading) return;
        pairingsLoading = true;
        try {
            pairings = await api<MeetingPairingItem[]>("GET", "/api/v1/meetings/pairings");
            pairingsLoaded = true;
        } finally {
            pairingsLoading = false;
        }
    }

    async function onTargetChange(next: CreateTarget) {
        target = next;
        if (next === "pair") {
            selectedPairingUuids = [];
            await loadPairingsIfNeeded();
        }
    }

    function onScheduleChange(next: ScheduleKind) {
        schedule = next;
    }

    onMount(async () => {
        const [t, dir, profile] = await Promise.all([
            apiGetCached<Template[]>("/api/v1/templates"),
            apiGetCached<{
                users?: User[];
                managedTeams?: ManagedTeam[];
                departments?: Dept[];
                teams?: (DirectoryTeam & { members?: User[] })[];
                canOrgPick?: boolean;
                orgPickDepartments?: Dept[];
                orgPickTeams?: (DirectoryTeam & { members?: User[] })[];
            }>("/api/v1/planning/directory?orgPick=1"),
            api<{ email?: string }>("GET", "/api/v1/setting/profile"),
        ]);
        templates = t;
        users = dir.users || [];
        departments = dir.departments || [];
        teams = (dir.teams || []).map((t) => ({
            uuid: t.uuid,
            name: t.name,
            departmentUuid: t.departmentUuid,
        }));
        managedTeams = dir.managedTeams || [];
        canOrgPick = dir.canOrgPick ?? false;
        orgPickDepartments = dir.orgPickDepartments || [];
        orgPickTeams = (dir.orgPickTeams || []).map((t) => ({
            uuid: t.uuid,
            name: t.name,
            members: t.members,
        }));
        currentUserUuid = users.find((u) => u.email === profile.email)?.uuid || "";
        canSpecifyPair = getAvatar()?.canSpecifyPair ?? false;
        const defaultTpl = templates.find((x) => x.isDefault) ?? templates[0];
        form.templateUuid = defaultTpl?.uuid || "";
    });

    async function openPairModal() {
        await loadPairingsIfNeeded();
        pairModalOpen = true;
    }

    async function submit() {
        error = "";
        if (!form.templateUuid) {
            error = "テンプレートを選択してください。";
            return;
        }
        submitting = true;
        try {
            const sharerPayload = sharerUserUuids.length ? sharerUserUuids : undefined;

            if (target === "manual") {
                if (!mentorUuid) {
                    error = "メンターを選択してください。";
                    return;
                }
                if (!menteeUuids.length) {
                    error = "メンティを選択してください。";
                    return;
                }
                if (!form.scheduledAt) {
                    error = "実施予定日を入力してください。";
                    return;
                }
                if (menteeUuids.some((id) => id === mentorUuid)) {
                    error = "メンターと同じユーザをメンティに指定できません。";
                    return;
                }
                switch (schedule) {
                    case "date":
                        await api("POST", "/api/v1/meetings", {
                            mentorUuid,
                            menteeUuids,
                            templateUuid: form.templateUuid,
                            scheduledAt: form.scheduledAt,
                            sharerUserUuids: sharerPayload,
                        });
                        break;
                    case "month":
                        if (!validateMonthSchedule()) return;
                        await api("POST", "/api/v1/meetings/month", {
                            mentorUuid,
                            menteeUuids,
                            ...monthPayloadBase(),
                            sharerUserUuids: sharerPayload,
                        });
                        break;
                    case "monthly":
                        if (!validateMonthlySchedule()) return;
                        await api("POST", "/api/v1/meetings/monthly", {
                            mentorUuid,
                            menteeUuids,
                            ...monthlyPayloadBase(),
                            sharerUserUuids: sharerPayload,
                        });
                        break;
                }
            } else if (target === "pair") {
                await loadPairingsIfNeeded();
                if (!pairTableRows.length) {
                    error = "ペアがありません。";
                    return;
                }
                if (!selectedPairingUuids.length) {
                    error = "ペアを選択してください。";
                    return;
                }
                const pairingUuids = [...new Set(selectedPairingUuids)];
                switch (schedule) {
                    case "date":
                        if (!form.scheduledAt) {
                            error = "実施予定日を入力してください。";
                            return;
                        }
                        await api("POST", "/api/v1/meetings/all", {
                            templateUuid: form.templateUuid,
                            scheduledAt: form.scheduledAt,
                            sharerUserUuids: sharerPayload,
                            pairingUuids,
                        });
                        break;
                    case "month":
                        if (!validateMonthSchedule()) return;
                        await api("POST", "/api/v1/meetings/month/pairings", {
                            ...monthPayloadBase(),
                            sharerUserUuids: sharerPayload,
                            pairingUuids,
                        });
                        break;
                    case "monthly":
                        if (!validateMonthlySchedule()) return;
                        await api("POST", "/api/v1/meetings/monthly/pairings", {
                            ...monthlyPayloadBase(),
                            sharerUserUuids: sharerPayload,
                            pairingUuids,
                        });
                        break;
                }
            } else {
                error = "対象者が不正になっています。「作成」か「ペア指定」から選択してください。";
                return;
            }
            await goto(withBase("/planning?tab=meetings"));
        } catch (e) {
            error = apiErrorMessage(e, "面談の作成に失敗しました。");
        } finally {
            submitting = false;
        }
    }
</script>

<svelte:head><title>1on1作成 - Growlink</title></svelte:head>

<main class="mx-auto w-full max-w-6xl min-w-0 p-4 md:p-8">
    <h1 class="font-display text-2xl font-semibold">1on1ミーティング作成</h1>
    <p class="mt-1 text-sm text-base-content/60">
        作成方法を選び、メンター・メンティ・テンプレートを指定します
    </p>
    <div class="mt-4 flex flex-wrap gap-2">
        <button
            type="button"
            class="btn btn-sm"
            class:btn-primary={target === "manual"}
            class:btn-outline={target !== "manual"}
            onclick={() => onTargetChange("manual")}>
            作成
        </button>
        {#if canSpecifyPair}
            <button
                type="button"
                class="btn btn-sm"
                class:btn-primary={target === "pair"}
                class:btn-outline={target !== "pair"}
                onclick={() => onTargetChange("pair")}>
                ペア指定
            </button>
        {/if}
    </div>
    <div class="mt-6 space-y-4 rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm">
        {#if error}
            <div class="alert alert-error text-sm">{error}</div>
        {/if}
        <fieldset class="fieldset">
            <legend class="fieldset-legend w-full">
                テンプレート
                <button
                    type="button"
                    class="btn btn-outline btn-xs"
                    onclick={() => (templateModalOpen = true)}>
                    テンプレートを選択
                </button>
            </legend>
            <p class="mt-2 text-sm">
                {selectedTemplate?.title || "未選択"}
            </p>
        </fieldset>
        {#if target === "pair"}
            <fieldset class="fieldset space-y-3">
                <legend class="fieldset-legend w-full">
                    ペアを選択
                    <button
                        type="button"
                        class="btn btn-outline btn-xs mt-1 w-fit"
                        disabled={pairingsLoading}
                        onclick={openPairModal}>
                        {#if pairingsLoading}読み込み中…{:else}ペアを選択{/if}
                    </button>
                </legend>
                {#if pairingsLoading && !pairingsLoaded}
                    <div class="space-y-3">
                        {#each Array(3) as _, i (i)}
                            <div class="skeleton h-10 w-full rounded-xl"></div>
                        {/each}
                    </div>
                {:else if pairingsLoaded && pairTableRows.length === 0}
                    <p class="text-sm text-base-content/50">ペアがありません</p>
                {:else if selectedPairRows.length === 0}
                    <p class="text-sm text-base-content/50">未選択</p>
                {:else}
                    <div class="overflow-x-auto overflow-hidden rounded-2xl border border-base-300">
                        <table class="table table-sm">
                            <thead>
                                <tr>
                                    <th>メンター</th>
                                    <th>部署</th>
                                    <th>メンティ</th>
                                    <th>部署</th>
                                    <th>チーム</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each selectedPairPageRows as row (row.rowKey)}
                                    {@const mentorUser = users.find(
                                        (u) => u.uuid === row.mentorUserUuid,
                                    )}
                                    {@const menteeUser = users.find(
                                        (u) => u.uuid === row.menteeUserUuid,
                                    )}
                                    <tr>
                                        <td>
                                            <span class="flex items-center gap-2">
                                                <UserIcon
                                                    uuid={row.mentorUserUuid}
                                                    text={row.mentorName}
                                                    width={28}
                                                    height={28} />
                                                {row.mentorName}
                                            </span>
                                        </td>
                                        <td>
                                            {departmentNameForUser(row.mentorUserUuid, deptMaps) ||
                                                "—"}
                                        </td>
                                        <td>
                                            <span class="flex items-center gap-2">
                                                <UserIcon
                                                    uuid={row.menteeUserUuid}
                                                    text={row.menteeName}
                                                    width={28}
                                                    height={28} />
                                                {row.menteeName}
                                            </span>
                                        </td>
                                        <td>
                                            {departmentNameForUser(row.menteeUserUuid, deptMaps) ||
                                                "—"}
                                        </td>
                                        <td>
                                            {teamNameForUser(row.menteeUserUuid, teamMaps) || "—"}
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                    {#if selectedPairRows.length > MENTEE_PAGE_SIZE}
                        <div class="join justify-end w-full flex">
                            <button
                                type="button"
                                class="btn btn-sm join-item"
                                disabled={selectedPairTablePage <= 1}
                                onclick={() =>
                                    (selectedPairTablePage = Math.max(
                                        1,
                                        selectedPairTablePage - 1,
                                    ))}>
                                前へ
                            </button>
                            <span class="btn btn-sm join-item btn-disabled pointer-events-none">
                                {selectedPairTablePage} /
                                {selectedPairPageCount}
                            </span>
                            <button
                                type="button"
                                class="btn btn-sm join-item"
                                disabled={selectedPairTablePage >= selectedPairPageCount}
                                onclick={() =>
                                    (selectedPairTablePage = Math.min(
                                        selectedPairPageCount,
                                        selectedPairTablePage + 1,
                                    ))}>
                                次へ
                            </button>
                        </div>
                    {/if}
                    <p class="text-xs text-base-content/60">
                        選択済み: {selectedPairRows.length} ペア
                    </p>
                {/if}
            </fieldset>
        {:else}
            <div class="grid items-end gap-4 grid-cols-1">
                <fieldset class="fieldset space-y-3">
                    <legend class="fieldset-legend w-full">
                        メンター
                        <button
                            type="button"
                            class="btn btn-outline btn-xs mt-1 w-fit"
                            onclick={() => (mentorModalOpen = true)}>
                            メンターを選択
                        </button>
                    </legend>
                    {#if !selectedMentorUser}
                        <p class="text-sm text-base-content/50">未選択</p>
                    {:else}
                        <div class="overflow-hidden rounded-2xl border border-base-300">
                            <table class="table table-sm">
                                <thead>
                                    <tr>
                                        <th>部署</th>
                                        <th>チーム</th>
                                        <th>氏名</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <td>
                                            {selectedMentorUser.departmentNames || "所属無し"}
                                        </td>
                                        <td>
                                            {selectedMentorUser.teamNames || ""}
                                        </td>
                                        <td>
                                            <span class="flex items-center gap-2">
                                                <UserIcon
                                                    uuid={mentorUuid}
                                                    text={selectedMentorUser.name}
                                                    width={28}
                                                    height={28} />
                                                {selectedMentorUser.name}
                                            </span>
                                        </td>
                                    </tr>
                                </tbody>
                            </table>
                        </div>
                    {/if}
                </fieldset>
                <div class="space-y-3">
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend w-full gap-2 flex-wrap">
                            <span>メンティ</span>
                            <span class="flex gap-2 items-end flex-wrap justify-end">
                                <button
                                    type="button"
                                    class="btn btn-outline btn-xs mt-1 w-fit"
                                    onclick={() => (menteeModalOpen = true)}>
                                    メンティを選択
                                </button>
                                {#if canOrgPick && orgPickDepartments.length > 0}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs"
                                        onclick={() => (departmentModalOpen = true)}>
                                        部署指定
                                    </button>
                                {/if}
                                {#if canOrgPick && orgPickTeams.length > 0}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs"
                                        onclick={() => (teamPickModalOpen = true)}>
                                        チーム指定
                                    </button>
                                {/if}
                                {#if !canOrgPick && managedTeams.length > 0}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs"
                                        onclick={() => (managedTeamModalOpen = true)}>
                                        管理チーム選択
                                    </button>
                                {/if}
                            </span>
                        </legend>
                    </fieldset>
                </div>
                <div class="flex flex-col gap-3 w-full">
                    {#if selectedMenteeRows.length === 0}
                        <p class="text-sm text-base-content/50">未選択</p>
                    {:else}
                        <div class="overflow-hidden rounded-2xl border border-base-300">
                            <table class="table table-sm">
                                <thead>
                                    <tr>
                                        <th>部署</th>
                                        <th>チーム</th>
                                        <th>氏名</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {#each selectedMenteePageRows as u (u.uuid)}
                                        <tr>
                                            <td>
                                                {u.departmentNames || "所属無し"}
                                            </td>
                                            <td>
                                                {u.teamNames || ""}
                                            </td>
                                            <td>
                                                <span class="flex items-center gap-2">
                                                    <UserIcon
                                                        uuid={u.uuid}
                                                        text={u.name}
                                                        width={28}
                                                        height={28} />
                                                    {u.name}
                                                </span>
                                            </td>
                                        </tr>
                                    {/each}
                                </tbody>
                            </table>
                        </div>
                        {#if selectedMenteeRows.length > MENTEE_PAGE_SIZE}
                            <div class="join justify-end w-full flex">
                                <button
                                    type="button"
                                    class="btn btn-sm join-item"
                                    disabled={selectedMenteeTablePage <= 1}
                                    onclick={() =>
                                        (selectedMenteeTablePage = Math.max(
                                            1,
                                            selectedMenteeTablePage - 1,
                                        ))}>
                                    前へ
                                </button>
                                <span class="btn btn-sm join-item btn-disabled pointer-events-none">
                                    {selectedMenteeTablePage} /
                                    {selectedMenteePageCount}
                                </span>
                                <button
                                    type="button"
                                    class="btn btn-sm join-item"
                                    disabled={selectedMenteeTablePage >= selectedMenteePageCount}
                                    onclick={() =>
                                        (selectedMenteeTablePage = Math.min(
                                            selectedMenteePageCount,
                                            selectedMenteeTablePage + 1,
                                        ))}>
                                    次へ
                                </button>
                            </div>
                        {/if}
                    {/if}
                </div>
            </div>
        {/if}
        <fieldset class="fieldset space-y-3">
            <legend class="fieldset-legend w-full">
                共有者（任意）
                <button
                    type="button"
                    class="btn btn-outline btn-xs mt-1 w-fit"
                    onclick={() => (sharerModalOpen = true)}>
                    共有者を選択
                </button>
            </legend>
            {#if selectedSharerRows.length === 0}
                <p class="text-sm text-base-content/50">未選択</p>
            {:else}
                <div class="overflow-hidden rounded-2xl border border-base-300">
                    <table class="table table-sm">
                        <thead>
                            <tr>
                                <th>部署</th>
                                <th>氏名</th>
                            </tr>
                        </thead>
                        <tbody>
                            {#each selectedSharerPageRows as u (u.uuid)}
                                <tr>
                                    <td>{u.departmentNames || "所属無し"}</td>
                                    <td>
                                        <span class="flex items-center gap-2">
                                            <UserIcon
                                                uuid={u.uuid}
                                                text={u.name}
                                                width={28}
                                                height={28} />
                                            {u.name}
                                        </span>
                                    </td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
                {#if selectedSharerRows.length > MENTEE_PAGE_SIZE}
                    <div class="join justify-end w-full flex">
                        <button
                            type="button"
                            class="btn btn-sm join-item"
                            disabled={selectedSharerTablePage <= 1}
                            onclick={() =>
                                (selectedSharerTablePage = Math.max(
                                    1,
                                    selectedSharerTablePage - 1,
                                ))}>
                            前へ
                        </button>
                        <span class="btn btn-sm join-item btn-disabled pointer-events-none">
                            {selectedSharerTablePage} /
                            {selectedSharerPageCount}
                        </span>
                        <button
                            type="button"
                            class="btn btn-sm join-item"
                            disabled={selectedSharerTablePage >= selectedSharerPageCount}
                            onclick={() =>
                                (selectedSharerTablePage = Math.min(
                                    selectedSharerPageCount,
                                    selectedSharerTablePage + 1,
                                ))}>
                            次へ
                        </button>
                    </div>
                {/if}
                <p class="text-xs text-base-content/60">
                    選択済み: {selectedSharerRows.length} 人
                </p>
            {/if}
        </fieldset>
        <section class="rounded-2xl border border-base-300 bg-base-200/30 p-4 space-y-4">
            <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <span class="label font-medium">日程</span>
                <div class="join">
                    <button
                        type="button"
                        class="btn btn-sm join-item"
                        class:btn-primary={schedule === "date"}
                        class:btn-outline={schedule !== "date"}
                        onclick={() => onScheduleChange("date")}>
                        日付指定
                    </button>
                    <button
                        type="button"
                        class="btn btn-sm join-item"
                        class:btn-primary={schedule === "month"}
                        class:btn-outline={schedule !== "month"}
                        onclick={() => onScheduleChange("month")}>
                        年月指定
                    </button>
                    <button
                        type="button"
                        class="btn btn-sm join-item"
                        class:btn-primary={schedule === "monthly"}
                        class:btn-outline={schedule !== "monthly"}
                        onclick={() => onScheduleChange("monthly")}>
                        繰り返し
                    </button>
                </div>
            </div>

            {#if schedule === "date"}
                <fieldset class="fieldset w-full">
                    <legend class="fieldset-legend">実施予定日</legend>
                    <input
                        class="input mt-1 w-full"
                        type="date"
                        bind:value={form.scheduledAt}
                        aria-label="実施予定日" />
                </fieldset>
            {:else if schedule === "month"}
                <div class="grid gap-4 grid-cols-2 xs:grid-cols-1">
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">年月（から）</legend>
                        <input
                            class="input mt-1 w-full"
                            type="month"
                            bind:value={form.fromMonth}
                            aria-label="年月（から）" />
                    </fieldset>
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">年月（まで）</legend>
                        <input
                            class="input mt-1 w-full"
                            type="month"
                            bind:value={form.toMonth}
                            aria-label="年月（まで）" />
                    </fieldset>
                </div>
            {:else}
                <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">年月（から）</legend>
                        <input
                            class="input mt-1"
                            type="month"
                            bind:value={form.fromMonth}
                            aria-label="年月（から）" />
                    </fieldset>
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">年月（まで）</legend>
                        <input
                            class="input mt-1"
                            type="month"
                            bind:value={form.toMonth}
                            aria-label="年月（まで）" />
                    </fieldset>
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">実施週</legend>
                        <select
                            class="select mt-1 cursor-pointer"
                            bind:value={form.week}
                            aria-label="実施週">
                            <option value={1}>第1週</option>
                            <option value={2}>第2週</option>
                            <option value={3}>第3週</option>
                            <option value={4}>第4週</option>
                            <option value={5}>第5週</option>
                        </select>
                    </fieldset>
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">曜日</legend>
                        <select
                            class="select mt-1 cursor-pointer"
                            bind:value={form.weekday}
                            aria-label="曜日">
                            <option value={1}>月曜</option>
                            <option value={2}>火曜</option>
                            <option value={3}>水曜</option>
                            <option value={4}>木曜</option>
                            <option value={5}>金曜</option>
                        </select>
                    </fieldset>
                </div>
            {/if}
        </section>
        <div class="flex flex-wrap justify-end gap-2 pt-2">
            <a href={withBase("/planning?tab=meetings")} class="btn btn-ghost btn-outline">
                戻る
            </a>
            <button type="button" class="btn btn-primary" disabled={submitting} onclick={submit}>
                {submitLabel()}
            </button>
        </div>
    </div>
</main>

<TemplateSelectModal
    class="min-h-[60vh]"
    open={templateModalOpen}
    {templates}
    selectedUuid={form.templateUuid}
    onApply={(uuid) => {
        form.templateUuid = uuid;
        templateModalOpen = false;
    }}
    onClose={() => {
        templateModalOpen = false;
    }} />

<UserSelectModal
    class="min-h-[60vh]"
    open={mentorModalOpen}
    title="メンターを選択"
    multiple={false}
    {users}
    {departments}
    {teams}
    selectedUuids={mentorUuid ? [mentorUuid] : []}
    pickRootId="meeting-new-mentor-name"
    onApply={(uuids) => {
        mentorUuid = uuids[0] ?? "";
        mentorModalOpen = false;
    }}
    onClose={() => {
        mentorModalOpen = false;
    }} />

<UserSelectModal
    class="min-h-[60vh]"
    open={menteeModalOpen}
    title="メンティを選択"
    users={pickableUsers}
    {departments}
    {teams}
    selectedUuids={menteeUuids}
    pickRootId="meeting-new-mentee-name"
    onApply={(uuids) => {
        menteeUuids = uuids;
        menteeModalOpen = false;
    }}
    onClose={() => {
        menteeModalOpen = false;
    }} />

<UserSelectModal
    class="min-h-[60vh]"
    open={sharerModalOpen}
    title="共有者を選択"
    users={target === "pair" ? users : pickableUsers}
    {departments}
    {teams}
    selectedUuids={sharerUserUuids}
    pickRootId="meeting-new-sharer-name"
    onApply={(uuids) => {
        sharerUserUuids = uuids;
        sharerModalOpen = false;
    }}
    onClose={() => {
        sharerModalOpen = false;
    }} />

<PairSelectModal
    class="min-h-[60vh]"
    open={pairModalOpen}
    rows={pairTableRows}
    {users}
    {departments}
    {teams}
    selectedUuids={selectedPairingUuids}
    pickRootId="meeting-new-pair-name"
    onApply={(uuids) => {
        selectedPairingUuids = uuids;
        pairModalOpen = false;
    }}
    onClose={() => {
        pairModalOpen = false;
    }} />

<dialog class="modal" class:modal-open={departmentModalOpen}>
    <div class="modal-box flex min-h-80 max-h-[85vh] max-w-lg flex-col overflow-hidden!">
        <h3 class="text-lg font-bold shrink-0">部署指定</h3>
        <p class="mt-1 text-sm text-base-content/60">
            部署を選ぶと、その所属ユーザがメンティに追加されます。
        </p>
        <div class="mt-4">
            <SearchableSelect
                pickRootId="meeting-new-department"
                items={orgPickDepartments}
                bind:value={departmentPickValue}
                labelOf={departmentLabelOf}
                placeholder="部署名で検索"
                clearOnSelect={true}
                onSelect={pickDepartmentFromSelect} />
        </div>
        <div class="modal-action">
            <button type="button" class="btn" onclick={() => (departmentModalOpen = false)}>
                閉じる
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" aria-label="閉じる" onclick={() => (departmentModalOpen = false)}
        ></button>
    </form>
</dialog>

<dialog class="modal" class:modal-open={teamPickModalOpen}>
    <div class="modal-box flex min-h-80 max-h-[85vh] max-w-lg flex-col overflow-hidden!">
        <h3 class="text-lg font-bold shrink-0">チーム指定</h3>
        <p class="mt-1 text-sm text-base-content/60">
            チームを選ぶと、そのメンバーがメンティに追加されます。
        </p>
        <div class="mt-4">
            <SearchableSelect
                pickRootId="meeting-new-team"
                items={orgPickTeams}
                bind:value={teamPickValue}
                labelOf={managedTeamLabelOf}
                placeholder="チーム名で検索"
                clearOnSelect={true}
                onSelect={pickTeamFromSelect} />
        </div>
        <div class="modal-action">
            <button type="button" class="btn" onclick={() => (teamPickModalOpen = false)}>
                閉じる
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" aria-label="閉じる" onclick={() => (teamPickModalOpen = false)}
        ></button>
    </form>
</dialog>

<dialog class="modal" class:modal-open={managedTeamModalOpen}>
    <div class="modal-box flex min-h-80 max-h-[85vh] max-w-lg flex-col overflow-hidden!">
        <h3 class="text-lg font-bold shrink-0">管理チーム選択</h3>
        <p class="mt-1 text-sm text-base-content/60">
            あなたがリーダーのチームを選ぶと、そのメンバーがメンティに追加されます。
        </p>
        <div class="mt-4">
            <SearchableSelect
                pickRootId="meeting-new-managed-team"
                items={managedTeams}
                bind:value={managedTeamPickValue}
                labelOf={managedTeamLabelOf}
                placeholder="チーム名で検索"
                clearOnSelect={true}
                onSelect={pickManagedTeamFromSelect} />
        </div>
        <div class="modal-action">
            <button type="button" class="btn" onclick={() => (managedTeamModalOpen = false)}>
                閉じる
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" aria-label="閉じる" onclick={() => (managedTeamModalOpen = false)}
        ></button>
    </form>
</dialog>
