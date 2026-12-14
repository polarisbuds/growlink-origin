<script lang="ts">
    import Icon from "$lib/components/Icon.svelte";
    import { uploadUrl } from "$lib/path";
    import type { ProgressDetailPairMeeting } from "$lib/progress-types";
    import { statusBadge, statusLabel } from "$lib/status";
    import {
        lastPageForTotal,
        visiblePageNumbers,
    } from "$lib/planning-meetings-pager";
    import UserStatusBadge from "./UserStatusBadge.svelte";

    const PAGE_SIZE = 10;

    let {
        open = false,
        loading = false,
        title = "",
        pairings = [],
        onClose,
    }: {
        open?: boolean;
        loading?: boolean;
        title?: string;
        pairings?: ProgressDetailPairMeeting[];
        onClose: () => void;
    } = $props();

    let filterName = $state("");
    let filterStatus = $state("");

    // TODO; 削除済み・停止中ユーザのフィルタを追加したい
    let filteredRows = $derived.by(() => {
        const q = filterName.trim().toLowerCase();
        let list = pairings;
        if (q) {
            list = list.filter(
                (p) =>
                    p.mentorName.toLowerCase().includes(q) ||
                    p.menteeName.toLowerCase().includes(q),
            );
        }
        if (filterStatus) {
            list = list.filter((p) => p.status === filterStatus);
        }
        return list;
    });

    let page = $state(1);

    $effect(() => {
        filterName;
        filterStatus;
        pairings;
        page = 1;
    });

    let pageCount = $derived(
        Math.max(1, lastPageForTotal(filteredRows.length, PAGE_SIZE)),
    );

    $effect(() => {
        if (page > pageCount) page = pageCount;
    });

    let pageRows = $derived(
        filteredRows.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE),
    );

    let pagerTokens = $derived(visiblePageNumbers(page, pageCount));

    function avatarURL(uri: string | null | undefined) {
        if (!uri) return "";
        return uploadUrl(uri);
    }
</script>

<dialog class="modal backdrop-blur-sm" class:modal-open={open}>
    <div
        class="modal-box flex max-h-[85vh] min-h-[50vh] max-w-4xl flex-col overflow-hidden! p-0">
        <div class="border-b border-base-200 px-6 py-4">
            <h2 class="text-lg font-semibold">{title || "進捗詳細"}</h2>
        </div>
        <div
            class="flex flex-wrap items-end gap-3 border-b border-base-200 px-6 py-3">
            <label class="form-control w-full min-w-[10rem] flex-1 sm:max-w-xs">
                <span class="label-text text-xs">氏名</span>
                <input
                    type="search"
                    class="input input-bordered input-sm"
                    placeholder="メンター・メンティで検索"
                    bind:value={filterName} />
            </label>
            <label class="form-control w-full min-w-[8rem] sm:max-w-[10rem]">
                <span class="label-text text-xs">状態</span>
                <select
                    class="select select-bordered select-sm"
                    bind:value={filterStatus}>
                    <option value="">すべて</option>
                    <option value="pending">未着手</option>
                    <option value="draft">下書き</option>
                    <option value="submitted">提出済み</option>
                    <option value="done">完了</option>
                </select>
            </label>
        </div>
        <div class="min-h-0 flex-1 overflow-auto px-6 py-3">
            {#if loading}
                <p class="py-12 text-center text-sm text-base-content/50">
                    読み込み中…
                </p>
            {:else if filteredRows.length === 0}
                <p class="py-12 text-center text-sm text-base-content/50">
                    表示するデータがありません
                </p>
            {:else}
                <table class="table table-sm">
                    <thead>
                        <tr class="border-b border-base-300">
                            <th>メンター</th>
                            <th>メンティ</th>
                            <th>実施日</th>
                            <th>ステータス</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each pageRows as row, idx (row.mentorName + row.menteeName + row.implementedAt + row.status + idx)}
                            <tr class="border-b border-base-200/80">
                                <td>
                                    <div class="flex items-center gap-2">
                                        <Icon
                                            width={28}
                                            height={28}
                                            url={avatarURL(row.mentorIconUri)}
                                            text={row.mentorName.slice(0, 1)} />
                                        <span>{row.mentorName}</span>
                                        {#if row.mentorIsDeleted}
                                            <UserStatusBadge
                                                status={"deleted"}
                                                badgeCss="shrink-0"
                                            ></UserStatusBadge>
                                        {:else if row.mentorIsSuspended}
                                            <UserStatusBadge
                                                status={"suspended"}
                                                badgeCss="shrink-0"
                                            ></UserStatusBadge>
                                        {/if}
                                    </div>
                                </td>
                                <td>
                                    <div class="flex items-center gap-2">
                                        <Icon
                                            width={28}
                                            height={28}
                                            url={avatarURL(row.menteeIconUri)}
                                            text={row.menteeName.slice(0, 1)} />
                                        <span>{row.menteeName}</span>
                                        {#if row.menteeIsDeleted}
                                            <UserStatusBadge
                                                status={"deleted"}
                                                badgeCss="shrink-0"
                                            ></UserStatusBadge>
                                        {:else if row.menteeIsSuspended}
                                            <UserStatusBadge
                                                status={"suspended"}
                                                badgeCss="shrink-0"
                                            ></UserStatusBadge>
                                        {/if}
                                    </div>
                                </td>
                                <td>{row.implementedAt || "—"}</td>
                                <td>
                                    <span
                                        class="badge badge-sm {statusBadge(
                                            row.status,
                                        )}">
                                        {statusLabel(row.status)}
                                    </span>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            {/if}
        </div>
        {#if !loading && filteredRows.length > 0}
            <div class="flex justify-center border-t border-base-200 px-6 py-3">
                <div class="join">
                    <button
                        type="button"
                        class="btn btn-sm join-item"
                        disabled={page <= 1}
                        onclick={() => (page = Math.max(1, page - 1))}>
                        ‹
                    </button>
                    {#each pagerTokens as token, idx (typeof token === "number" ? token : `ellipsis-${idx}`)}
                        {#if token === "ellipsis"}
                            <button
                                type="button"
                                class="btn btn-sm join-item btn-disabled pointer-events-none">
                                …
                            </button>
                        {:else}
                            <button
                                type="button"
                                class="btn btn-sm join-item"
                                class:btn-active={page === token}
                                onclick={() => (page = token)}>
                                {token}
                            </button>
                        {/if}
                    {/each}
                    <button
                        type="button"
                        class="btn btn-sm join-item"
                        disabled={page >= pageCount}
                        onclick={() => (page = Math.min(pageCount, page + 1))}>
                        ›
                    </button>
                </div>
            </div>
        {/if}
        <div
            class="modal-action shrink-0 justify-end border-t border-base-200 px-6 py-4">
            <button type="button" class="btn btn-sm" onclick={onClose}>
                閉じる
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" aria-label="閉じる" onclick={onClose}></button>
    </form>
</dialog>
