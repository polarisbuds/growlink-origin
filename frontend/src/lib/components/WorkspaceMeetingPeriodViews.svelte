<script lang="ts">
    import { withBase } from "$lib/path";
    import { statusBadge, statusLabel } from "$lib/status";
    import {
        workspace,
        type WorkspaceTab,
    } from "$lib/stores/workspaceTab.svelte";
    import {
        splitByMeetingPeriod,
        filterMeetingsByImplementedRange,
        canUserAnswerMeeting,
        userStatus,
        type MeetingListItem,
    } from "$lib/meeting-helpers";
    import {
        buildUserDepartmentMaps,
        departmentNameForUser,
        type PlanningDirectoryUser,
    } from "$lib/planning-directory";
    import WorkspacePerson from "$lib/components/WorkspacePerson.svelte";
    import ChevronRight from "lucide-svelte/icons/chevron-right";
    import { goto } from "$app/navigation";

    type PeriodKey = Exclude<WorkspaceTab, "all">;
    type MeetingTarget = "all" | "mentor" | "mentee";

    let {
        meetings,
        currentUserUuid,
        directoryUsers,
        meetingTarget: meetingTarget = $bindable<MeetingTarget>("all"),
        onMeetingTargetChange,
        filterDateFrom = $bindable(""),
        filterDateTo = $bindable(""),
    }: {
        meetings: MeetingListItem[];
        currentUserUuid?: string;
        directoryUsers: PlanningDirectoryUser[];
        meetingTarget?: MeetingTarget;
        onMeetingTargetChange?: () => void | Promise<void>;
        filterDateFrom?: string;
        filterDateTo?: string;
    } = $props();

    let deptMaps = $derived(buildUserDepartmentMaps(directoryUsers));

    let periodTab = $derived(workspace.workspaceTab);
    let viewMode = $derived(workspace.viewMode);

    let rangedMeetings = $derived(
        filterMeetingsByImplementedRange(
            meetings,
            filterDateFrom,
            filterDateTo,
        ),
    );
    let periods = $derived(splitByMeetingPeriod(rangedMeetings));

    const sections: {
        key: PeriodKey;
        tabLabel: string;
        sectionTitle: string;
        empty: string;
    }[] = [
        {
            key: "thisMonth",
            tabLabel: "今月",
            sectionTitle: "今月の面談",
            empty: "今月の面談はありません",
        },
        {
            key: "planned",
            tabLabel: "これから",
            sectionTitle: "予定済みの面談",
            empty: "予定されている面談はありません",
        },
        {
            key: "past",
            tabLabel: "これまで",
            sectionTitle: "過去の面談",
            empty: "面談の履歴はありません",
        },
    ];

    let activeSection = $derived(
        periodTab === "all"
            ? null
            : (sections.find((s) => s.key === periodTab) ?? sections[0]),
    );
    let singleItems = $derived(
        periodTab === "all" ? [] : periods[periodTab as PeriodKey],
    );

    async function gotoWithBase(to: string) {
        await goto(withBase(to));
    }
</script>

<div class="mt-6 flex flex-wrap items-end justify-between gap-3 w-full">
    <div role="tablist" class="tabs tabs-lifted max-w-2xl w-full">
        <button
            type="button"
            role="tab"
            class="tab"
            class:tab-active={periodTab === "all"}
            onclick={() => workspace.changeTab("all")}>
            すべて
            <div class="badge badge-sm">
                {rangedMeetings.length}
            </div>
        </button>
        {#each sections as section (section.key)}
            <button
                type="button"
                role="tab"
                class="tab"
                class:tab-active={periodTab === section.key}
                onclick={() => workspace.changeTab(section.key)}>
                {section.tabLabel}
                <div class="badge badge-sm">
                    {periods[section.key].length}
                </div>
            </button>
        {/each}
    </div>
    <div class="flex flex-wrap items-end justify-end gap-3">
        <label class="form-control">
            <span class="label-text text-xs">実施日（から）</span>
            <input
                type="date"
                class="input input-bordered input-sm"
                bind:value={filterDateFrom} />
        </label>
        <label class="form-control">
            <span class="label-text text-xs">実施日（まで）</span>
            <input
                type="date"
                class="input input-bordered input-sm"
                bind:value={filterDateTo} />
        </label>
        {#if onMeetingTargetChange}
            <label class="form-control">
                <span class="label-text text-xs">表示対象</span>
                <select
                    class="select select-bordered select-sm min-w-40"
                    bind:value={meetingTarget}
                    onchange={() => onMeetingTargetChange?.()}>
                    <option value="all">すべて</option>
                    <option value="mentor">自分がメンター</option>
                    <option value="mentee">自分がメンティー</option>
                </select>
            </label>
        {/if}
    </div>
</div>

{#snippet meetingTable(items: MeetingListItem[], empty: string)}
    <div
        class="overflow-x-auto rounded-3xl border border-base-300 bg-base-100 shadow-sm">
        <table class="table">
            <thead>
                <tr class="text-base-content/70">
                    <th>部署</th>
                    <th>メンター</th>
                    <th>部署</th>
                    <th>メンティー</th>
                    <th>テンプレート</th>
                    <th>状態</th>
                    <th>実施予定日</th>
                    <th class="text-right">操作</th>
                </tr>
            </thead>
            <tbody>
                {#each items as item (item.uuid)}
                    {@const mentor = item.pairing?.mentor ?? {}}
                    {@const mentee = item.pairing?.mentee ?? {}}
                    <tr
                        class="hover:bg-base-200/40 cursor-pointer"
                        onclick={() =>
                            gotoWithBase(`/plannings/meetings/${item.uuid}`)}
                        onkeydown={(e) =>
                            e.key === "Enter" &&
                            gotoWithBase(`/plannings/meetings/${item.uuid}`)}>
                        <td class="text-sm whitespace-nowrap">
                            {departmentNameForUser(
                                item.pairing?.mentor?.uuid,
                                deptMaps,
                            ) || "—"}
                        </td>
                        <td>
                            <WorkspacePerson
                                userUuid={item.pairing?.mentor?.uuid}
                                name={item.pairing?.mentor?.name}
                                status={userStatus(mentor)}
                                {directoryUsers}
                                {deptMaps}
                                showDepartment={false} />
                        </td>
                        <td class="text-sm whitespace-nowrap">
                            {departmentNameForUser(
                                item.pairing?.mentee?.uuid,
                                deptMaps,
                            ) || "—"}
                        </td>
                        <td>
                            <WorkspacePerson
                                userUuid={item.pairing?.mentee?.uuid}
                                name={item.pairing?.mentee?.name}
                                status={userStatus(mentee)}
                                {directoryUsers}
                                {deptMaps}
                                showDepartment={false} />
                        </td>
                        <td>{item.template?.title || "1on1"}</td>
                        <td>
                            <span
                                class="badge badge-sm {statusBadge(
                                    item.status ?? 0,
                                )}">
                                {statusLabel(item.status ?? 0)}
                            </span>
                        </td>
                        <td class="whitespace-nowrap">
                            {item.implementedAtString ?? "-"}
                        </td>
                        <td class="text-right">
                            <div class="flex flex-wrap justify-end gap-1">
                                {#if canUserAnswerMeeting(item, currentUserUuid)}
                                    <button class="btn btn-xs btn-primary">
                                        記入
                                    </button>
                                {:else}
                                    <button class="btn btn-xs btn-ghost">
                                        閲覧
                                    </button>
                                {/if}
                            </div>
                        </td>
                    </tr>
                {/each}
            </tbody>
        </table>
        {#if items.length === 0}
            <p class="p-8 text-center text-sm text-base-content/50">
                {empty}
            </p>
        {/if}
    </div>
{/snippet}

{#snippet meetingCards(items: MeetingListItem[], empty: string)}
    <div class="mt-4 grid gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        {#each items as item (item.uuid)}
            {@const mentor = item.pairing?.mentor ?? {}}
            {@const mentee = item.pairing?.mentee ?? {}}
            <div
                role="button"
                tabindex="0"
                class="group cursor-pointer rounded-3xl border border-base-300 bg-base-100 p-4 ;shadow-sm hover:border-primary/40 transition-colors"
                onclick={() => gotoWithBase(`/plannings/meetings/${item.uuid}`)}
                onkeydown={(e) =>
                    e.key === "Enter" &&
                    gotoWithBase(`/plannings/meetings/${item.uuid}`)}>
                <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0 flex-1">
                        <div class="flex w-full justify-between items-center">
                            <p class="text-sm text-base-content/70">
                                実施予定日: {item.implementedAtString ??
                                    "未指定"}
                            </p>
                            <span
                                class="badge shrink-0 {statusBadge(
                                    item.status ?? 0,
                                )}">
                                {statusLabel(item.status ?? 0)}
                            </span>
                        </div>
                        <h3 class="mt-2 font-semibold">
                            {item.template?.title || "1on1"}
                        </h3>
                        <div class="flex flex-1 w-full gap-2 mt-2">
                            <label class="cursor-pointer">
                                <p class="label-text text-xs">メンター</p>
                                <WorkspacePerson
                                    userUuid={mentor?.uuid}
                                    name={mentor?.name}
                                    status={userStatus(mentor)}
                                    nameCss="max-w-32"
                                    departmentCss="max-w-32"
                                    {directoryUsers}
                                    {deptMaps} />
                            </label>
                            <ChevronRight class="h-4 w-2 mt-4 self-center"
                            ></ChevronRight>
                            <label class="cursor-pointer">
                                <p class="label-text text-xs">メンティー</p>
                                <WorkspacePerson
                                    userUuid={mentee?.uuid}
                                    name={mentee?.name}
                                    status={userStatus(mentee)}
                                    nameCss="max-w-32"
                                    departmentCss="max-w-32"
                                    {directoryUsers}
                                    {deptMaps} />
                            </label>
                        </div>
                    </div>
                </div>
                <div class="mt-4 flex flex-wrap gap-2 items-center justify-end">
                    {#if canUserAnswerMeeting(item, currentUserUuid)}
                        <button class="btn btn-sm btn-primary">記入</button>
                    {:else}
                        <button class="btn btn-sm btn-ghost btn-outline">
                            閲覧
                        </button>
                    {/if}
                </div>
            </div>
        {/each}
        {#if items.length === 0}
            <div
                class="rounded-3xl border border-dashed border-base-300 bg-base-100 p-10 text-center text-sm text-base-content/50 md:col-span-2 xl:col-span-3">
                {empty}
            </div>
        {/if}
    </div>
{/snippet}

{#if periodTab === "all"}
    {#each sections as section, i (section.key)}
        {@const items = periods[section.key]}
        <section class={i === 0 ? "mt-4" : "mt-5"}>
            <h2 class="text-sm font-semibold text-base-content/70">
                {section.sectionTitle}
            </h2>
            {#if viewMode === "table"}
                <div class="mt-4">
                    {@render meetingTable(items, section.empty)}
                </div>
            {:else}
                {@render meetingCards(items, section.empty)}
            {/if}
        </section>
    {/each}
{:else if viewMode === "table"}
    <div class="mt-4">
        {@render meetingTable(
            singleItems,
            activeSection?.empty ?? "面談はありません",
        )}
    </div>
{:else}
    {@render meetingCards(
        singleItems,
        activeSection?.empty ?? "面談はありません",
    )}
{/if}
