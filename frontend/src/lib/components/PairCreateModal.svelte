<script lang="ts">
    import { uploadUrl } from "$lib/path";
    import { api } from "$lib/api";
    import { showToast } from "$lib/toast";
    import { bumpPairingListRefresh } from "$lib/pairing-list-refresh";
    import UserSelectModal from "$lib/components/UserSelectModal.svelte";
    import Icon from "$lib/components/Icon.svelte";

    const MENTEE_PAGE_SIZE = 10;

    type DirectoryUser = {
        uuid: string;
        name: string;
        email: string;
        roleName?: string;
        departmentNames?: string;
        teamNames?: string;
        departmentUuid?: string;
        imageUri?: string;
    };
    type DirectoryTeam = {
        uuid: string;
        name: string;
        departmentUuid: string;
    };

    let {
        open = false,
        onClose,
    }: {
        open?: boolean;
        onClose: () => void;
    } = $props();

    let dialogEl = $state<HTMLDialogElement | null>(null);
    let mentorUuid = $state("");
    let users = $state<DirectoryUser[]>([]);
    let departments = $state<{ uuid: string; name: string }[]>([]);
    let teams = $state<DirectoryTeam[]>([]);
    let mentorModalOpen = $state(false);
    let menteeModalOpen = $state(false);
    let menteeUuids = $state<string[]>([]);
    let selectedMenteeTablePage = $state(1);
    let loading = $state(false);
    let saving = $state(false);
    let loadGen = 0;

    let pickableUsers = $derived(
        mentorUuid ? users.filter((u) => u.uuid !== mentorUuid) : users,
    );

    let selectedMenteeRows = $derived.by(() => {
        const rows = menteeUuids
            .map((uuid) => users.find((u) => u.uuid === uuid))
            .filter((u): u is DirectoryUser => u != null);
        rows.sort((a, b) => {
            const c = (a.departmentNames || "").localeCompare(
                b.departmentNames || "",
                "ja",
            );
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

    $effect(() => {
        if (selectedMenteeTablePage > selectedMenteePageCount) {
            selectedMenteeTablePage = selectedMenteePageCount;
        }
    });

    $effect(() => {
        menteeUuids.length;
        selectedMenteeTablePage = 1;
    });

    function resetForm() {
        mentorUuid = "";
        menteeUuids = [];
        selectedMenteeTablePage = 1;
        mentorModalOpen = false;
        menteeModalOpen = false;
    }

    function discardClose() {
        resetForm();
        onClose();
    }

    $effect(() => {
        if (!open) return;
        const gen = ++loadGen;
        loading = true;
        resetForm();
        void (async () => {
            try {
                const data = await api<{
                    users?: DirectoryUser[];
                    departments?: { uuid: string; name: string }[];
                    teams?: DirectoryTeam[];
                }>("GET", "/api/v1/planning/directory?pairCreation=1");
                if (gen !== loadGen) return;
                users = data.users || [];
                departments = data.departments || [];
                teams = (data.teams || []).map((t) => ({
                    uuid: t.uuid,
                    name: t.name,
                    departmentUuid: t.departmentUuid,
                }));
                if (users.length === 0) {
                    onClose();
                }
            } catch {
                if (gen === loadGen) {
                    showToast("ユーザー一覧の取得に失敗しました", "error");
                    onClose();
                }
            } finally {
                if (gen === loadGen) loading = false;
            }
        })();
    });

    function avatarURL(user: DirectoryUser | undefined) {
        if (!user?.imageUri) return "";
        return uploadUrl(user.imageUri);
    }
    let selectedMentorUser = $derived(
        mentorUuid ? users.find((u) => u.uuid === mentorUuid) : undefined,
    );

    async function requestSave() {
        const userOnly = menteeUuids.map((uuid) => ({
            kind: "user",
            targetUuid: uuid,
        }));
        if (!mentorUuid || !userOnly.length) {
            showToast("メンターとメンティを選択してください", "error");
            return;
        }
        if (menteeUuids.some((id) => id === mentorUuid)) {
            showToast(
                "メンターと同じユーザをメンティに指定できません",
                "error",
            );
            return;
        }
        if (saving) return;
        saving = true;
        const body = {
            mentorUuid,
            targets: userOnly,
        };
        try {
            await api("POST", "/api/v1/management/pairings", body);
            showToast("作成しました");
            bumpPairingListRefresh();
            resetForm();
            onClose();
        } catch {
            showToast("保存に失敗しました", "error");
        } finally {
            saving = false;
        }
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (!open || e.key !== "Escape") return;
        if (mentorModalOpen || menteeModalOpen) return;
        if (!dialogEl) return;
        if (document.querySelector("[data-pick-panel]")) return;
        discardClose();
    }
</script>

<svelte:window onkeydown={onWindowKeydown} />

<dialog
    bind:this={dialogEl}
    class="modal backdrop-blur-sm"
    class:modal-open={open}>
    <div
        class="modal-box flex max-h-[85vh] max-w-5xl flex-col !overflow-hidden p-0">
        <div
            class="flex shrink-0 items-center justify-between gap-2 border-b border-base-200 px-6 py-4">
            <div class="min-w-0">
                <h3 class="text-lg font-bold">ペア新規作成</h3>
                <p class="mt-1 text-sm text-base-content/60">
                    メンターとメンティを登録します
                </p>
            </div>
            <button
                type="button"
                class="btn btn-sm btn-circle btn-ghost"
                aria-label="閉じる"
                onclick={discardClose}>
                ×
            </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            {#if loading}
                <p class="py-8 text-center text-sm text-base-content/50">
                    読み込み中…
                </p>
            {:else}
                <div class="form-control space-y-3 w-full">
                    <div class="flex flex-1 w-full justify-between items-end">
                        <span class="label-text font-medium">メンター</span>
                        <button
                            type="button"
                            class="btn btn-outline btn-xs mt-1 w-fit"
                            onclick={() => (mentorModalOpen = true)}>
                            メンターを選択
                        </button>
                    </div>
                    {#if !selectedMentorUser}
                        <p class="text-sm text-base-content/50">未選択</p>
                    {:else}
                        <div
                            class="overflow-hidden rounded-2xl border border-base-300">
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
                                            {selectedMentorUser.departmentNames ||
                                                "所属無し"}
                                        </td>
                                        <td>
                                            {selectedMentorUser.teamNames || ""}
                                        </td>
                                        <td>
                                            <span
                                                class="flex items-center gap-2">
                                                <Icon
                                                    url={avatarURL(
                                                        selectedMentorUser,
                                                    )}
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
                </div>

                <div class="space-y-3">
                    <div class="form-control w-full">
                        <div
                            class="flex flex-1 w-full justify-between items-end">
                            <span class="label-text font-medium">メンティ</span>
                            <button
                                type="button"
                                class="btn btn-outline btn-xs mt-1 w-fit"
                                onclick={() => (menteeModalOpen = true)}>
                                メンティを選択
                            </button>
                        </div>
                    </div>
                </div>
                <div class="flex flex-col gap-3 w-full">
                    {#if selectedMenteeRows.length === 0}
                        <p class="text-sm text-base-content/50">未選択</p>
                    {:else}
                        <div
                            class="overflow-hidden rounded-2xl border border-base-300">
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
                                                {u.departmentNames ||
                                                    "所属無し"}
                                            </td>
                                            <td>{u.teamNames || ""}</td>
                                            <td>
                                                <span
                                                    class="flex items-center gap-2">
                                                    <Icon
                                                        url={avatarURL(u)}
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
                                <span
                                    class="btn btn-sm join-item btn-disabled pointer-events-none">
                                    {selectedMenteeTablePage} /
                                    {selectedMenteePageCount}
                                </span>
                                <button
                                    type="button"
                                    class="btn btn-sm join-item"
                                    disabled={selectedMenteeTablePage >=
                                        selectedMenteePageCount}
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
            {/if}
        </div>

        <div
            class="modal-action shrink-0 border-t border-base-200 p-4 flex w-full justify-end gap-2">
            <button
                type="button"
                class="btn btn-ghost"
                disabled={loading || saving}
                onclick={discardClose}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={loading || saving}
                onclick={requestSave}>
                作成
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={discardClose}>close</button>
    </form>
</dialog>

<UserSelectModal
    class="min-h-[60vh]"
    open={mentorModalOpen}
    title="メンターを選択"
    multiple={false}
    {users}
    {departments}
    {teams}
    selectedUuids={mentorUuid ? [mentorUuid] : []}
    pickRootId="pairing-form-mentor-name"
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
    pickRootId="pairing-form-mentee-name"
    onApply={(uuids) => {
        menteeUuids = uuids;
        menteeModalOpen = false;
    }}
    onClose={() => {
        menteeModalOpen = false;
    }} />
