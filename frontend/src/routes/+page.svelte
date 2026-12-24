<script lang="ts">
    import { onMount } from "svelte";
    import { api, apiGetCached } from "#lib/api";
    import { type MeetingListItem } from "#lib/meeting-helpers";
    import type { PlanningDirectoryUser } from "#lib/planning-directory";
    import WorkspaceMeetingPeriodViews from "#lib/components/WorkspaceMeetingPeriodViews.svelte";
    import { workspace } from "#lib/stores/workspaceTab.svelte";
    import { LayoutGrid, Share2, Table, UserRound } from "@lucide/svelte";

    let tab = $state<"own" | "shared">("own");
    let viewMode = $derived(workspace.viewMode);
    type MeetingTarget = "all" | "mentor" | "mentee";

    let ownMeetings = $state<MeetingListItem[]>([]);
    let meetingTarget = $state<MeetingTarget>("all");
    let sharedMeetings = $state<MeetingListItem[]>([]);
    let currentUserUuid = $state("");
    let directoryUsers = $state<PlanningDirectoryUser[]>([]);
    let filterDateFrom = $state("");
    let filterDateTo = $state("");

    async function loadOwnMeetings() {
        ownMeetings = await api<MeetingListItem[]>(
            "GET",
            `/api/v1/meetings/involved?target=${meetingTarget}`,
        );
    }

    async function onMeetingTargetChange() {
        await loadOwnMeetings();
    }

    onMount(async () => {
        const [shared, profile, directory] = await Promise.all([
            api<MeetingListItem[]>("GET", "/api/v1/meetings/shared"),
            api<{ email?: string }>("GET", "/api/v1/setting/profile"),
            apiGetCached<{ users?: PlanningDirectoryUser[] }>("/api/v1/planning/directory"),
            loadOwnMeetings(),
        ]);
        directoryUsers = directory.users || [];
        currentUserUuid = directory.users?.find((u) => u.email === profile.email)?.uuid || "";
        sharedMeetings = shared;
    });
</script>

<svelte:head><title>ワークスペース - Growlink</title></svelte:head>

<div class="flex flex-wrap items-center justify-between gap-4">
    <div>
        <h1 class="font-display text-2xl font-semibold">ワークスペース</h1>
        <p class="mt-1 text-sm text-base-content/60">あなたの1on1と共有された1on1</p>
    </div>
</div>

<div class="flex justify-between mt-6 w-full">
    <div role="tablist" class="tabs tabs-border max-w-3xl w-full">
        <button
            type="button"
            role="tab"
            class="tab flex-1 w-1/2 gap-2"
            class:tab-active={tab === "own"}
            onclick={() => (tab = "own")}>
            <UserRound class="size-4 shrink-0" aria-hidden="true" />
            あなたの1on1
        </button>
        <button
            type="button"
            role="tab"
            class="tab flex-1 w-1/2 gap-2"
            class:tab-active={tab === "shared"}
            onclick={() => (tab = "shared")}>
            <Share2 class="size-4 shrink-0" aria-hidden="true" />
            共有された1on1
        </button>
    </div>
    <div class="join">
        <button
            type="button"
            class="btn btn-sm join-item {viewMode === 'table' ? 'btn-primary' : 'btn-ghost'}"
            onclick={() => workspace.changeViewMode("table")}
            aria-label="テーブル表示">
            <Table class="h-4 w-4" />
        </button>
        <button
            type="button"
            class="btn btn-sm join-item {viewMode === 'card' ? 'btn-primary' : 'btn-ghost'}"
            onclick={() => workspace.changeViewMode("card")}
            aria-label="カード表示">
            <LayoutGrid class="h-4 w-4" />
        </button>
    </div>
</div>

{#if tab === "own"}
    <WorkspaceMeetingPeriodViews
        meetings={ownMeetings}
        {currentUserUuid}
        {directoryUsers}
        bind:meetingTarget
        {onMeetingTargetChange}
        bind:filterDateFrom
        bind:filterDateTo />
{:else}
    <WorkspaceMeetingPeriodViews
        meetings={sharedMeetings}
        {currentUserUuid}
        {directoryUsers}
        bind:filterDateFrom
        bind:filterDateTo />
{/if}
