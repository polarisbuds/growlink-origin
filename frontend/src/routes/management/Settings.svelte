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
        loadPeriodicMeetingIgnores,
        createPeriodicMeetingIgnore,
        deletePeriodicMeetingIgnore,
        formatTokyoDate,
        formatTokyoDateTime,
        tokyoYmdFromISO,
        tokyoDayStartISO,
        tokyoDayEndISO,
        parseCallyRange,
        ymdInIgnoreRange,
        callyRangeOverlapsExistingIgnores,
        type RemindSettings,
        type LineWorksMessageRow,
        type PeriodicMeetingIgnoreRow,
    } from "#lib/management-notifies";
    import UserIcon from "#lib/components/UserIcon.svelte";
    import {
        CalendarDays,
        CalendarOff,
        MessageSquareText,
        Plus,
        Send,
        Trash2,
    } from "@lucide/svelte";
    import "cally";

    const MODAL_CLOSE_MS = 320;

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
        periodicMeetingIgnores = $bindable<PeriodicMeetingIgnoreRow[]>([]),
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

    type CallyRangeEl = HTMLElement & {
        value: string;
        getDayParts?: (date: Date) => string;
        isDateDisallowed?: (date: Date) => boolean;
    };

    let remindSection = $state<"send" | "messages" | "ignore">("send");
    let calendarViewOpen = $state(false);
    let calendarViewMounted = $state(false);
    let calendarViewUnmountTimer: ReturnType<typeof setTimeout> | null = null;
    let createIgnoreMounted = $state(false);
    let createIgnoreUnmountTimer: ReturnType<typeof setTimeout> | null = null;
    let calendarViewCal = $state<CallyRangeEl | null>(null);
    let calendarViewYearMonth = $state("");
    let createIgnoreYearMonth = $state("");
    let createIgnoreOpen = $state(false);
    let createIgnoreCal = $state<CallyRangeEl | null>(null);
    let createIgnoreRange = $state("");
    let createIgnoreDescription = $state("");
    let createIgnoreSaving = $state(false);
    let deleteIgnoreOpen = $state(false);
    let deleteIgnoreTarget = $state<PeriodicMeetingIgnoreRow | null>(null);
    let deleteIgnoreSaving = $state(false);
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

    function calendarDayYmd(date: Date): string {
        const y = date.getUTCFullYear();
        const m = String(date.getUTCMonth() + 1).padStart(2, "0");
        const d = String(date.getUTCDate()).padStart(2, "0");
        return `${y}-${m}-${d}`;
    }

    const CALENDAR_SELECT_YEARS = 5;

    function tokyoYearMonthNow(): string {
        return tokyoYmdFromISO(new Date().toISOString()).slice(0, 7);
    }

    function parseYearMonth(ym: string): { year: number; month: number } {
        const [y, m] = ym.split("-");
        return { year: Number(y), month: Number(m) };
    }

    function calendarYearOptions(anchorYm: string): number[] {
        const anchorYear = parseYearMonth(anchorYm).year;
        const half = Math.floor(CALENDAR_SELECT_YEARS / 2);
        const years: number[] = [];
        for (let idx = 0; idx < CALENDAR_SELECT_YEARS; idx++) {
            years.push(anchorYear - half + idx);
        }
        return years;
    }

    const calendarMonthOptions = Array.from({ length: 12 }, (_, idx) => idx + 1);

    function yearMonthFocusedDate(ym: string): string {
        return `${ym}-01`;
    }

    type CallyPageChangeDetail = { start: Date; end: Date };

    function syncYearMonthFromPageChange(
        detail: CallyPageChangeDetail,
        setYm: (ym: string) => void,
        currentYm: string,
    ) {
        const ym = calendarDayYmd(detail.start).slice(0, 7);
        if (ym !== currentYm) setYm(ym);
    }

    function setCalendarViewYearMonth(ym: string) {
        calendarViewYearMonth = ym;
    }

    function setCreateIgnoreYearMonth(ym: string) {
        createIgnoreYearMonth = ym;
    }

    function onCalendarViewPageChange(e: Event) {
        const detail = (e as CustomEvent<CallyPageChangeDetail>).detail;
        syncYearMonthFromPageChange(detail, setCalendarViewYearMonth, calendarViewYearMonth);
    }

    function onCreateIgnorePageChange(e: Event) {
        const detail = (e as CustomEvent<CallyPageChangeDetail>).detail;
        syncYearMonthFromPageChange(detail, setCreateIgnoreYearMonth, createIgnoreYearMonth);
    }

    function onCalendarViewYearSelect(e: Event) {
        const year = Number((e.currentTarget as HTMLSelectElement).value);
        const { month } = parseYearMonth(calendarViewYearMonth);
        setCalendarViewYearMonth(`${year}-${String(month).padStart(2, "0")}`);
    }

    function onCalendarViewMonthSelect(e: Event) {
        const month = Number((e.currentTarget as HTMLSelectElement).value);
        const { year } = parseYearMonth(calendarViewYearMonth);
        setCalendarViewYearMonth(`${year}-${String(month).padStart(2, "0")}`);
    }

    function onCreateIgnoreYearSelect(e: Event) {
        const year = Number((e.currentTarget as HTMLSelectElement).value);
        const { month } = parseYearMonth(createIgnoreYearMonth);
        setCreateIgnoreYearMonth(`${year}-${String(month).padStart(2, "0")}`);
    }

    function onCreateIgnoreMonthSelect(e: Event) {
        const month = Number((e.currentTarget as HTMLSelectElement).value);
        const { year } = parseYearMonth(createIgnoreYearMonth);
        setCreateIgnoreYearMonth(`${year}-${String(month).padStart(2, "0")}`);
    }

    function existingIgnoreYmdRanges() {
        return periodicMeetingIgnores.map((row) => ({
            from: tokyoYmdFromISO(row.ignoredAtFrom),
            to: tokyoYmdFromISO(row.ignoredAtTo),
        }));
    }

    function isYmdInExistingIgnoreRanges(ymd: string, ranges: { from: string; to: string }[]) {
        for (let idx = 0; idx < ranges.length; idx++) {
            const r = ranges[idx];
            if (ymdInIgnoreRange(ymd, r.from, r.to)) return true;
        }
        return false;
    }

    function applyIgnoredRangesToCalendar(el: CallyRangeEl | null) {
        if (!el) return;
        const ranges = existingIgnoreYmdRanges();
        el.getDayParts = (date: Date) => {
            const ymd = calendarDayYmd(date);
            return isYmdInExistingIgnoreRanges(ymd, ranges) ? "ignored" : "";
        };
        el.isDateDisallowed = () => true;
    }

    function applyCreateIgnoredRangesToCalendar(el: CallyRangeEl | null) {
        if (!el) return;
        const ranges = existingIgnoreYmdRanges();
        el.getDayParts = (date: Date) => {
            const ymd = calendarDayYmd(date);
            return isYmdInExistingIgnoreRanges(ymd, ranges) ? "ignored" : "";
        };
        el.isDateDisallowed = (date: Date) =>
            isYmdInExistingIgnoreRanges(calendarDayYmd(date), ranges);
    }

    const parsedCreateIgnoreRange = $derived(parseCallyRange(createIgnoreRange));
    const createIgnoreRangeOverlaps = $derived(
        parsedCreateIgnoreRange === null
            ? false
            : callyRangeOverlapsExistingIgnores(parsedCreateIgnoreRange, periodicMeetingIgnores),
    );

    $effect(() => {
        if (!calendarViewMounted) return;
        calendarViewYearMonth;
        periodicMeetingIgnores;
        applyIgnoredRangesToCalendar(calendarViewCal);
    });

    $effect(() => {
        if (!createIgnoreMounted) return;
        createIgnoreYearMonth;
        periodicMeetingIgnores;
        applyCreateIgnoredRangesToCalendar(createIgnoreCal);
    });

    $effect(() => {
        return () => {
            clearCalendarViewUnmountTimer();
            clearCreateIgnoreUnmountTimer();
        };
    });

    function clearCalendarViewUnmountTimer() {
        if (calendarViewUnmountTimer === null) return;
        clearTimeout(calendarViewUnmountTimer);
        calendarViewUnmountTimer = null;
    }

    function openCalendarView() {
        clearCalendarViewUnmountTimer();
        calendarViewYearMonth = tokyoYearMonthNow();
        calendarViewMounted = true;
        calendarViewOpen = true;
    }

    function closeCalendarView() {
        calendarViewOpen = false;
        clearCalendarViewUnmountTimer();
        calendarViewUnmountTimer = setTimeout(() => {
            calendarViewMounted = false;
            calendarViewUnmountTimer = null;
        }, MODAL_CLOSE_MS);
    }

    function beginDeleteModalClose(afterClose?: () => void | Promise<void>) {
        deleteIgnoreOpen = false;
        setTimeout(() => {
            deleteIgnoreTarget = null;
            void afterClose?.();
        }, MODAL_CLOSE_MS);
    }

    function clearCreateIgnoreUnmountTimer() {
        if (createIgnoreUnmountTimer === null) return;
        clearTimeout(createIgnoreUnmountTimer);
        createIgnoreUnmountTimer = null;
    }

    function openCreateIgnore() {
        if (createIgnoreSaving) return;
        clearCreateIgnoreUnmountTimer();
        createIgnoreRange = "";
        createIgnoreDescription = "";
        createIgnoreYearMonth = tokyoYearMonthNow();
        createIgnoreMounted = true;
        createIgnoreOpen = true;
    }

    function hideCreateIgnore() {
        createIgnoreOpen = false;
        clearCreateIgnoreUnmountTimer();
        createIgnoreUnmountTimer = setTimeout(() => {
            createIgnoreMounted = false;
            createIgnoreUnmountTimer = null;
        }, MODAL_CLOSE_MS);
    }

    function closeCreateIgnore() {
        if (createIgnoreSaving) return;
        hideCreateIgnore();
    }

    function onCreateRangeChange(e: Event) {
        const el = e.currentTarget as CallyRangeEl;
        createIgnoreRange = el.value ?? "";
    }

    async function saveCreateIgnore() {
        const range = parsedCreateIgnoreRange;
        const description = createIgnoreDescription.trim();
        if (
            !range ||
            description === "" ||
            callyRangeOverlapsExistingIgnores(range, periodicMeetingIgnores)
        ) {
            return;
        }
        createIgnoreSaving = true;
        try {
            await createPeriodicMeetingIgnore({
                description,
                ignoredAtFrom: tokyoDayStartISO(range.from),
                ignoredAtTo: tokyoDayEndISO(range.to),
            });
            const rows = await loadPeriodicMeetingIgnores();
            periodicMeetingIgnores = rows;
            hideCreateIgnore();
            showToast("除外期間を追加しました");
        } catch (e) {
            showToast(apiErrorMessage(e, "除外期間の追加に失敗しました"), "error");
        } finally {
            createIgnoreSaving = false;
        }
    }

    function askDeleteIgnore(row: PeriodicMeetingIgnoreRow) {
        deleteIgnoreTarget = row;
        deleteIgnoreOpen = true;
    }

    function closeDeleteIgnore() {
        if (deleteIgnoreSaving) return;
        beginDeleteModalClose();
    }

    async function confirmDeleteIgnore() {
        const row = deleteIgnoreTarget;
        if (!row || deleteIgnoreSaving) return;
        deleteIgnoreSaving = true;
        try {
            await deletePeriodicMeetingIgnore(row.uuid);
            beginDeleteModalClose(async () => {
                periodicMeetingIgnores = await loadPeriodicMeetingIgnores();
                showToast("除外期間を削除しました");
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "除外期間の削除に失敗しました"), "error");
        } finally {
            deleteIgnoreSaving = false;
        }
    }

    function onIgnoreKeydown(e: KeyboardEvent) {
        if (e.key !== "Escape") return;
        if (calendarViewOpen) {
            closeCalendarView();
            return;
        }
        if (deleteIgnoreOpen) {
            closeDeleteIgnore();
            return;
        }
        if (createIgnoreOpen) closeCreateIgnore();
    }
</script>

<svelte:window onkeydown={onIgnoreKeydown} />

<div class="mt-6">
    <div role="tablist" class="tabs tabs-border mb-4 max-w-4xl w-full">
        <button
            type="button"
            role="tab"
            class="tab flex-1 gap-2"
            class:tab-active={remindSection === "send"}
            onclick={() => (remindSection = "send")}>
            <Send class="size-4 shrink-0" aria-hidden="true" />
            リマインド送信
        </button>
        <button
            type="button"
            role="tab"
            class="tab flex-1 gap-2"
            class:tab-active={remindSection === "messages"}
            onclick={() => (remindSection = "messages")}>
            <MessageSquareText class="size-4 shrink-0" aria-hidden="true" />
            LINE WORKS通知文
        </button>
        <button
            type="button"
            role="tab"
            class="tab flex-1 gap-2"
            class:tab-active={remindSection === "ignore"}
            onclick={() => (remindSection = "ignore")}>
            <CalendarOff class="size-4 shrink-0" aria-hidden="true" />
            月次面談作成(自動)
        </button>
    </div>

    <div
        class:max-w-5xl={remindSection !== "messages"}
        class:max-w-7xl={remindSection === "messages"}>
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
                            <legend class="fieldset-legend"> リマインド通知送信開始週 </legend>
                            <select
                                class="select w-full cursor-pointer"
                                bind:value={remind.notifyStartWeek}
                                aria-label="送信開始週">
                                {#each [1, 2, 3, 4, 5] as n (n)}
                                    <option value={n}>{`第 ${n} 週目から通知`}</option>
                                {/each}
                            </select>
                        </fieldset>
                        <fieldset class="fieldset w-full">
                            <legend class="fieldset-legend">
                                送信曜日 ※祝日の場合は翌日に送信されます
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
            {:else if remindSection === "messages"}
                <div class="grid items-start gap-4 grid-cols-5 lg:grid-cols-6">
                    <div
                        class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm col-span-3 lg:col-span-4">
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
                        class="rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm h-full col-span-2">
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
            {:else}
                <div class="flex flex-wrap items-center mb-4 justify-end gap-2">
                    <button
                        type="button"
                        class="btn btn-sm btn-outline gap-2"
                        onclick={openCalendarView}>
                        <CalendarDays class="h-4 w-4" aria-hidden="true" />
                        カレンダーで確認
                    </button>
                    <button
                        type="button"
                        class="btn btn-sm btn-primary gap-2"
                        onclick={openCreateIgnore}>
                        <Plus class="h-4 w-4" aria-hidden="true" />
                        追加
                    </button>
                </div>
                <div class="rounded-3xl border border-base-300 bg-base-100 p-4 shadow-sm space-y-4">
                    {#if periodicMeetingIgnores.length === 0}
                        <p class="text-sm text-base-content/60">除外期間はまだありません。</p>
                    {:else}
                        <div class="overflow-x-auto">
                            <table class="table">
                                <thead>
                                    <tr>
                                        <th>除外期間</th>
                                        <th>説明</th>
                                        <th>作成者</th>
                                        <th>作成日時</th>
                                        <th class="w-16"></th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {#each periodicMeetingIgnores as row (row.uuid)}
                                        <tr>
                                            <td class="whitespace-nowrap">
                                                {formatTokyoDate(row.ignoredAtFrom)}
                                                〜
                                                {formatTokyoDate(row.ignoredAtTo)}
                                            </td>
                                            <td class="whitespace-pre-wrap break-all">
                                                {row.description}
                                            </td>
                                            <td>
                                                <div class="flex items-center gap-3 min-w-40">
                                                    <UserIcon
                                                        uuid={row.createdByUserUuid || null}
                                                        text={row.createdByUserName || "?"}
                                                        width={36}
                                                        height={36}
                                                        alt="" />
                                                    <span class="font-medium">
                                                        {row.createdByUserName || "—"}
                                                    </span>
                                                </div>
                                            </td>
                                            <td class="whitespace-nowrap">
                                                {formatTokyoDateTime(row.createdAt)}
                                            </td>
                                            <td class="text-right">
                                                <button
                                                    type="button"
                                                    class="btn btn-ghost btn-sm text-error"
                                                    onclick={() => askDeleteIgnore(row)}
                                                    aria-label="削除">
                                                    <Trash2 class="h-4 w-4" />
                                                </button>
                                            </td>
                                        </tr>
                                    {/each}
                                </tbody>
                            </table>
                        </div>
                    {/if}
                </div>
            {/if}
        {/if}
    </div>
</div>

<dialog class="modal" class:modal-open={calendarViewOpen}>
    <div class="modal-box w-11/12 max-w-5xl">
        <h3 class="font-bold text-lg">除外期間範囲カレンダー</h3>
        <p class="mt-1 text-sm text-base-content/60">
            登録済みの除外期間を2か月分のカレンダーで確認できます。
        </p>
        <div class="mt-4 overflow-x-auto">
            {#if calendarViewMounted}
                {@const viewYm = parseYearMonth(calendarViewYearMonth)}
                {#key calendarViewYearMonth}
                    <calendar-range
                        bind:this={calendarViewCal}
                        class="cally ignore-cal-range ignore-overview w-full min-w-[18rem] bg-base-100 border border-base-300 shadow-lg rounded-box p-4"
                        months={2}
                        locale="ja-JP"
                        first-day-of-week={7}
                        show-outside-days
                        focused-date={yearMonthFocusedDate(calendarViewYearMonth)}
                        onpagechange={onCalendarViewPageChange}>
                        <svg
                            aria-label="前へ"
                            class="fill-current size-4"
                            slot="previous"
                            viewBox="0 0 24 24">
                            <path d="M15.75 19.5 8.25 12l7.5-7.5"></path>
                        </svg>
                        <svg
                            aria-label="次へ"
                            class="fill-current size-4"
                            slot="next"
                            viewBox="0 0 24 24">
                            <path d="m8.25 4.5 7.5 7.5-7.5 7.5"></path>
                        </svg>
                        <div
                            slot="heading"
                            class="flex flex-row flex-nowrap items-center justify-center gap-4 w-full">
                            <select
                                class="select select-sm cursor-pointer w-auto min-w-28"
                                aria-label="年"
                                value={viewYm.year}
                                onchange={onCalendarViewYearSelect}>
                                {#each calendarYearOptions(calendarViewYearMonth) as y (y)}
                                    <option value={y}>{y}年</option>
                                {/each}
                            </select>
                            <select
                                class="select select-sm cursor-pointer w-auto min-w-28"
                                aria-label="月"
                                value={viewYm.month}
                                onchange={onCalendarViewMonthSelect}>
                                {#each calendarMonthOptions as m (m)}
                                    <option value={m}>{m}月</option>
                                {/each}
                            </select>
                        </div>
                        <calendar-month></calendar-month>
                        <calendar-month offset={1}></calendar-month>
                    </calendar-range>
                {/key}
            {/if}
        </div>
        <div class="modal-action">
            <button type="button" class="btn" onclick={closeCalendarView}>閉じる</button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={closeCalendarView}> close </button>
    </form>
</dialog>

<dialog class="modal" class:modal-open={createIgnoreOpen}>
    <div class="modal-box w-11/12 max-w-5xl">
        <h3 class="font-bold text-lg">除外期間を追加</h3>
        <p class="mt-1 text-sm text-base-content/60">
            カレンダーで開始日と終了日を選び、除外する理由を入力します。
        </p>
        <div class="mt-4">
            {#if createIgnoreMounted}
                {@const createYm = parseYearMonth(createIgnoreYearMonth)}
                {#key createIgnoreYearMonth}
                    <calendar-range
                        bind:this={createIgnoreCal}
                        class="cally ignore-cal-range ignore-overview w-full min-w-[18rem] bg-base-100 border border-base-300 shadow-lg rounded-box p-4"
                        months={2}
                        locale="ja-JP"
                        first-day-of-week={7}
                        show-outside-days
                        value={createIgnoreRange}
                        focused-date={yearMonthFocusedDate(createIgnoreYearMonth)}
                        onchange={onCreateRangeChange}
                        onpagechange={onCreateIgnorePageChange}>
                        <svg
                            aria-label="前へ"
                            class="fill-current size-4"
                            slot="previous"
                            viewBox="0 0 24 24">
                            <path d="M15.75 19.5 8.25 12l7.5-7.5"></path>
                        </svg>
                        <svg
                            aria-label="次へ"
                            class="fill-current size-4"
                            slot="next"
                            viewBox="0 0 24 24">
                            <path d="m8.25 4.5 7.5 7.5-7.5 7.5"></path>
                        </svg>
                        <div
                            slot="heading"
                            class="flex flex-row flex-nowrap items-center justify-center gap-4 w-full">
                            <select
                                class="select select-sm cursor-pointer w-auto min-w-28"
                                aria-label="年"
                                value={createYm.year}
                                onchange={onCreateIgnoreYearSelect}>
                                {#each calendarYearOptions(createIgnoreYearMonth) as y (y)}
                                    <option value={y}>{y}年</option>
                                {/each}
                            </select>
                            <select
                                class="select select-sm cursor-pointer w-auto min-w-28"
                                aria-label="月"
                                value={createYm.month}
                                onchange={onCreateIgnoreMonthSelect}>
                                {#each calendarMonthOptions as m (m)}
                                    <option value={m}>{m}月</option>
                                {/each}
                            </select>
                        </div>
                        <calendar-month></calendar-month>
                        <calendar-month offset={1}></calendar-month>
                    </calendar-range>
                {/key}
            {/if}
        </div>
        <fieldset class="fieldset mt-4">
            <legend class="fieldset-legend">
                除外理由
                <span class="badge badge-error badge-outline badge-sm shrink-0"> 必須 </span>
            </legend>
            <textarea
                class="textarea min-h-24 w-full"
                bind:value={createIgnoreDescription}
                aria-label="除外理由"></textarea>
        </fieldset>
        <div class="modal-action">
            <button type="button" class="btn" onclick={closeCreateIgnore}>閉じる</button>
            <button
                type="button"
                class="btn btn-primary"
                disabled={createIgnoreSaving ||
                    createIgnoreDescription.trim() === "" ||
                    parsedCreateIgnoreRange === null ||
                    createIgnoreRangeOverlaps}
                onclick={saveCreateIgnore}>
                作成
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={closeCreateIgnore}> close </button>
    </form>
</dialog>

<dialog class="modal" class:modal-open={deleteIgnoreOpen}>
    <div class="modal-box">
        <h3 class="font-bold">除外期間を削除しますか</h3>
        {#if deleteIgnoreTarget}
            <p class="py-4 text-sm text-base-content/80">
                {formatTokyoDate(deleteIgnoreTarget.ignoredAtFrom)} 〜
                {formatTokyoDate(deleteIgnoreTarget.ignoredAtTo)}
            </p>
        {/if}
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={closeDeleteIgnore}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-error"
                disabled={deleteIgnoreSaving}
                onclick={confirmDeleteIgnore}>
                削除
            </button>
        </div>
    </div>
    <form
        method="dialog"
        class="modal-backdrop backdrop-blur-[0px] transition duration-300 ease-out motion-reduce:transition-none in-[.modal-open]:backdrop-blur-sm">
        <button type="button" onclick={closeDeleteIgnore}>close</button>
    </form>
</dialog>

<style>
    .chat-bubble:before {
        bottom: auto;
        height: 1rem;
        width: 1rem;
    }
    .chat-start .chat-bubble {
        border-end-start-radius: 0.25rem;
    }
    .ignore-cal-range::part(months) {
        display: flex;
        flex-direction: column;
        gap: 1.25rem;
        align-items: center;
        justify-content: center;
        width: 100%;
    }
    @media (min-width: 768px) {
        .ignore-cal-range::part(months) {
            flex-direction: row;
            align-items: flex-start;
            justify-content: center;
        }
    }
    .ignore-cal-range::part(heading) {
        display: flex;
        justify-content: center;
        min-width: 0;
    }
    .ignore-overview::part(ignored),
    calendar-month::part(ignored) {
        background-color: var(--color-error);
        color: var(--color-error-content);
        border-radius: 0.375rem;
        opacity: 1;
    }
    .ignore-overview calendar-month::part(disallowed) {
        opacity: 1;
    }
</style>
