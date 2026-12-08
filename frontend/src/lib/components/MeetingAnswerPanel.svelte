<script lang="ts">
    import { goto } from "$app/navigation";
    import { withBase } from "$lib/path";
    import { api, apiErrorMessage } from "$lib/api";
    import { showToast } from "$lib/toast";
    import MeetingSidePanel from "$lib/components/MeetingSidePanel.svelte";
    import {
        dualTopicRows,
        ownAnswerDrafts,
        type DualTopicRow,
        type MeetingPayload,
        type MeetingUserRef,
    } from "$lib/meeting-helpers";

    let {
        payload,
        uuid,
        implementedDate = $bindable(""),
        sharers = $bindable<MeetingUserRef[]>([]),
        reload,
    }: {
        payload: MeetingPayload;
        uuid?: string;
        implementedDate?: string;
        sharers?: MeetingUserRef[];
        reload: () => Promise<void>;
    } = $props();

    let drafts = $state<Record<string, string>>({});
    let savedDrafts = $state<Record<string, string>>({});
    let panelOpen = $state(true);

    let rows = $derived(dualTopicRows(payload));
    let viewerRole = $derived(payload.viewerRole ?? "viewer");
    let canWriteMentee = $derived(!!payload.canWriteAnswers);
    let canWriteMentor = $derived(!!payload.canWriteTopicComments);
    let showMentorAnswerForm = $derived(
        viewerRole === "mentor" && canWriteMentor,
    );
    let canEditImplementedDate = $derived(
        !!payload.canEditSharers || !!payload.canEdit,
    );
    let templateTitle = $derived(
        payload.meeting?.template?.title || "面談記入",
    );
    let templateDescription = $derived(
        payload.meeting?.template?.description?.trim() || "",
    );

    $effect(() => {
        const next = ownAnswerDrafts(payload, payload.viewerRole);
        drafts = next;
        savedDrafts = { ...next };
    });

    function rowKey(row: DualTopicRow) {
        return row.topic?.uuid ?? String(row.displayNo);
    }

    function draftsMatch(
        current: Record<string, string>,
        baseline: Record<string, string>,
    ): boolean {
        const keys = new Set([
            ...Object.keys(current),
            ...Object.keys(baseline),
        ]);
        for (const key of keys) {
            if ((current[key] ?? "") !== (baseline[key] ?? "")) {
                return false;
            }
        }
        return true;
    }

    let draftUnchanged = $derived(draftsMatch(drafts, savedDrafts));

    function answerPayload() {
        return rows
            .map((row) => {
                const topicUuid = row.topic?.uuid;
                if (!topicUuid) return null;
                return {
                    uuid: row.menteeAnswer?.uuid ?? "",
                    content: drafts[topicUuid] ?? "",
                    topic: { uuid: topicUuid },
                };
            })
            .filter(Boolean);
    }

    function mentorCommentPayload() {
        return rows
            .map((row) => {
                const topicUuid = row.topic?.uuid;
                if (!topicUuid) return null;
                const answerUuid = row.menteeAnswer?.uuid;
                if (!answerUuid) return null;
                return {
                    answerUuid,
                    content: drafts[topicUuid] ?? "",
                };
            })
            .filter(Boolean);
    }

    async function saveDraft() {
        await api("POST", `/api/v1/meetings/${uuid}/draft`, {
            answers: answerPayload(),
        });
        showToast("下書きを保存しました");
        await reload();
    }

    async function saveMentorComplete() {
        await api("POST", `/api/v1/meetings/${uuid}/complete`, {
            comments: mentorCommentPayload(),
        });
        showToast("保存し完了しました");
        await goto(withBase("/"));
    }

    async function submit() {
        try {
            await api("POST", `/api/v1/meetings/${uuid}/submit`, {
                answers: answerPayload(),
            });
            showToast("提出しました");
            await goto(withBase("/"));
        } catch (e) {
            showToast(apiErrorMessage(e, "提出に失敗しました"), "error");
        }
    }
</script>

<div class="flex items-center justify-between gap-4">
    <div>
        <h1 class="font-display text-2xl font-semibold">{templateTitle}</h1>
        {#if templateDescription}
            <p class="mt-1 text-xs text-base-content/50">
                {templateDescription}
            </p>
        {/if}
        <p class="mt-1 text-sm text-base-content/60">
            {#if showMentorAnswerForm}
                メンティーの回答を確認し、メンターとして記入できます
            {:else if canWriteMentee}
                各質問への回答を入力し、下書き保存または提出できます
            {:else}
                この面談への記入権限がありません
            {/if}
        </p>
    </div>
    <div class="flex justify-end items-center gap-2 max-w-7xl flex-wrap">
        {#if canWriteMentee}
            <button
                type="button"
                class="btn btn-sm btn-outline"
                disabled={draftUnchanged}
                onclick={saveDraft}>
                下書き保存
            </button>
            <button
                type="button"
                class="btn btn-sm btn-primary"
                onclick={submit}>
                提出
            </button>
        {:else if showMentorAnswerForm}
            <button
                type="button"
                class="btn btn-sm btn-primary"
                onclick={saveMentorComplete}>
                保存し完了する
            </button>
        {/if}
        <button
            type="button"
            class="btn btn-ghost btn-outline btn-sm shrink-0"
            onclick={() => goto(withBase("/"))}>
            戻る
        </button>
    </div>
</div>

<div class="mt-6 flex flex-col gap-6 lg:flex-row lg:items-start">
    <div class="min-w-0 flex-1 space-y-4">
        {#each rows as row, i (rowKey(row))}
            {@const topicUuid = row.topic?.uuid}
            <div
                class="rounded-3xl border border-base-300 bg-base-100 p-5 shadow-sm">
                <div class="flex items-start gap-2">
                    <span class="badge badge-primary badge-outline shrink-0">
                        Q{row.displayNo || i + 1}
                    </span>
                    <div
                        class="flex min-w-0 flex-1 items-center justify-between gap-3">
                        <div class="min-w-0">
                            <p class="font-medium leading-relaxed">
                                {row.topic?.question}
                            </p>
                            {#if row.topic?.description}
                                <p
                                    class="mt-1 whitespace-pre-wrap text-sm text-base-content/60">
                                    {row.topic.description}
                                </p>
                            {/if}
                        </div>
                        {#if row.topic?.isRequire}
                            <span
                                class="badge badge-error badge-outline badge-sm shrink-0">
                                回答必須
                            </span>
                        {/if}
                    </div>
                </div>

                {#if showMentorAnswerForm}
                    <div class="mt-4 space-y-3">
                        <div class="rounded-2xl bg-base-200/40 p-3">
                            <p
                                class="text-xs font-semibold text-base-content/60">
                                メンティー
                            </p>
                            {#if row.menteeAnswer?.content}
                                <p class="mt-1 whitespace-pre-wrap text-sm">
                                    {row.menteeAnswer.content}
                                </p>
                            {:else}
                                <p
                                    class="mt-1 text-sm italic text-base-content/40">
                                    （未回答）
                                </p>
                            {/if}
                        </div>
                        {#if topicUuid}
                            <div>
                                <p
                                    class="text-xs font-semibold text-base-content/60">
                                    メンター（あなた）
                                </p>
                                <textarea
                                    class="textarea textarea-bordered mt-1 w-full"
                                    rows="3"
                                    value={drafts[topicUuid] ?? ""}
                                    oninput={(e) => {
                                        drafts[topicUuid] =
                                            e.currentTarget.value;
                                    }}></textarea>
                            </div>
                        {/if}
                    </div>
                {:else if topicUuid && canWriteMentee}
                    <textarea
                        class="textarea textarea-bordered mt-3 w-full"
                        rows="3"
                        value={drafts[topicUuid] ?? ""}
                        oninput={(e) => {
                            drafts[topicUuid] = e.currentTarget.value;
                        }}></textarea>
                {/if}
            </div>
        {:else}
            <p class="text-sm text-base-content/60">
                表示できる質問がありません
            </p>
        {/each}
    </div>

    <MeetingSidePanel
        bind:open={panelOpen}
        {uuid}
        bind:implementedDate
        mentor={payload.meeting?.pairing?.mentor}
        mentee={payload.meeting?.pairing?.mentee}
        bind:sharers
        canEditSharers={!!payload.canEditSharers}
        {canEditImplementedDate} />
</div>
