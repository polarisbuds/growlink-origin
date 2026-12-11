<script lang="ts">
    import { api } from "$lib/api";
    import { showToast } from "$lib/toast";
    import { bumpPairingListRefresh } from "$lib/pairing-list-refresh";
    import {
        buildLabelPreview,
        parseCsvGroups,
        parseJsonGroups,
        type BulkPreviewRow,
    } from "$lib/pairing-bulk-import";
    import { slide } from "svelte/transition";
    import { typewriter } from "$lib/transition/typewriter";

    const SAMPLE_SLIDE_MS = 200;

    const CSV_SAMPLE_TEXT = `メンター,メンティー
山田 太郎,佐藤 花子,高橋 美咲,jio.tanaka@cap-net.co.jp
taro.suzuki@cap-net.co.jp,鈴木 一郎,田中 次郎`;

    const JSON_SAMPLE_TEXT = `[
    {
        "mentor": "山田 太郎",
        "mentees": ["佐藤 花子", "高橋 美咲"]
    },
    {
        "mentor": "taro.suzuki@cap-net.co.jp",
        "mentees": ["鈴木 一郎", "田中 次郎"],
        "sharers": ["hanako.sato@cap-net.co.jp","misaki.takahashi@cap-net.co.jp"]
    }
]`;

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

    let rows = $state<BulkPreviewRow[]>([]);
    let fileError = $state("");
    let submitting = $state(false);
    let selectedFile = $state<File | null>(null);
    let fileInput = $state<HTMLInputElement | null>(null);
    let opened = false;
    let sampleExpanded = $state(true);
    let sampleRevealText = $state(false);

    let sampleText = $derived(
        format === "csv" ? CSV_SAMPLE_TEXT : JSON_SAMPLE_TEXT,
    );

    let canSubmit = $derived(
        !submitting &&
            !fileError &&
            selectedFile !== null &&
            rows.length > 0 &&
            rows.every((row) => row.error === ""),
    );

    let formatExplanation = $derived(
        format === "csv"
            ? "1列目にメンター、2列目以降にメンティ（複数可）を指定できます。氏名またはメールアドレスが利用できます。"
            : `以下のフォーマット(sharersは省略可)で指定できます。氏名またはメールアドレスが利用できます。
ブラケット括弧（[]）内の波括弧（{}）は複数行指定可能でサンプルのように改行されていても問題ありません。
[{"mentor": "メンター", "mentees": ["メンティー1",..., "メンティーN"]}
{"mentor": "メンター", "mentees": ["メンティー1",..., "メンティーN"], "sharers": ["共有者1",...,"共有者N"]}]`,
    );

    $effect(() => {
        if (open && !opened) {
            opened = true;
            clearParsed();
        }
        if (!open && opened) {
            opened = false;
            clearParsed();
        }
    });

    $effect(() => {
        format;
        resetSamplePanel();
    });

    function resetSamplePanel() {
        sampleExpanded = true;
        sampleRevealText = false;
    }

    function toggleSamplePanel() {
        sampleExpanded = !sampleExpanded;
        sampleRevealText = false;
    }

    function onSamplePanelIntroEnd() {
        if (open) sampleRevealText = true;
    }

    function clearParsed() {
        rows = [];
        fileError = "";
        submitting = false;
        selectedFile = null;
        resetSamplePanel();
        if (fileInput) fileInput.value = "";
    }

    function close() {
        clearParsed();
        onClose();
    }

    async function onFile(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        if (!file) return;
        const text = await file.text();
        const parsed =
            format === "csv" ? parseCsvGroups(text) : parseJsonGroups(text);
        if (parsed.error) {
            fileError = parsed.error;
            rows = [];
            selectedFile = null;
            return;
        }
        fileError = "";
        selectedFile = file;
        rows = buildLabelPreview(parsed.groups);
    }

    async function submit() {
        if (!selectedFile) return;
        submitting = true;
        try {
            const body = new FormData();
            body.append("file", selectedFile);
            body.append("format", format);
            await api("POST", "/api/v1/management/pairings/bulk", body);
            showToast(`${rows.length} 件のペアを登録しました`);
            bumpPairingListRefresh();
            close();
        } catch (e) {
            const errors = readBulkErrors(e);
            if (errors) {
                applyServerErrors(errors);
            } else {
                const msg = readBulkErrorMessage(e);
                showToast(msg || "登録に失敗しました", "error");
            }
        } finally {
            submitting = false;
        }
    }

    function applyServerErrors(errors: { index: number; message: string }[]) {
        const next = rows.map((row) => ({ ...row, error: "" }));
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

    function readBulkErrors(e: unknown) {
        const body = parseErrorBody(e);
        if (body && Array.isArray(body.errors)) return body.errors;
        return null;
    }

    function readBulkErrorMessage(e: unknown) {
        const body = parseErrorBody(e);
        return body?.error ?? "";
    }

    function parseErrorBody(e: unknown): {
        error?: string;
        errors?: { index: number; message: string }[];
    } | null {
        if (!(e instanceof Error)) return null;
        try {
            return JSON.parse(e.message) as {
                error?: string;
                errors?: { index: number; message: string }[];
            };
        } catch {
            return null;
        }
    }
</script>

<svelte:window
    onkeydown={(e: KeyboardEvent) => {
        if (e.key === "Escape" && open) close();
    }} />

<dialog class="modal backdrop-blur-sm" class:modal-open={open}>
    <div class="modal-box max-w-3xl">
        <h3 class="font-bold text-lg">
            {format === "csv" ? "CSVで一括登録" : "JSONで一括登録"}
        </h3>
        <!-- prettier-ignore -->
        <p class="mt-1 text-sm text-base-content/60 whitespace-pre-wrap">
            {formatExplanation}
        </p>
        <div class="mt-2 text-sm text-base-content/60">
            <button
                type="button"
                class="btn btn-ghost btn-xs px-1"
                onclick={toggleSamplePanel}>
                {sampleExpanded ? "サンプルを隠す" : "サンプルを表示"}
            </button>
            {#if open && sampleExpanded}
                <div
                    class="mt-2 overflow-hidden"
                    in:slide={{ duration: SAMPLE_SLIDE_MS }}
                    out:slide={{ duration: SAMPLE_SLIDE_MS }}
                    onintroend={onSamplePanelIntroEnd}>
                    <div class="relative">
                        <p
                            class="mockup-code whitespace-pre-wrap p-4 invisible"
                            aria-hidden="true">
                            {sampleText}
                        </p>
                        {#if sampleRevealText}
                            <p
                                class="mockup-code whitespace-pre-wrap absolute inset-0 p-4"
                                in:typewriter={{ speed: 10 }}>
                                {sampleText}
                            </p>
                        {/if}
                    </div>
                </div>
            {/if}
        </div>
        <label class="form-control mt-4 w-full">
            <span class="label-text text-xs">ファイル</span>
            <input
                bind:this={fileInput}
                type="file"
                class="file-input file-input-bordered file-input-sm w-full"
                accept={format === "csv"
                    ? ".csv,text/csv"
                    : ".json,application/json"}
                onchange={onFile} />
        </label>
        {#if fileError}
            <p class="mt-4 text-sm text-error">{fileError}</p>
        {:else if rows.length > 0}
            <div
                class="mt-4 max-h-80 overflow-auto rounded-2xl border border-base-300">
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
            <button type="button" class="btn btn-ghost" onclick={close}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={!canSubmit}
                onclick={submit}>
                登録
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={close}>close</button>
    </form>
</dialog>
