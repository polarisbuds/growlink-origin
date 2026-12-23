<script lang="ts">
    import MultiCheckSelect from "#lib/components/MultiCheckSelect.svelte";
    import UserIcon from "#lib/components/UserIcon.svelte";
    import { loadAvatarIcons } from "#lib/avatar-icons";

    const PAGE_SIZE = 10;

    export type SharerPickerUser = {
        uuid: string;
        name: string;
        email: string;
        departmentNames?: string;
        teamNames?: string;
        imageUri?: string;
    };

    type Dept = { uuid: string; name: string };
    type Team = { uuid: string; name: string; departmentUuid: string };

    let {
        open = false,
        title = "共有者を選択",
        users,
        departments = [],
        teams = [],
        selectedUuids = [],
        pickRootId = "sharer-select-modal-name",
        class: boxClass = "min-h-[24rem]",
        disableApplyWhenUnchanged = false,
        onApply,
        onClose,
    }: {
        open?: boolean;
        title?: string;
        users: SharerPickerUser[];
        departments?: Dept[];
        teams?: Team[];
        selectedUuids?: string[];
        pickRootId?: string;
        class?: string;
        disableApplyWhenUnchanged?: boolean;
        onApply: (uuids: string[]) => void;
        onClose: () => void;
    } = $props();

    let dialogEl = $state<HTMLDialogElement | null>(null);

    let draftUuids = $state<Set<string>>(new Set());
    let filterNameUuids = $state<string[]>([]);
    let filterDeptUuids = $state<string[]>([]);
    let filterTeamUuids = $state<string[]>([]);
    let page = $state(1);

    let teamOptions = $derived.by(() => {
        if (filterDeptUuids.length === 0) return teams;
        const deptSet = new Set(filterDeptUuids);
        return teams.filter((t) => deptSet.has(t.departmentUuid));
    });

    $effect(() => {
        const ok = new Set(teamOptions.map((t) => t.uuid));
        const pruned = filterTeamUuids.filter((id) => ok.has(id));
        if (pruned.length !== filterTeamUuids.length) {
            filterTeamUuids = pruned;
        }
    });

    $effect(() => {
        if (open) {
            draftUuids = new Set(selectedUuids);
            filterNameUuids = [];
            filterDeptUuids = [];
            filterTeamUuids = [];
            page = 1;
        }
    });

    $effect(() => {
        filterNameUuids;
        filterDeptUuids;
        filterTeamUuids;
        page = 1;
    });

    let filteredRows = $derived.by(() => {
        let list = [...users];

        if (filterNameUuids.length > 0) {
            const nameSet = new Set(filterNameUuids);
            list = list.filter((u) => nameSet.has(u.uuid));
        }

        if (filterDeptUuids.length > 0) {
            const nameSet = new Set(
                departments.filter((d) => filterDeptUuids.includes(d.uuid)).map((d) => d.name),
            );
            list = list.filter((u) =>
                [...nameSet].some((n) => (u.departmentNames || "").includes(n)),
            );
        }
        if (filterTeamUuids.length > 0) {
            const nameSet = new Set(
                teams.filter((t) => filterTeamUuids.includes(t.uuid)).map((t) => t.name),
            );
            list = list.filter((u) => [...nameSet].some((n) => (u.teamNames || "").includes(n)));
        }

        list.sort((a, b) => {
            const da = a.departmentNames || "";
            const db = b.departmentNames || "";
            const c = da.localeCompare(db, "ja");
            if (c !== 0) return c;
            return a.name.localeCompare(b.name, "ja");
        });
        return list;
    });

    let pageCount = $derived(Math.max(1, Math.ceil(filteredRows.length / PAGE_SIZE)));

    $effect(() => {
        if (page > pageCount) page = pageCount;
    });

    let pageRows = $derived(
        filteredRows
            .sort((r1, r2) => {
                const r1Sel = selectedUuids.some((uuid) => uuid === r1.uuid);
                const r2Sel = selectedUuids.some((uuid) => uuid === r2.uuid);
                if (r1Sel !== r2Sel) return r1Sel ? -1 : 1;
                return r1.name.localeCompare(r2.name, "ja");
            })
            .slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE),
    );

    $effect(() => {
        void loadAvatarIcons(pageRows.map((u) => u.uuid));
    });

    let allPageSelected = $derived(
        pageRows.length > 0 && pageRows.every((u) => draftUuids.has(u.uuid)),
    );

    let draftSelectionUnchanged = $derived.by(() => {
        if (draftUuids.size !== selectedUuids.length) return false;
        for (const id of selectedUuids) {
            if (!draftUuids.has(id)) return false;
        }
        return true;
    });

    function userLabelOf(u: SharerPickerUser) {
        return `${u.name} (${u.email})`;
    }

    function toggleDraft(uuid: string) {
        const next = new Set(draftUuids);
        if (next.has(uuid)) next.delete(uuid);
        else next.add(uuid);
        draftUuids = next;
    }

    function setDraft(uuid: string, checked: boolean) {
        const next = new Set(draftUuids);
        if (checked) next.add(uuid);
        else next.delete(uuid);
        draftUuids = next;
    }

    function toggleAllOnPage(checked: boolean) {
        const next = new Set(draftUuids);
        for (const u of pageRows) {
            if (checked) next.add(u.uuid);
            else next.delete(u.uuid);
        }
        draftUuids = next;
    }

    function apply() {
        onApply([...draftUuids]);
    }

    function discardClose() {
        onClose();
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (!open || e.key !== "Escape") return;
        if (!dialogEl) return;
        if (document.querySelector("[data-pick-panel]")) return;
        discardClose();
    }
</script>

<svelte:window onkeydown={onWindowKeydown} />

<dialog bind:this={dialogEl} class="modal" class:modal-open={open}>
    <div class="modal-box flex max-h-[85vh] max-w-4xl flex-col overflow-hidden! p-0 {boxClass}">
        <div
            class="flex shrink-0 items-center justify-between gap-2 border-b border-base-200 px-6 py-4">
            <h3 class="text-lg font-bold">{title}</h3>
            <button
                type="button"
                class="btn btn-sm btn-circle btn-ghost"
                aria-label="閉じる"
                onclick={discardClose}>
                ×
            </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4 space-y-4">
            <div class="grid gap-3 sm:grid-cols-3">
                <fieldset class="fieldset">
                    <legend class="fieldset-legend">名前</legend>
                    <MultiCheckSelect
                        {pickRootId}
                        items={users}
                        enableLabelTip={true}
                        minWidth={300}
                        maxWidth={300}
                        bind:selectedUuids={filterNameUuids}
                        labelOf={userLabelOf}
                        placeholder="すべて" />
                </fieldset>
                <fieldset class="fieldset">
                    <legend class="fieldset-legend">部署</legend>
                    <MultiCheckSelect
                        pickRootId={`${pickRootId}-dept`}
                        items={departments}
                        enableLabelTip={true}
                        minWidth={300}
                        maxWidth={300}
                        bind:selectedUuids={filterDeptUuids}
                        labelOf={(d: Dept) => d.name}
                        placeholder="すべて" />
                </fieldset>
                <fieldset class="fieldset">
                    <legend class="fieldset-legend">チーム</legend>
                    <MultiCheckSelect
                        pickRootId={`${pickRootId}-team`}
                        items={teamOptions}
                        enableLabelTip={true}
                        minWidth={300}
                        maxWidth={300}
                        bind:selectedUuids={filterTeamUuids}
                        labelOf={(t: Team) => t.name}
                        placeholder="すべて" />
                </fieldset>
            </div>

            <div class="overflow-x-auto rounded-2xl border border-base-300">
                {#if filteredRows.length === 0}
                    <div class="p-8 text-center text-sm text-base-content/50">
                        該当する人員がありません
                    </div>
                {:else}
                    <table class="table table-sm">
                        <thead>
                            <tr>
                                <th class="w-10">
                                    <input
                                        type="checkbox"
                                        class="checkbox checkbox-sm"
                                        checked={allPageSelected}
                                        onchange={(e) =>
                                            toggleAllOnPage(
                                                (e.currentTarget as HTMLInputElement).checked,
                                            )} />
                                </th>
                                <th>部署</th>
                                <th>氏名</th>
                                <th>チーム</th>
                            </tr>
                        </thead>
                        <tbody>
                            {#each pageRows as u (u.uuid)}
                                <tr
                                    class="cursor-pointer hover:bg-base-200/40"
                                    onclick={() => toggleDraft(u.uuid)}>
                                    <td onclick={(e) => e.stopPropagation()}>
                                        <input
                                            type="checkbox"
                                            class="checkbox checkbox-sm"
                                            checked={draftUuids.has(u.uuid)}
                                            onchange={(e) =>
                                                setDraft(
                                                    u.uuid,
                                                    (e.currentTarget as HTMLInputElement).checked,
                                                )} />
                                    </td>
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
                                    <td>{u.teamNames || ""}</td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                {/if}
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
                <span class="text-base-content/60">
                    選択中: {draftUuids.size} 人（表示 {filteredRows.length} 人）
                </span>
                {#if filteredRows.length > 0}
                    <div class="join">
                        <button
                            type="button"
                            class="btn btn-sm join-item"
                            disabled={page <= 1}
                            onclick={() => (page = Math.max(1, page - 1))}>
                            前へ
                        </button>
                        <span class="btn btn-sm join-item btn-disabled pointer-events-none">
                            {page} / {pageCount}
                        </span>
                        <button
                            type="button"
                            class="btn btn-sm join-item"
                            disabled={page >= pageCount}
                            onclick={() => (page = Math.min(pageCount, page + 1))}>
                            次へ
                        </button>
                    </div>
                {/if}
            </div>
        </div>

        <div class="modal-action shrink-0 border-t border-base-200 p-4 flex justify-end">
            <button
                type="button"
                class="btn btn-primary"
                disabled={disableApplyWhenUnchanged && draftSelectionUnchanged}
                onclick={apply}>
                適用
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={discardClose}>close</button>
    </form>
</dialog>
