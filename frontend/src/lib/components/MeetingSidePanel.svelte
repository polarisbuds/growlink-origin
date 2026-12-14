<script lang="ts">
    import { api } from "$lib/api";
    import { showToast } from "$lib/toast";
    import { type MeetingUserRef, userStatus } from "$lib/meeting-helpers";
    import {
        buildUserDepartmentMaps,
        type PlanningDirectoryUser,
    } from "$lib/planning-directory";
    import SharerSelectModal from "$lib/components/SharerSelectModal.svelte";
    import WorkspacePerson from "$lib/components/WorkspacePerson.svelte";
    import UserStatusBadge from "$lib/components/UserStatusBadge.svelte";
    import PanelRightClose from "lucide-svelte/icons/panel-right-close";
    import PanelRightOpen from "lucide-svelte/icons/panel-right-open";
    import { untrack } from "svelte";

    type DirectoryTeam = {
        uuid: string;
        name: string;
        departmentUuid: string;
    };

    let {
        open = $bindable(true),
        uuid,
        implementedDate = $bindable(""),
        mentor,
        mentee,
        sharers = $bindable([] as MeetingUserRef[]),
        canEditSharers = false,
        canEditImplementedDate = false,
        statusIsDone = false,
    }: {
        open?: boolean;
        uuid: string | undefined;
        implementedDate?: string;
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
        sharers?: MeetingUserRef[];
        canEditSharers?: boolean;
        canEditImplementedDate?: boolean;
        statusIsDone?: boolean;
    } = $props();

    let sharerModalOpen = $state(false);
    let directoryLoaded = $state(false);
    let directoryUsers = $state<PlanningDirectoryUser[]>([]);
    let departments = $state<{ uuid: string; name: string }[]>([]);
    let teams = $state<DirectoryTeam[]>([]);
    let applyingSharers = $state(false);
    let savingImplementedDate = $state(false);
    let savedImplementedDate = $state("");

    let sharerUserUuids = $derived(
        (sharers || []).map((s) => s.uuid).filter((id): id is string => !!id),
    );

    let implementedDateUnchanged = $derived(
        implementedDate === savedImplementedDate,
    );

    let deptMaps = $derived(buildUserDepartmentMaps(directoryUsers));

    $effect(() => {
        if (open) {
            void loadDirectoryIfNeeded();
        }
    });

    $effect(() => {
        sharers;
        untrack(() => {
            savedImplementedDate = implementedDate;
        });
    });

    async function loadDirectoryIfNeeded() {
        if (directoryLoaded) return;
        const dir = await api<{
            users?: PlanningDirectoryUser[];
            departments?: { uuid: string; name: string }[];
            teams?: DirectoryTeam[];
        }>("GET", "/api/v1/planning/directory");
        directoryUsers = dir.users || [];
        departments = dir.departments || [];
        teams = (dir.teams || []).map((t) => ({
            uuid: t.uuid,
            name: t.name,
            departmentUuid: t.departmentUuid,
        }));
        directoryLoaded = true;
    }

    async function openSharerModal() {
        if (!uuid) return;
        await loadDirectoryIfNeeded();
        sharerModalOpen = true;
    }

    async function applySharers(uuids: string[]) {
        if (!uuid) return;
        applyingSharers = true;
        try {
            const res = await api<{ sharers: MeetingUserRef[] }>(
                "PUT",
                `/api/v1/meetings/${uuid}/sharers`,
                { sharerUserUuids: uuids },
            );
            sharers = res.sharers || [];
            showToast("共有者を保存しました");
            sharerModalOpen = false;
        } finally {
            applyingSharers = false;
        }
    }

    $effect(() => {
        if (implementedDate !== "") return;
        if (savedImplementedDate === "") return;
        if (!uuid) return;

        savingImplementedDate = true;
        savedImplementedDate = implementedDate;
        try {
            api("PUT", `/api/v1/meetings/${uuid}/clear-implemented-at`, {
                uuid,
            });
        } catch (err) {
            const message =
                err instanceof Error
                    ? err.message
                    : "日付の初期化に失敗しました";
            showToast(message, "error");
        } finally {
            showToast("実施予定日をクリアしました");
            savingImplementedDate = false;
        }
    });

    async function saveImplementedDate() {
        if (!uuid || !implementedDate) return;
        savingImplementedDate = true;
        try {
            const res = await api<{ implementedAt: string }>(
                "PUT",
                `/api/v1/meetings/${uuid}/implemented-at`,
                { uuid, implementedAt: implementedDate },
            );
            implementedDate = res.implementedAt;
            savedImplementedDate = implementedDate;
            showToast("実施予定日を保存しました");
        } catch (err) {
            const message =
                err instanceof Error ? err.message : "保存に失敗しました";
            showToast(message, "error");
        } finally {
            savingImplementedDate = false;
        }
    }

    function settingImplementAt() {
        const today = new Date();
        implementedDate = new Intl.DateTimeFormat("sv-SE", {
            timeZone: "Asia/Tokyo",
            year: "numeric",
            month: "2-digit",
            day: "2-digit",
        }).format(today);
    }
</script>

<SharerSelectModal
    class="min-h-[60vh]"
    open={sharerModalOpen}
    users={directoryUsers}
    {departments}
    {teams}
    selectedUuids={sharerUserUuids}
    pickRootId="meeting-answer-sharer-name"
    disableApplyWhenUnchanged
    onApply={applySharers}
    onClose={() => {
        sharerModalOpen = false;
    }} />

{#if open}
    <aside
        class="hidden w-72 shrink-0 lg:block rounded-3xl border border-base-300 bg-base-100 p-5 shadow-sm h-fit sticky top-4">
        <div class="flex items-center justify-between gap-2">
            <h2 class="text-sm font-semibold">面談情報</h2>
            <button
                type="button"
                class="btn btn-ghost btn-xs btn-square"
                aria-label="パネルを閉じる"
                onclick={() => (open = false)}>
                <PanelRightClose class="h-4 w-4" />
            </button>
        </div>
        <dl class="mt-4 space-y-4 text-sm">
            <div>
                <dt class="text-base-content/60">メンター</dt>
                <dd class="mt-1">
                    <WorkspacePerson
                        userUuid={mentor?.uuid}
                        name={mentor?.name}
                        status={userStatus(mentor ?? {})}
                        {directoryUsers}
                        {deptMaps} />
                </dd>
            </div>
            <div>
                <dt class="text-base-content/60">メンティー</dt>
                <dd class="mt-1">
                    <WorkspacePerson
                        userUuid={mentee?.uuid}
                        name={mentee?.name}
                        status={userStatus(mentee ?? {})}
                        {directoryUsers}
                        {deptMaps} />
                </dd>
            </div>
            <div>
                <dt class="text-base-content/60">共有者</dt>
                <dd class="mt-1">
                    {#if sharers.length}
                        <ul class="space-y-1">
                            {#each sharers as s (s.uuid)}
                                <li class="flex flex-wrap items-center gap-1">
                                    <span>{s.name || "—"}</span>
                                    {#if s.deleted}
                                        <UserStatusBadge
                                            status={"deleted"}
                                            badgeCss={"shrink-0"}
                                        ></UserStatusBadge>
                                    {:else if s.suspended}
                                        <UserStatusBadge
                                            status={"deleted"}
                                            badgeCss={"shrink-0"}
                                        ></UserStatusBadge>
                                    {/if}
                                </li>
                            {/each}
                        </ul>
                    {:else}
                        <p class="text-base-content/50">未設定</p>
                    {/if}
                    {#if canEditSharers}
                        <button
                            type="button"
                            class="btn btn-outline btn-sm mt-3 w-full"
                            disabled={applyingSharers}
                            onclick={openSharerModal}>
                            {applyingSharers ? "保存中…" : "共有者を変更"}
                        </button>
                    {/if}
                </dd>
            </div>
            <div>
                <dt class="text-base-content/60">
                    {statusIsDone ? "実施日" : "実施予定日"}
                </dt>
                <dd class="mt-1">
                    {#if canEditImplementedDate && implementedDate === ""}
                        <button
                            class="btn btn-outline btn-sm w-full"
                            onclick={settingImplementAt}>
                            実施予定日を設定する
                        </button>
                    {:else if canEditImplementedDate && implementedDate !== ""}
                        <input
                            type="date"
                            class="input input-bordered input-sm w-full {statusIsDone
                                ? 'disabled'
                                : ''}"
                            disabled={statusIsDone}
                            bind:value={implementedDate} />
                        {#if !statusIsDone}
                            <button
                                type="button"
                                class="btn btn-outline btn-sm mt-2 w-full"
                                disabled={statusIsDone ||
                                    savingImplementedDate ||
                                    !implementedDate ||
                                    implementedDateUnchanged}
                                onclick={saveImplementedDate}>
                                {savingImplementedDate
                                    ? "保存中…"
                                    : "実施予定日を保存"}
                            </button>
                        {/if}
                    {:else}
                        <span class="font-medium">
                            {implementedDate}
                        </span>
                    {/if}
                </dd>
            </div>
        </dl>
    </aside>
{:else}
    <div class="hidden lg:flex shrink-0 top-4 p-5">
        <button
            type="button"
            class="btn btn-ghost btn-xs btn-square sticky h-fit"
            aria-label="面談情報パネルを開く"
            onclick={() => (open = true)}>
            <PanelRightOpen class="h-4 w-4" />
        </button>
    </div>
{/if}
