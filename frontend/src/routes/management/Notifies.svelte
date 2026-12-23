<script lang="ts">
    import { tick, untrack } from "svelte";
    import { api } from "#lib/api";
    import { showToast } from "#lib/toast";
    import MultiCheckSelect from "#lib/components/MultiCheckSelect.svelte";
    import { fade } from "svelte/transition";
    import { typewriter } from "#lib/transition/typewriter";
    import Logo from "#lib/components/Logo.svelte";
    import {
        loadLineWorksMessages as loadLineWorksMessagesApi,
        type RemindSettings,
        type LineWorksMessageRow,
    } from "#lib/management-notifies";
    import { MessageSquareText, Send } from "@lucide/svelte";

    let {
        remind = $bindable<RemindSettings>({
            notifyStartWeek: 5,
            notifyTime: "10:00",
            notifyAtMonday: false,
            notifyAtTuesday: false,
            notifyAtWednesday: false,
            notifyAtThursday: false,
            notifyAtFriday: false,
        }),
        remindWeekdaySelectedUuids = $bindable<string[]>([
            "monday",
            "tuesday",
            "wednesday",
            "thursday",
            "friday",
        ]),
        lineWorksMessages = $bindable<LineWorksMessageRow[]>([] as LineWorksMessageRow[]),
        lineWorksMessageTab = $bindable(""),
        notifiesLoading = $bindable(true),
    } = $props();

    function apiErrorMessage(e: unknown, fallback: string): string {
        if (e instanceof Error) {
            try {
                const j = JSON.parse(e.message) as { error?: string };
                if (j?.error) return j.error;
            } catch {
                /* not json */
            }
            if (e.message && e.message !== "unauthorized") return e.message;
        }
        return fallback;
    }

    const REMIND_WEEKDAY_ITEMS = [
        { uuid: "monday", label: "月" },
        { uuid: "tuesday", label: "火" },
        { uuid: "wednesday", label: "水" },
        { uuid: "thursday", label: "木" },
        { uuid: "friday", label: "金" },
    ];
    function syncRemindFlagsFromWeekdaySelection(uuids: string[]) {
        const selected = new Set(uuids);
        remind.notifyAtMonday = selected.has("monday");
        remind.notifyAtTuesday = selected.has("tuesday");
        remind.notifyAtWednesday = selected.has("wednesday");
        remind.notifyAtThursday = selected.has("thursday");
        remind.notifyAtFriday = selected.has("friday");
    }

    let remindSection = $state<"send" | "messages">("send");
    let lineWorksMessageBodyEl = $state<HTMLTextAreaElement | null>(null);
    type LineWorksPreviewAudience = "mentor" | "mentee";
    let lineWorksPreviewAudience = $state<LineWorksPreviewAudience>("mentor");
    let lineWorksPreviewText = $state("");
    let lineWorksPreviewCutFailed = $state(false);
    let lineWorksMessagesLoaded = $state(false);
    let lineWorksPreviewRequest = 0;
    type lineworksPlaceholder = {
        label: string;
        token: string;
        kind: "pair" | "date" | "upd" | "url";
    };
    const LINE_WORKS_PLACEHOLDERS: lineworksPlaceholder[] = [
        { label: "メンター", token: "[mentor]", kind: "pair" },
        { label: "メンティー", token: "[mentee]", kind: "pair" },
        { label: "実施年", token: "[year]", kind: "date" },
        { label: "実施月", token: "[month]", kind: "date" },
        { label: "実施日", token: "[day]", kind: "date" },
        { label: "URL", token: "[url]", kind: "url" },
        { label: `更新者名`, token: "[upd_name]", kind: "upd" },
        { label: `更新者アドレス`, token: "[upd_mail]", kind: "upd" },
    ] as const;
    const LINE_WORKS_CTRL_PLACEHOLDERS = [
        {
            label: "メンター限定範囲",
            token: "{#mentor}{/mentor}",
            backCnt: "{/mentor}".length,
            tip: "メンターにのみ表示される文章を設定します",
        },
        {
            label: "メンティ限定範囲",
            token: "{#mentee}{/mentee}",
            backCnt: "{/mentee}".length,
            tip: "メンティにのみ表示される文章を設定します",
        },
    ] as const;

    let lineworksNotifyMessageIsInvalid = $derived(
        isInvalidLineworksMessageContent(lineWorksMessageContent(lineWorksMessageTab)),
    );
    let disabledUpdPlaceholder = $derived(!enabledInsertUpdPlaceholder(lineWorksMessageTab));

    let selectedLineWorksMessage = $derived(
        lineWorksMessages.find((m) => m.uuid === lineWorksMessageTab) ?? null,
    );
    let lineworksNotifyMessage = $derived(selectedLineWorksMessage?.description ?? "");

    function enabledInsertUpdPlaceholder(uuid: string): boolean {
        return (
            lineWorksMessages.find((messages: LineWorksMessageRow) => messages.uuid === uuid)
                ?.allows.insertUpd ?? true
        );
    }

    function isInvalidLineworksMessageContent(text: string): boolean {
        if (!enabledInsertUpdPlaceholder(lineWorksMessageTab)) {
            const usesUpdPlaceholder = LINE_WORKS_PLACEHOLDERS.some(
                (placeholder) => placeholder.kind === "upd" && text.includes(placeholder.token),
            );
            if (usesUpdPlaceholder) return true;
        }
        const tagPattern = /\{#mentor\}|\{\/mentor\}|\{#mentee\}|\{\/mentee\}/g;
        const stack: ("mentor" | "mentee")[] = [];
        for (const match of text.matchAll(tagPattern)) {
            const tag = match[0];
            switch (tag) {
                case "{#mentor}":
                    if (stack.length > 0) return true;
                    stack.push("mentor");
                    break;
                case "{#mentee}":
                    if (stack.length > 0) return true;
                    stack.push("mentee");
                    break;
                case "{/mentor}":
                    if (stack.pop() !== "mentor") return true;
                    break;
                case "{/mentee}":
                    if (stack.pop() !== "mentee") return true;
                    break;
            }
        }
        return stack.length !== 0;
    }

    async function loadLineWorksMessages() {
        const messages = await loadLineWorksMessagesApi();
        lineWorksMessages = messages;
        if (!messages.some((row) => row.uuid === lineWorksMessageTab)) {
            lineWorksMessageTab = messages[0]?.uuid ?? "";
        }
    }

    function updateLineWorksMessageContent(uuid: string, content: string) {
        const idx = lineWorksMessages.findIndex((m) => m.uuid === uuid);
        if (idx < 0) return;
        lineWorksMessages = lineWorksMessages.map((m, i) => (i === idx ? { ...m, content } : m));
    }

    function lineWorksMessageContent(uuid: string) {
        return lineWorksMessages.find((m) => m.uuid === uuid)?.content ?? "";
    }

    async function refreshLineWorksPreview() {
        const uuid = lineWorksMessageTab;
        const row = lineWorksMessages.find((m) => m.uuid === uuid);
        const audience = lineWorksPreviewAudience;
        const request = ++lineWorksPreviewRequest;
        if (!row) return;
        try {
            const preview = await api<{ text: string; cutFailed: boolean }>(
                "POST",
                "/api/v1/management/settings/line-works-messages/preview",
                {
                    uuid: row.uuid,
                    title: row.title,
                    content: row.content,
                    audience,
                },
            );
            if (request !== lineWorksPreviewRequest) return;
            lineWorksPreviewText = preview.text ?? "";
            lineWorksPreviewCutFailed = preview.cutFailed;
        } catch (e) {
            if (request !== lineWorksPreviewRequest) return;
            lineWorksPreviewText = "";
            lineWorksPreviewCutFailed = false;
            showToast(apiErrorMessage(e, "プレビューの取得に失敗しました"), "error");
        }
    }

    $effect(() => {
        if (lineWorksMessages.length > 0) lineWorksMessagesLoaded = true;
    });

    $effect(() => {
        lineWorksMessageTab;
        lineWorksPreviewAudience;
        if (!lineWorksMessagesLoaded || lineWorksMessageTab === "") return;
        untrack(() => {
            refreshLineWorksPreview();
        });
    });

    async function insertLineWorksPlaceholder(token: string) {
        const uuid = lineWorksMessageTab;
        const el = lineWorksMessageBodyEl;
        const current = lineWorksMessageContent(uuid);
        if (!el) {
            updateLineWorksMessageContent(uuid, current + token);
            return;
        }
        const start = el.selectionStart ?? current.length;
        const end = el.selectionEnd ?? current.length;
        const next = current.slice(0, start) + token + current.slice(end);
        updateLineWorksMessageContent(uuid, next);
        const pos = start + token.length;
        await tick();
        el.focus();
        el.setSelectionRange(pos, pos);
    }

    async function insertLineWorksCtrlPlaceholder(token: string, backCnt: number) {
        const uuid = lineWorksMessageTab;
        const el = lineWorksMessageBodyEl;
        const current = lineWorksMessageContent(uuid);
        if (!el) {
            updateLineWorksMessageContent(uuid, current + token);
            return;
        }
        const start = el.selectionStart ?? current.length;
        const end = el.selectionEnd ?? current.length;
        const next = current.slice(0, start) + token + current.slice(end);
        updateLineWorksMessageContent(uuid, next);
        await tick();
        const pos = start + token.length - backCnt;
        el.focus();
        el.setSelectionRange(pos, pos);
    }
    async function saveRemind() {
        syncRemindFlagsFromWeekdaySelection(remindWeekdaySelectedUuids);
        try {
            await api("PUT", "/api/v1/management/settings/remind", remind);
        } catch {
            showToast("通知設定の保存に失敗しました", "error");
            return;
        }
        showToast("通知設定を保存しました");
    }

    async function saveLineWorksMessages() {
        const payload = lineWorksMessages.map((row) => ({
            uuid: row.uuid,
            content: row.content,
        }));
        try {
            await api("PUT", "/api/v1/management/settings/line-works-messages", {
                messages: payload,
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "通知文の保存に失敗しました"), "error");
            return;
        }
        showToast("通知文を保存しました");
        await loadLineWorksMessages();
    }
</script>

<div class="mt-6">
    <div role="tablist" class="tabs tabs-border mb-4 max-w-4xl w-full">
        <button
            type="button"
            role="tab"
            class="tab w-1/2 flex-1 gap-2"
            class:tab-active={remindSection === "send"}
            onclick={() => (remindSection = "send")}>
            <Send class="size-4 shrink-0" aria-hidden="true" />
            送信設定
        </button>
        <button
            type="button"
            role="tab"
            class="tab w-1/2 flex-1 gap-2"
            class:tab-active={remindSection === "messages"}
            onclick={() => (remindSection = "messages")}>
            <MessageSquareText class="size-4 shrink-0" aria-hidden="true" />
            通知文
        </button>
    </div>

    <div class:max-w-5xl={remindSection === "send"} class:max-w-7xl={remindSection === "messages"}>
        {#if notifiesLoading}
            <div class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm space-y-3">
                {#each Array(4) as _, i (i)}
                    <div class="skeleton h-10 w-full rounded-xl"></div>
                {/each}
            </div>
        {:else}
            {#if remindSection === "send"}
                <div class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm space-y-5">
                    <div class="flex gap-4">
                        <fieldset class="fieldset w-full">
                            <legend class="fieldset-legend">
                                送信回（毎月、何回目の曜日か）
                            </legend>
                            <select
                                class="select w-full cursor-pointer"
                                bind:value={remind.notifyStartWeek}>
                                {#each [1, 2, 3, 4, 5] as n (n)}
                                    <option value={n}>
                                        {n === 5
                                            ? "毎月の最後の指定曜日"
                                            : `毎月第${n}回目の指定曜日`}
                                    </option>
                                {/each}
                            </select>
                        </fieldset>
                        <fieldset class="fieldset w-full">
                            <legend class="fieldset-legend">
                                送信曜日 ※祝日と重なる場合、別の日には送信しません
                            </legend>
                            <MultiCheckSelect
                                pickRootId="management-remind-weekday"
                                items={REMIND_WEEKDAY_ITEMS}
                                bind:selectedUuids={remindWeekdaySelectedUuids}
                                labelOf={(item) => item.label}
                                placeholder="通知を送信する曜日を選択"
                                summaryLabelJoinedItems={true}
                                inputClass="input w-full text-left font-normal placeholder-current" />
                        </fieldset>
                    </div>
                    <fieldset class="fieldset">
                        <legend class="fieldset-legend">送信時刻</legend>
                        <input
                            type="time"
                            class="input w-full"
                            bind:value={remind.notifyTime}
                            aria-label="送信時刻" />
                    </fieldset>
                    <div class="flex justify-end pt-2">
                        <button type="button" class="btn btn-primary" onclick={saveRemind}>
                            保存
                        </button>
                    </div>
                </div>
            {:else}
                <div class="grid items-start gap-4 lg:grid-cols-5">
                    <div
                        class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm lg:col-span-3">
                        <div role="tablist" class="tabs tabs-box bg-base-200/60 mb-4">
                            {#each lineWorksMessages as m (m.uuid)}
                                <button
                                    type="button"
                                    role="tab"
                                    class="tab flex-1 text-xs whitespace-nowrap"
                                    class:tab-active={lineWorksMessageTab === m.uuid}
                                    disabled={lineworksNotifyMessageIsInvalid}
                                    onclick={() => (lineWorksMessageTab = m.uuid)}>
                                    {m.title}
                                </button>
                            {/each}
                        </div>
                        <p class="text-sm text-base-content/60 whitespace-pre-wrap break-all mb-4">
                            {lineworksNotifyMessage}
                        </p>
                        <div class="space-y-3">
                            <div class="flex flex-wrap items-center gap-2">
                                <span class="text-sm font-medium text-base-content/70"> 挿入 </span>
                                {#each LINE_WORKS_PLACEHOLDERS as ph (ph.token)}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs"
                                        onclick={() => insertLineWorksPlaceholder(ph.token)}
                                        disabled={disabledUpdPlaceholder && ph.kind === "upd"}>
                                        {ph.label}
                                    </button>
                                {/each}
                            </div>
                            <div class="flex flex-wrap items-center gap-2">
                                <span class="text-sm font-medium text-base-content/70"> 制御 </span>
                                {#each LINE_WORKS_CTRL_PLACEHOLDERS as ph (ph.token)}
                                    <button
                                        type="button"
                                        class="btn btn-outline btn-xs tooltip"
                                        data-tip={ph.tip}
                                        disabled={!selectedLineWorksMessage?.allows.ctrl}
                                        onclick={() =>
                                            insertLineWorksCtrlPlaceholder(ph.token, ph.backCnt)}>
                                        {ph.label}
                                    </button>
                                {/each}
                            </div>
                            <fieldset class="fieldset">
                                <legend class="fieldset-legend">本文</legend>
                                <textarea
                                    class="textarea min-h-40 font-mono text-sm leading-relaxed w-full"
                                    value={lineWorksMessageContent(lineWorksMessageTab)}
                                    oninput={(e) =>
                                        updateLineWorksMessageContent(
                                            lineWorksMessageTab,
                                            (e.currentTarget as HTMLTextAreaElement).value,
                                        )}
                                    bind:this={lineWorksMessageBodyEl}
                                    aria-label="本文"></textarea>
                            </fieldset>
                        </div>
                        <div class="flex justify-between gap-3 pt-4">
                            <div class="items-center">
                                {#if lineworksNotifyMessageIsInvalid}
                                    <p class="text-sm text-error" transition:fade>
                                        制御タグが閉じられていないか、入れ子になっています。修正するまでタブの移動と保存はできません。
                                    </p>
                                {/if}
                            </div>
                            <div class="flex shrink-0 gap-2">
                                <button
                                    type="button"
                                    class="btn"
                                    disabled={lineworksNotifyMessageIsInvalid}
                                    onclick={refreshLineWorksPreview}>
                                    プレビュー
                                </button>
                                <button
                                    type="button"
                                    class="btn btn-primary"
                                    disabled={lineworksNotifyMessageIsInvalid}
                                    onclick={saveLineWorksMessages}>
                                    保存
                                </button>
                            </div>
                        </div>
                    </div>
                    <div
                        class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm h-full lg:col-span-2">
                        <div class="join">
                            <button
                                type="button"
                                class="btn btn-xs join-item"
                                class:btn-active={lineWorksPreviewAudience === "mentor"}
                                onclick={() => (lineWorksPreviewAudience = "mentor")}
                                disabled={!selectedLineWorksMessage?.allows.ctrl}>
                                メンターへの通知文
                            </button>
                            <button
                                type="button"
                                class="btn btn-xs join-item"
                                class:btn-active={lineWorksPreviewAudience === "mentee"}
                                onclick={() => (lineWorksPreviewAudience = "mentee")}
                                disabled={!selectedLineWorksMessage?.allows.ctrl}>
                                メンティへの通知文
                            </button>
                        </div>
                        {#key lineWorksPreviewText}
                            <div class="chat chat-start mt-2">
                                <div class="chat-header flex gap-4 items-baseline">
                                    growlink
                                    <time class="text-xs opacity-50">
                                        {new Intl.DateTimeFormat("sv-SE", {
                                            timeZone: "Asia/Tokyo",
                                            year: "numeric",
                                            month: "2-digit",
                                            day: "2-digit",
                                            hour: "2-digit",
                                            minute: "2-digit",
                                        }).format(new Date())}
                                    </time>
                                </div>
                                <div class="chat-image avatar self-start mt-5">
                                    <div class="w-10 rounded-full">
                                        <Logo class="h-10 w-10 rounded-full" />
                                    </div>
                                </div>
                                {#if !lineWorksPreviewCutFailed}
                                    <div
                                        class="chat-bubble chat-bubble-info whitespace-pre-wrap break-all">
                                        <span in:typewriter|global={{ speed: 10 }}>
                                            {lineWorksPreviewText}
                                        </span>
                                    </div>
                                {:else}
                                    <div
                                        class="chat-bubble chat-bubble-error whitespace-pre-wrap break-all">
                                        制御タグの解析に失敗したため、プレビューを表示できません。
                                    </div>
                                {/if}
                            </div>
                        {/key}
                    </div>
                </div>
            {/if}
        {/if}
    </div>
</div>

<style>
    .chat-bubble:before {
        bottom: auto;
        height: 1rem;
        width: 1rem;
    }
    .chat-start .chat-bubble {
        border-end-start-radius: 0.25rem;
    }
</style>
