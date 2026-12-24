<script lang="ts">
    import { onMount } from "svelte";
    import { api, apiGetCached } from "#lib/api";
    import MultiCheckSelect from "#lib/components/MultiCheckSelect.svelte";
    import { ChevronRight, ChevronDown } from "@lucide/svelte";
    import { showToast } from "#lib/toast";
    import { statusBadge, statusLabel } from "#lib/status";
    import TemplateSelectModal, {
        type TemplatePickerTemplate,
    } from "#lib/components/TemplateSelectModal.svelte";
    import SharerSelectModal from "#lib/components/SharerSelectModal.svelte";
    import {
        buildUserDepartmentMaps,
        departmentNameForUser,
        type PlanningDirectoryUser,
    } from "#lib/planning-directory";
    import {
        buildMeetingsAllQuery,
        lastPageForTotal,
        visiblePageNumbers,
        type MeetingsPageResponse,
        type MeetingListQuery,
    } from "#lib/planning-meetings-pager";
    import { sortIndicator, type SortDir } from "#lib/list-sort";
    import { goto } from "$app/navigation";
    import { withBase } from "#lib/path";
    import UserIcon from "#lib/components/UserIcon.svelte";
    import { loadAvatarIcons } from "#lib/avatar-icons";
    import UserStatusBadge from "#lib/components/UserStatusBadge.svelte";
    import { meetingListDateLabel } from "#lib/meeting-helpers";

    type Meeting = {
        uuid: string;
        status: number;
        scheduledAt?: string;
        scheduledAtString?: string;
        implementedAt?: string;
        implementedAtString?: string;
        template?: { title?: string };
        pairing?: {
            mentor?: {
                uuid?: string;
                name?: string;
                suspended?: boolean;
                deleted?: boolean;
            };
            mentee?: {
                uuid?: string;
                name?: string;
                suspended?: boolean;
                deleted?: boolean;
            };
        };
    };

    const PAGE_SIZE = 20;
    const STATUS_PENDING = 1;
    const STATUS_DRAFT = 2;
    const STATUS_DONE = 3;

    type SelectedMeeting = { uuid: string; status: number };
    type DirectoryTeam = {
        uuid: string;
        name: string;
        departmentUuid: string;
    };

    let directoryUsers = $state<PlanningDirectoryUser[]>([]);
    let departments = $state<{ uuid: string; name: string }[]>([]);
    let teams = $state<DirectoryTeam[]>([]);
    let templates = $state<TemplatePickerTemplate[]>([]);

    let selectedMeetings = $state<SelectedMeeting[]>([]);
    let templateModalOpen = $state(false);
    let sharerModalOpen = $state(false);
    let dateModalOpen = $state(false);
    let bulkDeleteOpen = $state(false);
    let bulkDateValue = $state("");
    let bulkApplying = $state(false);

    let filterMentorUuids = $state<string[]>([]);
    let filterMenteeUuids = $state<string[]>([]);
    let filterDeptUuids = $state<string[]>([]);
    let filterStatus = $state("");
    let filterDateFrom = $state("");
    let filterDateTo = $state("");
    let includeDeleted = $state(false);
    let dateDir = $state<SortDir>("desc");

    let currentPage = $state(1);
    let total = $state(0);
    let pageCache = $state<Map<number, Meeting[]>>(new Map());
    let listLoading = $state(false);
    let loadGeneration = 0;

    let deptMaps = $derived(buildUserDepartmentMaps(directoryUsers));

    const meetingRow =
        "grid grid-cols-12 lg:grid-cols-16 items-center *:min-w-0 *:overflow-hidden *:px-2 lg:*:px-3";

    let displayedMeetings = $derived(pageCache.get(currentPage) ?? []);
    let lastPage = $derived(lastPageForTotal(total, PAGE_SIZE));
    let pagerPages = $derived(visiblePageNumbers(currentPage, lastPage));

    let canBulkAction = $derived(selectedMeetings.length > 0);
    let selectedUuids = $derived(selectedMeetings.map((m) => m.uuid));
    let canBulkTemplate = $derived(
        canBulkAction && selectedMeetings.every((m) => m.status === STATUS_PENDING),
    );
    let canBulkDelete = $derived(
        canBulkAction &&
            selectedMeetings.every((m) => m.status === STATUS_PENDING || m.status === STATUS_DRAFT),
    );
    let canBulkImplementDate = $derived(
        canBulkAction && selectedMeetings.every((m) => m.status !== STATUS_DONE),
    );
    let pageAllSelected = $derived(
        displayedMeetings.length > 0 && displayedMeetings.every((m) => isMeetingSelected(m.uuid)),
    );

    function isMeetingSelected(uuid: string) {
        return selectedMeetings.some((m) => m.uuid === uuid);
    }

    function toggleMeetingSelection(m: Meeting, checked: boolean) {
        if (checked) {
            if (isMeetingSelected(m.uuid)) return;
            selectedMeetings = [...selectedMeetings, { uuid: m.uuid, status: m.status }];
            return;
        }
        selectedMeetings = selectedMeetings.filter((x) => x.uuid !== m.uuid);
    }

    function togglePageSelection() {
        if (pageAllSelected) {
            const onPage = new Set(displayedMeetings.map((m) => m.uuid));
            selectedMeetings = selectedMeetings.filter((m) => !onPage.has(m.uuid));
            return;
        }
        const next = [...selectedMeetings];
        const have = new Set(next.map((m) => m.uuid));
        for (let i = 0; i < displayedMeetings.length; i++) {
            const row = displayedMeetings[i];
            if (have.has(row.uuid)) continue;
            next.push({ uuid: row.uuid, status: row.status });
            have.add(row.uuid);
        }
        selectedMeetings = next;
    }

    async function ensureTemplates() {
        if (templates.length > 0) return;
        templates = await apiGetCached<TemplatePickerTemplate[]>("/api/v1/templates");
    }

    async function openBulkTemplate() {
        if (!canBulkTemplate) return;
        await ensureTemplates();
        templateModalOpen = true;
    }

    function openBulkSharer() {
        if (!canBulkAction) return;
        sharerModalOpen = true;
    }

    function openBulkDate() {
        if (!canBulkImplementDate) return;
        bulkDateValue = "";
        dateModalOpen = true;
    }

    function askBulkDelete() {
        if (!canBulkDelete) return;
        bulkDeleteOpen = true;
    }

    async function afterBulkSuccess(message: string) {
        selectedMeetings = [];
        showToast(message);
        await reloadFromPageOne();
    }

    async function applyBulkTemplate(templateUuid: string) {
        bulkApplying = true;
        templateModalOpen = false;
        try {
            await api("POST", "/api/v1/meetings/bulk/template", {
                meetingUuids: selectedUuids,
                templateUuid,
            });
            await afterBulkSuccess("テンプレートを変更しました");
        } catch {
            showToast("テンプレートの変更に失敗しました", "error");
        } finally {
            bulkApplying = false;
        }
    }

    async function applyBulkSharers(sharerUserUuids: string[]) {
        bulkApplying = true;
        sharerModalOpen = false;
        try {
            await api("POST", "/api/v1/meetings/bulk/sharers", {
                meetingUuids: selectedUuids,
                sharerUserUuids,
            });
            await afterBulkSuccess("共有者を変更しました");
        } catch {
            showToast("共有者の変更に失敗しました", "error");
        } finally {
            bulkApplying = false;
        }
    }

    async function applyBulkDate() {
        if (!bulkDateValue.trim()) {
            showToast("実施予定日を選択してください", "error");
            return;
        }
        bulkApplying = true;
        dateModalOpen = false;
        try {
            await api("POST", "/api/v1/meetings/bulk/scheduled-at", {
                meetingUuids: selectedUuids,
                scheduledAt: bulkDateValue,
            });
            await afterBulkSuccess("実施予定日を変更しました");
        } catch {
            showToast("実施予定日の変更に失敗しました", "error");
        } finally {
            bulkApplying = false;
        }
    }

    async function confirmBulkDelete() {
        bulkApplying = true;
        bulkDeleteOpen = false;
        try {
            await api("POST", "/api/v1/meetings/bulk/delete", {
                meetingUuids: selectedUuids,
            });
            const n = selectedUuids.length;
            await afterBulkSuccess(n === 1 ? "面談を削除しました" : `${n} 件の面談を削除しました`);
        } catch {
            showToast("面談の削除に失敗しました", "error");
        } finally {
            bulkApplying = false;
        }
    }

    function listQuery(page: number): MeetingListQuery {
        return {
            page,
            dir: dateDir,
            mentorUuids: filterMentorUuids,
            menteeUuids: filterMenteeUuids,
            departmentUuids: filterDeptUuids,
            status: filterStatus,
            from: filterDateFrom,
            to: filterDateTo,
            deleted: includeDeleted,
        };
    }

    function trimCache(around: number) {
        const next = new Map<number, Meeting[]>();
        for (const p of [around - 1, around, around + 1]) {
            const rows = pageCache.get(p);
            if (p >= 1 && rows) next.set(p, rows);
        }
        pageCache = next;
    }

    async function fetchPage(page: number, gen: number): Promise<MeetingsPageResponse | null> {
        const qs = buildMeetingsAllQuery(listQuery(page));
        try {
            const res = await api<MeetingsPageResponse>("GET", `/api/v1/meetings/all?${qs}`);
            if (gen !== loadGeneration) return null;
            return res;
        } catch {
            if (gen !== loadGeneration) return null;
            return null;
        }
    }

    async function storePage(page: number, gen: number) {
        const res = await fetchPage(page, gen);
        if (!res || gen !== loadGeneration) return;
        total = res.total;
        const next = new Map(pageCache);
        next.set(page, res.items as Meeting[]);
        pageCache = next;
    }

    async function prefetchNeighbors(page: number, gen: number) {
        const last = lastPageForTotal(total, PAGE_SIZE);
        const tasks: Promise<void>[] = [];
        if (page > 1) tasks.push(storePage(page - 1, gen));
        if (page < last) tasks.push(storePage(page + 1, gen));
        await Promise.all(tasks);
        if (gen !== loadGeneration) return;
        trimCache(page);
    }

    async function goToPage(page: number) {
        if (page < 1 || page > lastPageForTotal(total, PAGE_SIZE)) return;
        const gen = ++loadGeneration;
        const cached = pageCache.get(page);
        if (cached) {
            currentPage = page;
            void prefetchNeighbors(page, gen);
            return;
        }
        listLoading = true;
        currentPage = page;
        await storePage(page, gen);
        listLoading = false;
        if (gen !== loadGeneration) return;
        await prefetchNeighbors(page, gen);
    }

    async function reloadFromPageOne() {
        const gen = ++loadGeneration;
        pageCache = new Map();
        currentPage = 1;
        listLoading = true;
        await storePage(1, gen);
        listLoading = false;
        if (gen !== loadGeneration) return;
        await prefetchNeighbors(1, gen);
    }

    function toggleDateDir() {
        dateDir = dateDir === "asc" ? "desc" : "asc";
        void reloadFromPageOne();
    }

    let filterSignature = $derived(
        JSON.stringify({
            filterMentorUuids,
            filterMenteeUuids,
            filterDeptUuids,
            filterStatus,
            filterDateFrom,
            filterDateTo,
            includeDeleted,
        }),
    );
    let filterSignatureMounted = "";

    $effect(() => {
        const sig = filterSignature;
        if (filterSignatureMounted === "") return;
        if (sig === filterSignatureMounted) return;
        filterSignatureMounted = sig;
        void reloadFromPageOne();
    });

    $effect(() => {
        const uuids: string[] = [];
        for (let idx = 0; idx < displayedMeetings.length; idx++) {
            const m = displayedMeetings[idx];
            if (m.pairing?.mentor?.uuid) uuids.push(m.pairing.mentor.uuid);
            if (m.pairing?.mentee?.uuid) uuids.push(m.pairing.mentee.uuid);
        }
        void loadAvatarIcons(uuids);
    });

    function userOptionLabel(u: PlanningDirectoryUser) {
        return `${u.name} (${u.email})`;
    }

    function departmentOptionLabel(d: { uuid: string; name: string }) {
        return d.name;
    }

    onMount(async () => {
        const dir = await apiGetCached<{
            users?: PlanningDirectoryUser[];
            departments?: { uuid: string; name: string }[];
            teams?: DirectoryTeam[];
        }>("/api/v1/planning/directory");
        directoryUsers = dir.users || [];
        departments = dir.departments || [];
        teams = (dir.teams || []).map((t) => ({
            uuid: t.uuid,
            name: t.name,
            departmentUuid: t.departmentUuid,
        }));
        filterSignatureMounted = filterSignature;
        await reloadFromPageOne();
    });
</script>

<svelte:window
    onkeydown={(e: KeyboardEvent) => {
        if (e.key !== "Escape") return;
        bulkDeleteOpen = false;
        if (!templateModalOpen && !sharerModalOpen) dateModalOpen = false;
    }} />

<svelte:head><title>全ての面談 - Growlink</title></svelte:head>

<div class="mt-4 grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
    <fieldset class="fieldset">
        <legend class="fieldset-legend">メンティ</legend>
        <MultiCheckSelect
            pickRootId="meeting-list-mentee"
            items={directoryUsers}
            enableLabelTip={true}
            minWidth={300}
            maxWidth={300}
            bind:selectedUuids={filterMenteeUuids}
            labelOf={userOptionLabel}
            placeholder="すべて" />
    </fieldset>
    <fieldset class="fieldset">
        <legend class="fieldset-legend">メンター</legend>
        <MultiCheckSelect
            pickRootId="meeting-list-mentor"
            items={directoryUsers}
            enableLabelTip={true}
            minWidth={300}
            maxWidth={300}
            bind:selectedUuids={filterMentorUuids}
            labelOf={userOptionLabel}
            placeholder="すべて" />
    </fieldset>
    <fieldset class="fieldset">
        <legend class="fieldset-legend">部署</legend>
        <MultiCheckSelect
            pickRootId="meeting-list-dept"
            items={departments}
            enableLabelTip={true}
            minWidth={300}
            maxWidth={300}
            bind:selectedUuids={filterDeptUuids}
            labelOf={departmentOptionLabel}
            placeholder="すべて" />
    </fieldset>
    <div class="grid grid-cols-7 gap-2 sm:col-span-3 items-end">
        <fieldset class="fieldset">
            <legend class="fieldset-legend">状態</legend>
            <select
                class="select select-sm cursor-pointer"
                bind:value={filterStatus}
                aria-label="状態">
                <option value="">すべて</option>
                <option value="1">未着手</option>
                <option value="2">下書き</option>
                <option value="4">提出済み</option>
                <option value="3">完了</option>
            </select>
        </fieldset>
        <fieldset class="fieldset col-span-2">
            <legend class="fieldset-legend">実施日（から）</legend>
            <input
                type="date"
                class="input input-sm"
                bind:value={filterDateFrom}
                aria-label="実施日（から）" />
        </fieldset>
        <fieldset class="fieldset col-span-2">
            <legend class="fieldset-legend">実施日（まで）</legend>
            <input
                type="date"
                class="input input-sm"
                bind:value={filterDateTo}
                aria-label="実施日（まで）" />
        </fieldset>
        <label class="fieldset cursor-pointer flex flex-col gap-1 h-12 items-center">
            <span class="label text-xs">削除済表示</span>
            <input
                type="checkbox"
                class="checkbox checkbox-sm self-center"
                bind:checked={includeDeleted} />
        </label>
        <div>
            <div class="dropdown dropdown-end">
                <button
                    type="button"
                    tabindex="0"
                    class="btn btn-outline btn-sm gap-1 shrink-0"
                    disabled={!canBulkAction || bulkApplying}>
                    操作
                    <ChevronDown class="h-4 w-4 opacity-60" />
                </button>
                <ul
                    role="menu"
                    tabindex="0"
                    class="menu dropdown-content z-50 mt-2 w-44 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg">
                    <li>
                        <button
                            type="button"
                            disabled={!canBulkTemplate}
                            onclick={openBulkTemplate}>
                            テンプレート変更
                        </button>
                    </li>
                    <li>
                        <button type="button" disabled={!canBulkAction} onclick={openBulkSharer}>
                            共有者変更
                        </button>
                    </li>
                    <li>
                        <button
                            type="button"
                            disabled={!canBulkImplementDate}
                            onclick={openBulkDate}>
                            実施予定日変更
                        </button>
                    </li>
                    <li>
                        <button
                            type="button"
                            class="text-error"
                            disabled={!canBulkDelete}
                            onclick={askBulkDelete}>
                            削除
                        </button>
                    </li>
                </ul>
            </div>
        </div>
    </div>
</div>

<div class="mt-4 overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm">
    {#if listLoading && displayedMeetings.length === 0}
        <div class="p-12 text-center text-sm text-base-content/50">読み込み中…</div>
    {:else if total === 0}
        <div class="p-12 text-center text-sm text-base-content/50">該当する面談がありません</div>
    {:else}
        <table class="table w-full max-h-full block! [&_thead]:contents [&_tbody]:contents">
            <thead>
                <tr class="bg-base-100 text-base-content/70 {meetingRow}">
                    <th class="col-span-1">
                        <input
                            type="checkbox"
                            class="checkbox checkbox-sm"
                            checked={pageAllSelected}
                            aria-label="ページ内をすべて選択"
                            onclick={(e) => {
                                e.stopPropagation();
                                togglePageSelection();
                            }} />
                    </th>
                    <th class="font-semibold hidden md:block md:col-span-3 lg:col-span-3">部署</th>
                    <th class="font-semibold col-span-3 md:col-span-2 lg:col-span-3">メンティ</th>
                    <th class="font-semibold col-span-3 md:col-span-2 lg:col-span-3">メンター</th>
                    <th class="font-semibold hidden lg:block lg:col-span-2">テンプレート</th>
                    <th class="font-semibold col-span-1">状態</th>
                    <th class="col-span-3 md:col-span-2 lg:col-span-2">
                        <button
                            type="button"
                            class="font-semibold hover:text-primary cursor-pointer text-left"
                            onclick={toggleDateDir}>
                            実施(予定)日{sortIndicator("date", "date", dateDir)}
                        </button>
                    </th>
                    <th class="col-span-1 flex justify-end"></th>
                </tr>
            </thead>
            <tbody>
                {#each displayedMeetings as m (m.uuid)}
                    <tr
                        class="hover:bg-base-200/40 cursor-pointer {meetingRow}"
                        onclick={() => goto(withBase("/meetings/" + m.uuid))}>
                        <td class="col-span-1" onclick={(e) => e.stopPropagation()}>
                            <input
                                type="checkbox"
                                class="checkbox checkbox-sm"
                                checked={isMeetingSelected(m.uuid)}
                                aria-label="選択"
                                onclick={(e) => {
                                    e.stopPropagation();
                                    toggleMeetingSelection(
                                        m,
                                        (e.currentTarget as HTMLInputElement).checked,
                                    );
                                }} />
                        </td>
                        <td class="text-sm hidden md:block md:col-span-3 lg:col-span-3">
                            <span class="line-clamp-1">
                                {departmentNameForUser(m.pairing?.mentee?.uuid, deptMaps)}
                            </span>
                        </td>
                        <td class="col-span-3 md:col-span-2 lg:col-span-3 py-2">
                            <span class="flex gap-2 items-center">
                                <span class="hidden sm:inline-flex shrink-0">
                                    <UserIcon
                                        uuid={m.pairing?.mentee?.uuid}
                                        text={m.pairing?.mentee?.name}
                                        width={28}
                                        height={28} />
                                </span>
                                <span class="line-clamp-1 min-w-0">{m.pairing?.mentee?.name}</span>
                                {#if m.pairing?.mentee?.deleted}
                                    <UserStatusBadge status={"deleted"} badgeCss="shrinkg-0" />
                                {:else if m.pairing?.mentee?.suspended}
                                    <UserStatusBadge status={"suspended"} badgeCss="shrinkg-0" />
                                {/if}
                            </span>
                        </td>
                        <td class="col-span-3 md:col-span-2 lg:col-span-3 py-2">
                            <span class="flex gap-2 items-center">
                                <span class="hidden sm:inline-flex shrink-0">
                                    <UserIcon
                                        uuid={m.pairing?.mentor?.uuid}
                                        text={m.pairing?.mentor?.name}
                                        width={28}
                                        height={28} />
                                </span>
                                <span class="line-clamp-1 min-w-0">{m.pairing?.mentor?.name}</span>
                                {#if m.pairing?.mentor?.deleted}
                                    <UserStatusBadge status={"deleted"} badgeCss="shrinkg-0" />
                                {:else if m.pairing?.mentor?.suspended}
                                    <UserStatusBadge status={"suspended"} badgeCss="shrinkg-0" />
                                {/if}
                            </span>
                        </td>
                        <td class="hidden lg:block lg:col-span-2">
                            <span class="line-clamp-1">{m.template?.title || "-"}</span>
                        </td>
                        <td class="col-span-1">
                            <span class="badge badge-sm whitespace-nowrap {statusBadge(m.status)}">
                                {statusLabel(m.status)}
                            </span>
                        </td>
                        <td class="col-span-3 md:col-span-2 lg:col-span-2 text-sm">
                            <span class="line-clamp-1">{meetingListDateLabel(m)}</span>
                        </td>
                        <td class="col-span-1 flex justify-end">
                            <ChevronRight aria-hidden="true" />
                        </td>
                    </tr>
                {/each}
            </tbody>
        </table>
    {/if}
</div>

{#if total > 0}
    <div class="mt-4 flex flex-wrap items-center justify-center gap-2 text-sm">
        <button
            type="button"
            class="btn btn-sm btn-ghost"
            disabled={currentPage <= 1}
            onclick={() => goToPage(currentPage - 1)}>
            前へ
        </button>
        {#each pagerPages.entries() as [idx, p] (typeof p === "number" ? p : `e-${p}-${idx}`)}
            {#if p === "ellipsis"}
                <span class="px-1 w-8 text-base-content/50">…</span>
            {:else}
                <button
                    type="button"
                    class="btn btn-sm {p === currentPage ? 'btn-primary' : 'btn-ghost'}"
                    onclick={() => goToPage(p)}>
                    {p}
                </button>
            {/if}
        {/each}
        <button
            type="button"
            class="btn btn-sm btn-ghost"
            disabled={currentPage >= lastPage}
            onclick={() => goToPage(currentPage + 1)}>
            次へ
        </button>
        <span class="ml-2 text-base-content/60">全 {total} 件</span>
    </div>
{/if}

<TemplateSelectModal
    open={templateModalOpen}
    {templates}
    selectedUuid=""
    onApply={(uuid) => void applyBulkTemplate(uuid)}
    onClose={() => {
        templateModalOpen = false;
    }} />

<SharerSelectModal
    open={sharerModalOpen}
    title="共有者を選択"
    users={directoryUsers}
    {departments}
    {teams}
    selectedUuids={[]}
    pickRootId="meeting-list-sharer"
    onApply={(uuids) => void applyBulkSharers(uuids)}
    onClose={() => {
        sharerModalOpen = false;
    }} />

<dialog class="modal" class:modal-open={dateModalOpen}>
    <div class="modal-box">
        <h3 class="font-bold text-lg">実施日を変更</h3>
        <fieldset class="fieldset mt-4">
            <legend class="fieldset-legend">実施日</legend>
            <input type="date" class="input" bind:value={bulkDateValue} aria-label="実施日" />
        </fieldset>
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={() => (dateModalOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={bulkApplying}
                onclick={() => void applyBulkDate()}>
                適用
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={() => (dateModalOpen = false)}> close </button>
    </form>
</dialog>

<dialog class="modal" class:modal-open={bulkDeleteOpen}>
    <div class="modal-box">
        <h3 class="font-bold text-lg">
            選択した {selectedMeetings.length} 件の面談を削除しますか？
        </h3>
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={() => (bulkDeleteOpen = false)}>
                いいえ
            </button>
            <button
                type="button"
                class="btn btn-error"
                disabled={bulkApplying}
                onclick={() => void confirmBulkDelete()}>
                はい
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={() => (bulkDeleteOpen = false)}> close </button>
    </form>
</dialog>
