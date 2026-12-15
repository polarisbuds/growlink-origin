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
    import { HelpCircle } from "lucide-svelte";

    const SAMPLE_SLIDE_MS = 200;

    const CSV_SAMPLE_TEXT = `メンター,メンティ,共有者
山田 太郎,佐藤 花子
山田 太郎,高橋 美咲
taro.suzuki@cap-net.co.jp,鈴木 一郎,hanako.sato@cap-net.co.jp,misaki.takahashi@cap-net.co.jp
taro.suzuki@cap-net.co.jp,田中 次郎,hanako.sato@cap-net.co.jp,misaki.takahashi@cap-net.co.jp`;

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

    const HELP_JSON_SHAPE_TEXT = JSON_SAMPLE_TEXT;

    const HELP_JSON_OK_TEXT = `[
    {
        "mentor": "山田 太郎",
        "mentees": ["佐藤 花子", "高橋 美咲"]
    },
    {
        "mentor": "鈴木 一郎",
        "mentees": ["田中 次郎"],
        "sharers": ["人事 智"]
    }
]`;

    const HELP_JSON_NG_TEXT = `[
    {
        "mentor": 山田 太郎,                     ← 名前が " で囲まれていない
        "mentees": ["佐藤 花子" "高橋 美咲"]     ← "佐藤 花子" と "高橋 美咲" の間に , がない
    }                                           ← 次の { の前に , がない
    {
        "mentor": "鈴木 一郎"                   ← 行末が , ではない(次の行があるのに)                      
        "mentees": ["田中 次郎",],              ← 最後の名前のうしろに , がある
        "sharers": [人事 智]                    ←  人事 智 が " で囲まれていない
]                                               ← ] で閉じる前に } で閉じてる必要がある`;

    const HELP_CSV_EXAMPLE_TEXT = `メンター,メンティ,共有者
山田 太郎,佐藤 花子
山田 太郎,高橋 美咲,人事 智`;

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
    let openHelpModal = $state(false);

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
            ? "1列目にメンター、2列目にメンティ、3列目以降に面談内容を共有する人物（複数可）を指定できます。"
            : `以下のフォーマット(sharersは省略可)で指定できます。氏名またはメールアドレスが利用できます。
ブラケット括弧（[]）内の波括弧（{}）は複数行指定可能でサンプルのように改行されていても問題ありません。
[{"mentor": "メンター", "mentees": ["メンティー1",..., "メンティーN"]}]
[{"mentor": "メンター", "mentees": ["メンティー1",..., "メンティーN"], "sharers": ["共有者1",...,"共有者N"]}]`,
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
        openHelpModal = false;
        clearParsed();
        onClose();
    }

    function closeHelpModal() {
        openHelpModal = false;
    }

    function downloadTemplate() {
        let content = "";
        let filename = "";
        if (format === "csv") {
            content =
                "メンター,メンティ,共有者(部署の責任者、管理者、所属チームのリーダー以外で面談の内容を閲覧させたい人達)\r\n";
            filename = "bulk-register-template.csv";
        } else if (format === "json") {
            content = `[
    {
        "mentor": "",
        "mentees": [],
        "sharers": []
    }
]`;
            filename = "bulk-register-template.json";
        }
        localDownload(filename, content);
    }

    function downloadSample() {
        let content = "";
        let filename = "";
        if (format === "csv") {
            content =
                `メンター,メンティ,共有者(部署の責任者、管理者、所属チームのリーダー以外で面談の内容を閲覧させたい人達)
メンター 太郎,メンティ 花子
メンター 太郎,メンティ 次郎
メンティ 花子,新卒 良子,人事 智,人事 幸子,OJT 五郎,OJT 六郎
メンティ 花子,新卒 三郎,人事 智,人事 幸子,OJT 五郎,OJT 六郎
メンティ 花子,新卒 四郎,人事 智,人事 幸子,OJT 五郎,OJT 六郎
OJT 五郎,トレーニ 鍛子,OJT 管理太郎,OJT 責任次郎
OJT 五郎,トレーニ 鍛男,OJT 管理太郎,OJT 責任次郎
OJT 五郎,トレーナ 教男,OJT 管理太郎,OJT 責任次郎`.replaceAll("\n", "\r\n");
            filename = "bulk-register-sample.csv";
        } else if (format === "json") {
            content = `[
    {
        "mentor": "メンター 太郎",
        "mentees": ["メンティ 花子", "メンティ 次郎"]
    },
    {
        "mentor": "メンティ 花子",
        "mentees": ["新卒 良子", "新卒 三郎", "新卒 四郎"],
        "sharers": ["人事 智","人事 幸子", "OJT 五郎", "OJT 六郎"]
    },
    {
        "mentor": "OJT 五郎",
        "mentees": ["トレーニ 鍛子", "トレーニ 鍛男", "トレーナ 教男"],
        "sharers": ["OJT 管理太郎", "OJT 責任次郎"]
    }
]`;
            filename = "bulk-register-sample.json";
        }
        localDownload(filename, content);
    }

    function localDownload(filename: string, content: string) {
        let blob = new Blob();
        if (format === "csv") {
            const bom = new Uint8Array([0xef, 0xbb, 0xbf]);
            blob = new Blob([bom, content], {
                type: "text/plain;charset=utf-8",
            });
        } else {
            blob = new Blob([content], {
                type: "text/plain;charset=utf-8",
            });
        }

        const url = URL.createObjectURL(blob);
        const a = document.createElement("a");

        a.href = url;
        a.download = filename;
        a.click();

        URL.revokeObjectURL(url);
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
        if (e.key !== "Escape") return;
        if (openHelpModal) {
            closeHelpModal();
            return;
        }
        if (open) close();
    }} />

<dialog class="modal backdrop-blur-sm" class:modal-open={open}>
    <div class="modal-box max-w-3xl">
        <div class="flex justify-between">
            <h3 class="font-bold text-lg">
                {format === "csv" ? "CSVで一括登録" : "JSONで一括登録"}
            </h3>
            <button
                type="button"
                class="btn btn-ghost btn-circle btn-sm shrink-0"
                aria-label="書き方のヘルプ"
                onclick={() => {
                    openHelpModal = true;
                }}>
                <HelpCircle class="size-5" />
            </button>
        </div>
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
        <div class="modal-action flex justify-between">
            <div class="flex flex-col">
                <span class="label-text text-xs">ダウンロード</span>
                <div class="flex gap-2 items-center">
                    <button
                        class="btn btn-sm btn-outline"
                        onclick={downloadTemplate}>
                        雛形
                    </button>
                    <button
                        class="btn btn-sm btn-outline"
                        onclick={downloadSample}>
                        サンプル
                    </button>
                </div>
            </div>
            <div class="flex gap-2">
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
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={close}>close</button>
    </form>
</dialog>

<dialog class="modal backdrop-blur-sm" class:modal-open={openHelpModal}>
    <div class="modal-box max-w-5xl max-h-[90vh] flex flex-col">
        <h3 class="font-bold text-lg shrink-0">ファイルの書き方</h3>
        <div
            class="mt-4 text-sm text-base-content/80 overflow-y-auto min-h-0 space-y-8">
            <section>
                <h4 class="font-semibold text-base text-base-content">
                    CSV（表のようなファイル）
                </h4>
                <p class="mt-2">
                    CSV（シーエスブイ）は、Excel で見える表を、カンマ（<code>
                        {","}
                    </code>）で区切って1つのファイルにしたものです。1行が表の1行になります。
                </p>
                <p class="mt-2">
                    人の指定は<strong>氏名</strong>または<strong>
                        メールアドレス
                    </strong>で指定できます。
                </p>
                <ul class="mt-2 list-disc list-inside space-y-1">
                    <li>
                        1行目は見出しです（そのまま残してください）。読み込むときは使いません。
                    </li>
                    <li>2行目以降が登録する内容です。</li>
                    <li>1列目 … メンター（1人）</li>
                    <li>2列目 … メンティ（1人）</li>
                    <li>
                        3列目以降 …
                        面談内容を見せたい人（共有者）。いなくてもよく、何人でも書けます。
                    </li>
                    <li>
                        同じメンターにメンティが複数いるときは、メンターを書いた行をメンティの人数だけ用意します。
                    </li>
                </ul>
                <p
                    class="mt-3 mockup-code whitespace-pre-wrap p-4 text-xs font-mono">
                    {HELP_CSV_EXAMPLE_TEXT}
                </p>
            </section>
            <section>
                <h4 class="font-semibold text-base text-base-content">
                    JSON（決まった書き方のメモ）
                </h4>
                <p class="mt-2">
                    JSON（ジェイソン）は、コンピュータに渡すための「決まった書き方のメモ」です。表計算のファイルとは別物で、<strong>
                        メモ帳
                    </strong>で開いてください（Excelで開くと形がくずれます）。
                </p>
                <p class="mt-2">
                    今回使う形は、次のとおりです（雛形・サンプルと同じです）。
                </p>
                <p
                    class="mt-2 mockup-code whitespace-pre-wrap p-4 text-xs font-mono">
                    {HELP_JSON_SHAPE_TEXT}
                </p>
                <h5 class="mt-4 font-semibold">記号の意味</h5>
                <ul class="mt-2 list-disc list-inside space-y-1">
                    <li>
                        <code>[</code> と <code>]</code> …
                        いちばん外側。登録する組を全部、この <code>[</code>
                        <code>]</code> の中に入れます。
                    </li>
                    <li>
                        <code>&#123;</code> と <code>&#125;</code> …
                        メンター1人分の組。<code>&#123;</code>
                        <code>&#125;</code> は何組でも並べてよいです。
                    </li>
                    <li>
                        <code>"mentor": "山田 太郎"</code> …
                        「メンターは山田太郎」の意味です。<code>"mentor"</code>
                        も <code>"山田 太郎"</code> も、必ず <code>"</code>
                        で囲みます。メールアドレスでも書けます。
                    </li>
                    <li>
                        <code>"mentees": ["佐藤 花子", "高橋 美咲"]</code> …
                        メンティの名前を <code>[</code> <code>]</code>
                        の中に並べます。2人以上のときは <code>"佐藤 花子"</code>
                        と <code>"高橋 美咲"</code> の間に <code>,</code>
                        を入れます。
                    </li>
                    <li>
                        <code>"sharers": [...]</code> …
                        面談を見せたい人です。この行は無くても登録できます。書くときは、その1つ上の
                        <code>"mentees"</code> の行の終わりに <code>,</code>
                        を付けます。
                    </li>
                    <li>
                        <code>&#123;</code> <code>&#125;</code> と次の
                        <code>&#123;</code>
                        <code>&#125;</code> の間、および <code>"名前"</code>
                        と次の <code>"名前"</code> の間には <code>,</code>
                        を入れます。一番最後の1つだけ、<code>,</code>
                        を付けません。
                    </li>
                </ul>
                <h5 class="mt-4 font-semibold">書き方の手順</h5>
                <ol class="mt-2 list-decimal list-inside space-y-1">
                    <li>
                        一括登録画面の「雛形」で、空の JSON
                        ファイルを保存します。
                    </li>
                    <li>そのファイルをメモ帳で開きます。</li>
                    <li>
                        <code>""</code> の中（ふたつの <code>"</code>
                        のあいだ）に、メンターやメンティの名前を書きます。
                    </li>
                    <li>
                        メンティを増やすときは、<code>"名前"</code> を
                        <code>,</code>
                        でつなぎます。
                    </li>
                    <li>
                        メンターの組を増やすときは、<code>
                            {`{"mentor": "氏名 or メールアドレス", "mentees": ["氏名 or メールアドレス"], "sharers": ["氏名 or メールアドレス"]}`}
                        </code>
                        の行を追加してください。追加するときは、1つ上の組の
                        <code>{"}"}</code> のうしろに <code>{","}</code>
                        が必要です。
                    </li>
                    <li>
                        共有者がいない組は <code>"sharers"</code>
                        の行をまるごと消してかまいません。消したあとに余った
                        <code>,</code> があれば、それも消します。
                    </li>
                </ol>
                <h5 class="mt-4 font-semibold">ファイルを開く（Windows）</h5>
                <p class="mt-1">
                    ファイルを右クリック → 「プログラムから開く」 →
                    「メモ帳」を選びます。Excel では開かないでください。
                </p>
                <h5 class="mt-4 font-semibold">保存するとき</h5>
                <ol class="mt-2 list-decimal list-inside space-y-1">
                    <li>
                        メモ帳で「ファイル」→「名前を付けて保存」または「上書き保存」します。
                    </li>
                    <li>ファイルの種類は「すべてのファイル」にします。</li>
                    <li>
                        名前は <code>bulk-register.json</code> のように、最後が
                        <code>.json</code> になるようにします。
                    </li>
                    <li>文字コード（エンコード）は「UTF-8」を選びます。</li>
                    <li>
                        デスクトップなど、あとで探しやすい場所に保存します。
                    </li>
                </ol>
                <h5 class="mt-4 font-semibold">正しい例と間違った例</h5>
                <div class="flex justify-between gap-4 mt-2">
                    <div class="w-1/3 min-w-0 h-full">
                        <p class="text-xs font-semibold mb-1">OK の例</p>
                        <p
                            class="mockup-code whitespace-pre-wrap p-3 text-[12px] leading-snug font-mono overflow-x-auto h-60">
                            {HELP_JSON_OK_TEXT}
                        </p>
                    </div>
                    <div class="w-2/3 min-w-0 h-full">
                        <p class="text-xs font-semibold mb-1 text-error">
                            NG の例
                        </p>
                        <p
                            class="mockup-code whitespace-pre-wrap p-3 text-[12px] leading-snug font-mono text-error overflow-x-auto h-60">
                            {HELP_JSON_NG_TEXT}
                        </p>
                    </div>
                </div>
            </section>
        </div>
        <div class="modal-action shrink-0 mt-2">
            <button
                type="button"
                class="btn btn-primary btn-sm"
                onclick={closeHelpModal}>
                閉じる
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={closeHelpModal}>close</button>
    </form>
</dialog>
