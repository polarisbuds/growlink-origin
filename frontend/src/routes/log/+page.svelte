<script lang="ts">
    import { api, apiErrorMessage } from "$lib/api";
    import { withBase } from "$lib/path";
    import { showToast } from "$lib/toast";
    import { CrossIcon } from "lucide-svelte";

    type LogMode = "date" | "range" | "all";
    type LogType = "application" | "access" | "audit" | "panic";
    type IssueResult = {
        downloadKey: string;
        password: string;
        filename: string;
    };

    const typeOptions: { id: LogType; label: string }[] = [
        { id: "application", label: "アプリケーションログ" },
        { id: "access", label: "アクセスログ" },
        { id: "audit", label: "監査ログ" },
        { id: "panic", label: "panicログ" },
    ];

    let mode = $state<LogMode>("date");
    let checked = $state<Record<LogType, boolean>>({
        application: true,
        access: true,
        audit: true,
        panic: true,
    });
    let dates = $state<string[]>([]);
    let date = $state("");
    let from = $state("");
    let to = $state("");
    let fieldError = $state("");
    let issuing = $state(false);
    let modal = $state<"closed" | "preparing" | "ready">("closed");
    let password = $state("");
    let downloadKey = $state("");
    let filename = $state("");
    let saved = $state(false);

    let selectedTypes = $derived(
        typeOptions.map((item) => item.id).filter((id) => checked[id]),
    );
    let rangeInvalid = $derived(
        mode === "range" && Boolean(from && to && from > to),
    );
    let canDownload = $derived(
        selectedTypes.length > 0 &&
            !issuing &&
            !rangeInvalid &&
            (mode === "all" ||
                (mode === "date" && Boolean(date)) ||
                (mode === "range" && Boolean(from && to))),
    );

    let datesRequest = 0;

    $effect(() => {
        const query = selectedTypes.join(",");
        void loadDates(query);
    });

    async function loadDates(query: string) {
        const request = ++datesRequest;
        if (!query) {
            dates = [];
            date = "";
            return;
        }
        try {
            const res = await api<{ dates: string[] }>(
                "GET",
                `/api/v1/log/dates?types=${encodeURIComponent(query)}`,
            );
            if (request !== datesRequest) return;
            dates = res.dates ?? [];
            if (!dates.includes(date)) {
                date = dates[0] ?? "";
            }
        } catch {
            if (request !== datesRequest) return;
            dates = [];
        }
    }

    async function startDownload() {
        fieldError = "";
        saved = false;
        modal = "preparing";
        issuing = true;
        try {
            const res = await api<IssueResult>("POST", "/api/v1/log/download", {
                mode,
                date: mode === "date" ? date : "",
                from: mode === "range" ? from : "",
                to: mode === "range" ? to : "",
                types: selectedTypes,
            });
            password = res.password;
            downloadKey = res.downloadKey;
            filename = res.filename;
            modal = "ready";
        } catch (e) {
            modal = "closed";
            fieldError = apiErrorMessage(e, "ログの準備に失敗しました");
        } finally {
            issuing = false;
        }
    }

    async function copyPassword() {
        await navigator.clipboard.writeText(password);
        showToast("パスワードをコピーしました");
    }

    function saveZip() {
        if (saved || !downloadKey) return;
        saved = true;
        const a = document.createElement("a");
        a.href = withBase(`/api/v1/log/download/${downloadKey}`);
        a.download = filename || "growlink-logs.zip";
        document.body.appendChild(a);
        a.click();
        a.remove();
    }

    function closeModal() {
        if (modal === "preparing") return;
        modal = "closed";
    }
</script>

<div class="mx-auto max-w-3xl">
    <h1 class="font-display text-2xl font-semibold">ログ</h1>
    <p class="mt-2 text-sm leading-relaxed text-base-content/60">
        パスワード付き ZIP を期間限定リンクで保存します。<br />
        ※ログファイルは全て暗号化されています。解凍には 7-Zip等の AES-256 に対応した解凍ソフトを利用してください。
    </p>

    <section
        class="mt-6 rounded-2xl border border-base-300 bg-base-100 p-6 shadow-sm">
        <fieldset>
            <legend class="text-sm font-medium">取得方法</legend>
            <div class="mt-3 flex flex-wrap gap-4 text-sm">
                <label class="flex items-center gap-2">
                    <input
                        type="radio"
                        class="radio radio-primary radio-sm"
                        bind:group={mode}
                        value="date" />
                    日付を指定
                </label>
                <label class="flex items-center gap-2">
                    <input
                        type="radio"
                        class="radio radio-primary radio-sm"
                        bind:group={mode}
                        value="range" />
                    範囲を指定
                </label>
                <label class="flex items-center gap-2">
                    <input
                        type="radio"
                        class="radio radio-primary radio-sm"
                        bind:group={mode}
                        value="all" />
                    すべて
                </label>
            </div>
        </fieldset>

        {#if mode === "date"}
            <label class="form-control mt-5 w-full max-w-xs">
                <span class="label-text text-sm">対象日</span>
                <select
                    class="select select-bordered"
                    bind:value={date}
                    disabled={dates.length === 0}>
                    {#each dates as item (item)}
                        <option value={item}>{item}</option>
                    {/each}
                </select>
            </label>
        {:else if mode === "range"}
            <div class="mt-5 flex flex-wrap items-end gap-3">
                <label class="form-control">
                    <span class="label-text text-sm">開始日</span>
                    <input
                        type="date"
                        class="input input-bordered"
                        bind:value={from} />
                </label>
                <label class="form-control">
                    <span class="label-text text-sm">終了日</span>
                    <input
                        type="date"
                        class="input input-bordered"
                        bind:value={to} />
                </label>
            </div>
            {#if rangeInvalid}
                <p class="mt-2 text-sm text-error">
                    開始日は終了日以前にしてください
                </p>
            {/if}
        {:else}
            <!-- svelte-ignore block_empty -->
        {/if}

        <fieldset class="mt-6">
            <legend class="text-sm font-medium">取得単位</legend>
            <div class="mt-3 grid gap-2 text-sm">
                {#each typeOptions as item (item.id)}
                    <label class="flex items-center gap-2">
                        <input
                            type="checkbox"
                            class="checkbox checkbox-primary checkbox-sm"
                            bind:checked={checked[item.id]} />
                        {item.label}
                    </label>
                {/each}
            </div>
        </fieldset>

        {#if fieldError}
            <p class="mt-4 text-sm text-error">{fieldError}</p>
        {/if}

        <button
            type="button"
            class="btn btn-primary mt-6"
            disabled={!canDownload}
            onclick={startDownload}>
            {#if issuing}
                <span class="loading loading-spinner loading-sm"></span>
            {/if}
            ダウンロード
        </button>
    </section>
</div>

{#if modal !== "closed"}
    <div class="modal modal-open backdrop-blur-sm">
        <div class="modal-box relative max-w-lg rounded-2xl shadow-2xl">
            <button
                type="button"
                class="btn btn-circle btn-ghost btn-sm absolute right-3 top-3"
                disabled={modal === "preparing"}
                onclick={closeModal}>
                ×
            </button>
            {#if modal === "preparing"}
                <div class="py-4 text-center">
                    <h3 class="mb-6 text-lg font-bold tracking-tight">
                        ダウンロードを準備しています
                    </h3>
                    <span
                        class="loading loading-spinner loading-lg text-primary"
                    ></span>
                    <p class="mt-6 text-sm text-base-content/70">
                        ダウンロードキーの発行が完了するまでお待ちください。
                    </p>
                </div>
            {:else}
                <h3 class="mb-4 text-lg font-bold tracking-tight">
                    ダウンロードの準備が完了しました
                </h3>
                <p class="text-sm leading-relaxed text-base-content/70">
                    この画面は閉じると再表示できません。<br />
                    パスワードの取り扱いにはお気をつけてください。
                </p>
                <label class="form-control mt-6">
                    <span class="label-text text-sm font-medium">
                        パスワード
                    </span>
                    <div class="join w-full">
                        <input
                            type="text"
                            class="input input-bordered join-item w-full font-mono text-sm"
                            value={password}
                            readonly />
                        <button
                            type="button"
                            class="btn join-item border-base-300"
                            onclick={copyPassword}>
                            コピー
                        </button>
                    </div>
                </label>
                <div class="modal-action mt-2">
                    <button
                        type="button"
                        class="btn btn-primary font-bold"
                        disabled={saved}
                        onclick={saveZip}>
                        {saved ? "保存を開始しました" : "保存"}
                    </button>
                </div>
            {/if}
        </div>
        <button
            type="button"
            class="modal-backdrop"
            aria-label="閉じる"
            onclick={closeModal}></button>
    </div>
{/if}
