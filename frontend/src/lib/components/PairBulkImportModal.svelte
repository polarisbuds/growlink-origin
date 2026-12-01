<script lang="ts">
    import { api } from "$lib/api";
    import { showToast } from "$lib/toast";
    import { bumpPairingListRefresh } from "$lib/pairing-list-refresh";
    import {
        buildPreview,
        bulkRequestFromRows,
        pairKey,
        parseCsvGroups,
        parseJsonGroups,
        type BulkPreviewRow,
        type DirectoryPerson,
    } from "$lib/pairing-bulk-import";
    import type { PairingListItem } from "$lib/pairing-helpers";

    type Format = "csv" | "json";

    let {
        open = false,
        format = "csv",
        onClose,
    }: {
        open?: boolean;
        format?: Format;
        onClose: () => void;
    } = $props();

    let users = $state<DirectoryPerson[]>([]);
    let existing = $state<Set<string>>(new Set());
    let rows = $state<BulkPreviewRow[]>([]);
    let fileError = $state("");
    let loading = $state(false);
    let submitting = $state(false);
    let fileInput = $state<HTMLInputElement | null>(null);
    let opened = false;

    let canSubmit = $derived(
        !loading &&
            !submitting &&
            !fileError &&
            rows.length > 0 &&
            rows.every((row) => row.error === ""),
    );

    $effect(() => {
        if (open && !opened) {
            opened = true;
            clearParsed();
            void loadContext();
        }
        if (!open && opened) {
            opened = false;
            clearParsed();
        }
    });

    function clearParsed() {
        rows = [];
        fileError = "";
        submitting = false;
        if (fileInput) fileInput.value = "";
    }

    function close() {
        clearParsed();
        onClose();
    }

    async function loadContext() {
        loading = true;
        try {
            const [dir, pairings] = await Promise.all([
                api<{ users?: DirectoryPerson[] }>(
                    "GET",
                    "/api/v1/planning/directory?pairCreation=1",
                ),
                api<PairingListItem[] | { items?: PairingListItem[] }>(
                    "GET",
                    "/api/v1/pairings",
                ),
            ]);
            users = dir.users || [];
            existing = pairKeysOf(pairings);
        } catch {
            users = [];
            existing = new Set();
            fileError = "ユーザー一覧の取得に失敗しました";
        } finally {
            loading = false;
        }
    }

    async function onFile(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        if (!file) return;
        const text = await file.text();
        const parsed =
            format === "csv" ? parseCsvGroups(text) : parseJsonGroups(text);
        fileError = parsed.error;
        rows = parsed.error ? [] : buildPreview(parsed.groups, users, existing);
    }

    async function submit() {
        const body = bulkRequestFromRows(rows);
        if (!body) return;
        submitting = true;
        try {
            await api("POST", "/api/v1/pairings/bulk", body);
            showToast(`${rows.length} 件のペアを登録しました`);
            bumpPairingListRefresh();
            close();
        } catch (e) {
            const errors = readBulkErrors(e);
            if (errors) {
                applyServerErrors(errors);
            } else {
                showToast("登録に失敗しました", "error");
            }
        } finally {
            submitting = false;
        }
    }

    function applyServerErrors(errors: { index: number; message: string }[]) {
        const next = rows.map((row) => ({ ...row }));
        let applied = false;
        for (let i = 0; i < errors.length; i++) {
            const item = errors[i];
            if (item.index < 0 || item.index >= next.length) continue;
            next[item.index].error = item.message;
            applied = true;
        }
        rows = next;
        if (!applied) showToast("登録に失敗しました", "error");
    }

    function pairKeysOf(data: PairingListItem[] | { items?: PairingListItem[] }) {
        const items = Array.isArray(data) ? data : data.items || [];
        const keys = new Set<string>();
        for (let i = 0; i < items.length; i++) {
            const mentor = items[i].mentor?.uuid;
            const mentee = items[i].mentee?.uuid;
            if (mentor && mentee) keys.add(pairKey(mentor, mentee));
        }
        return keys;
    }

    function readBulkErrors(e: unknown) {
        if (!(e instanceof Error)) return null;
        try {
            const body = JSON.parse(e.message) as {
                errors?: { index: number; message: string }[];
            };
            if (Array.isArray(body.errors)) return body.errors;
        } catch {
            /* not json */
        }
        return null;
    }
</script>

<svelte:window
    onkeydown={(e: KeyboardEvent) => {
        if (e.key === "Escape" && open) close();
    }} />

<dialog class="modal" class:modal-open={open}>
    <div class="modal-box max-w-3xl">
        <h3 class="font-bold text-lg">
            {format === "csv" ? "CSVで一括登録" : "JSONで一括登録"}
        </h3>
        <p class="mt-1 text-sm text-base-content/60">
            {#if format === "csv"}
                1列目がメンター、2列目以降がメンティです。各セルは氏名またはメールアドレスです。
            {:else}
                mentor と mentees に、氏名またはメールアドレスを指定します。
            {/if}
        </p>
        <label class="form-control mt-4 w-full">
            <span class="label-text text-xs">ファイル</span>
            <input
                bind:this={fileInput}
                type="file"
                class="file-input file-input-bordered file-input-sm w-full"
                accept={format === "csv" ? ".csv,text/csv" : ".json,application/json"}
                disabled={loading}
                onchange={onFile} />
        </label>
        {#if loading}
            <p class="mt-4 text-sm text-base-content/50">読み込み中…</p>
        {:else if fileError}
            <p class="mt-4 text-sm text-error">{fileError}</p>
        {:else if rows.length > 0}
            <div class="mt-4 max-h-80 overflow-auto rounded-2xl border border-base-300">
                <table class="table table-sm">
                    <thead>
                        <tr>
                            <th>メンター</th>
                            <th>メンティ</th>
                            <th>状態</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each rows as row, idx (`${row.groupIndex}-${idx}`)}
                            <tr class:text-error={row.error !== ""}>
                                <td>{row.mentorLabel}</td>
                                <td>{row.menteeLabel}</td>
                                <td>{row.error || "OK"}</td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
        {/if}
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={close}>キャンセル</button>
            <button type="button" class="btn btn-primary" disabled={!canSubmit} onclick={submit}>
                登録
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={close}>close</button>
    </form>
</dialog>
