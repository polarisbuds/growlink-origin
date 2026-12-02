<script lang="ts">
    const PAGE_SIZE = 10;

    export type OrgListPickItem = {
        uuid: string;
        name: string;
        subLabel?: string;
    };

    let {
        open = false,
        title = "選択",
        items,
        selectedUuids = [],
        multiple = true,
        unitLabel = "件",
        class: boxClass = "min-h-[24rem]",
        onApply,
        onClose,
    }: {
        open?: boolean;
        title?: string;
        items: OrgListPickItem[];
        selectedUuids?: string[];
        multiple?: boolean;
        unitLabel?: string;
        class?: string;
        onApply: (uuids: string[]) => void;
        onClose: () => void;
    } = $props();

    let dialogEl = $state<HTMLDialogElement | null>(null);
    let draftUuids = $state<Set<string>>(new Set());
    let searchQuery = $state("");
    let page = $state(1);

    $effect(() => {
        if (open) {
            draftUuids = new Set(selectedUuids);
            searchQuery = "";
            page = 1;
        }
    });

    $effect(() => {
        searchQuery;
        page = 1;
    });

    let filteredRows = $derived.by(() => {
        const q = searchQuery.trim().toLowerCase();
        let list = [...items];
        if (q) {
            list = list.filter(
                (item) =>
                    (item.name || "").toLowerCase().includes(q) ||
                    (item.subLabel || "").toLowerCase().includes(q),
            );
        }
        list.sort((a, b) => {
            const aSel = selectedUuids.some((uuid) => uuid === a.uuid);
            const bSel = selectedUuids.some((uuid) => uuid === b.uuid);
            if (aSel !== bSel) return aSel ? -1 : 1;
            return a.name.localeCompare(b.name, "ja");
        });
        return list;
    });

    let pageCount = $derived(
        Math.max(1, Math.ceil(filteredRows.length / PAGE_SIZE)),
    );

    $effect(() => {
        if (page > pageCount) page = pageCount;
    });

    let pageRows = $derived(
        filteredRows.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE),
    );

    let allPageSelected = $derived(
        pageRows.length > 0 &&
            pageRows.every((item) => draftUuids.has(item.uuid)),
    );

    function toggleDraft(uuid: string) {
        const next = new Set(draftUuids);
        if (!multiple) {
            if (next.has(uuid)) next.clear();
            else {
                next.clear();
                next.add(uuid);
            }
        } else if (next.has(uuid)) next.delete(uuid);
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
        for (const item of pageRows) {
            if (checked) next.add(item.uuid);
            else next.delete(item.uuid);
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
        discardClose();
    }
</script>

<svelte:window onkeydown={onWindowKeydown} />

<dialog
    bind:this={dialogEl}
    class="modal z-[1100] backdrop-blur-sm"
    class:modal-open={open}>
    <div
        class="modal-box flex max-h-[85vh] max-w-3xl flex-col !overflow-hidden p-0 {boxClass}">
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
            <label class="form-control">
                <span class="label-text text-xs">名前</span>
                <input
                    type="search"
                    class="input input-bordered input-sm w-full"
                    placeholder="検索"
                    bind:value={searchQuery}
                    autocomplete="off" />
            </label>

            <div class="overflow-x-auto rounded-2xl border border-base-300">
                {#if filteredRows.length === 0}
                    <div class="p-8 text-center text-sm text-base-content/50">
                        該当する項目がありません
                    </div>
                {:else}
                    <table class="table table-sm">
                        <thead>
                            <tr>
                                <th class="w-10">
                                    {#if multiple}
                                        <input
                                            type="checkbox"
                                            class="checkbox checkbox-sm"
                                            checked={allPageSelected}
                                            onchange={(e) =>
                                                toggleAllOnPage(
                                                    (
                                                        e.currentTarget as HTMLInputElement
                                                    ).checked,
                                                )} />
                                    {/if}
                                </th>
                                <th>名前</th>
                                {#if items.some((i) => i.subLabel)}
                                    <th>所属部署</th>
                                {/if}
                            </tr>
                        </thead>
                        <tbody>
                            {#each pageRows as item (item.uuid)}
                                <tr
                                    class="cursor-pointer hover:bg-base-200/40"
                                    onclick={() => toggleDraft(item.uuid)}>
                                    <td onclick={(e) => e.stopPropagation()}>
                                        <input
                                            type="checkbox"
                                            class="checkbox checkbox-sm"
                                            checked={draftUuids.has(item.uuid)}
                                            onchange={(e) =>
                                                setDraft(
                                                    item.uuid,
                                                    (
                                                        e.currentTarget as HTMLInputElement
                                                    ).checked,
                                                )} />
                                    </td>
                                    <td>{item.name}</td>
                                    {#if items.some((i) => i.subLabel)}
                                        <td class="text-base-content/80">
                                            {item.subLabel ?? ""}
                                        </td>
                                    {/if}
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                {/if}
            </div>

            <div
                class="flex flex-wrap items-center justify-between gap-2 text-sm">
                <span class="text-base-content/60">
                    選択中: {draftUuids.size}
                    {unitLabel}（表示 {filteredRows.length}
                    {unitLabel}）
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
                        <span
                            class="btn btn-sm join-item btn-disabled pointer-events-none">
                            {page} / {pageCount}
                        </span>
                        <button
                            type="button"
                            class="btn btn-sm join-item"
                            disabled={page >= pageCount}
                            onclick={() =>
                                (page = Math.min(pageCount, page + 1))}>
                            次へ
                        </button>
                    </div>
                {/if}
            </div>
        </div>

        <div
            class="modal-action shrink-0 border-t border-base-200 p-4 flex justify-end gap-2">
            <button type="button" class="btn btn-ghost" onclick={discardClose}>
                キャンセル
            </button>
            <button type="button" class="btn btn-primary" onclick={apply}>
                適用
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={discardClose}>close</button>
    </form>
</dialog>
