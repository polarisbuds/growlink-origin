<script lang="ts">
    import { withBase } from "#lib/path";
    import { statusBadge, statusLabel } from "#lib/status";
    import { workspace, type WorkspaceTab } from "#lib/stores/workspaceTab.svelte";
    import {
        splitByMeetingPeriod,
        filterMeetingsByScheduledRange,
        canUserAnswerMeeting,
        userStatus,
        meetingListDateLabel,
        type MeetingListItem,
    } from "#lib/meeting-helpers";
    import {
        buildUserDepartmentMaps,
        departmentNameForUser,
        type PlanningDirectoryUser,
    } from "#lib/planning-directory";
    import WorkspacePerson from "#lib/components/WorkspacePerson.svelte";
    import { loadAvatarIcons } from "#lib/avatar-icons";
    import { CalendarDays, CalendarClock, RotateCcwClock, LayoutList } from "@lucide/svelte";
    import { goto } from "$app/navigation";
    import type { Component } from "svelte";
    import type { LucideProps } from "@lucide/svelte";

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
        filterMeetingsByScheduledRange(meetings, filterDateFrom, filterDateTo),
    );
    let periods = $derived(splitByMeetingPeriod(rangedMeetings));

    $effect(() => {
        const uuids: string[] = [];
        for (let idx = 0; idx < rangedMeetings.length; idx++) {
            const m = rangedMeetings[idx];
            if (m.pairing?.mentor?.uuid) uuids.push(m.pairing.mentor.uuid);
            if (m.pairing?.mentee?.uuid) uuids.push(m.pairing.mentee.uuid);
        }
        void loadAvatarIcons(uuids);
    });

    const sections: {
        key: PeriodKey;
        tabLabel: string;
        sectionTitle: string;
        empty: string;
        icon: Component<LucideProps>;
    }[] = [
        {
            key: "thisMonth",
            tabLabel: "今月",
            sectionTitle: "今月の面談",
            empty: "今月の面談はありません",
            icon: CalendarDays,
        },
        {
            key: "planned",
            tabLabel: "これから",
            sectionTitle: "予定済みの面談",
            empty: "予定されている面談はありません",
            icon: CalendarClock,
        },
        {
            key: "past",
            tabLabel: "これまで",
            sectionTitle: "過去の面談",
            empty: "面談の履歴はありません",
            icon: RotateCcwClock,
        },
    ];

    let activeSection = $derived(
        periodTab === "all" ? null : (sections.find((s) => s.key === periodTab) ?? sections[0]),
    );
    let singleItems = $derived(periodTab === "all" ? [] : periods[periodTab as PeriodKey]);

    function implementedAtTitle(status: number | undefined): string {
        if (status === 3) return "実施日";
        return "実施予定日";
    }

    async function gotoWithBase(to: string) {
        await goto(withBase(to));
    }

    function showAllColumns(target: MeetingTarget): boolean {
        return target === "all";
    }

    function showMenteeColumns(target: MeetingTarget): boolean {
        return target === "mentor";
    }

    function showMentorColumns(target: MeetingTarget): boolean {
        return target === "mentee";
    }

    let isAllTarget = $derived(meetingTarget === "all");
    const meetingRowBase =
        "grid grid-cols-12 items-center *:min-w-0 *:overflow-hidden *:px-2 lg:*:px-3";
    let meetingRow = $derived(`${meetingRowBase} lg:grid-cols-14`);
    let deptCol = $derived(
        isAllTarget
            ? "hidden md:block md:col-span-3 lg:col-span-3"
            : "hidden md:block md:col-span-4 lg:col-span-5",
    );
    let menteeColHeader = $derived(
        isAllTarget
            ? "col-span-4 md:col-span-3 lg:col-span-3"
            : "col-span-7 md:col-span-4 lg:col-span-3",
    );
    let mentorColHeader = $derived(isAllTarget ? "col-span-3 md:col-span-2 lg:col-span-2" : "");
    let menteeCol = $derived(
        isAllTarget
            ? "col-span-4 md:col-span-3 lg:col-span-3 py-2"
            : "col-span-7 md:col-span-4 lg:col-span-3 py-2",
    );
    let mentorCol = $derived(isAllTarget ? "col-span-3 md:col-span-2 lg:col-span-2 py-2" : "");
    let dateCol = $derived(
        isAllTarget
            ? "col-span-3 md:col-span-2 lg:col-span-2"
            : "col-span-3 md:col-span-2 lg:col-span-2",
    );
    const templateCol = "hidden lg:block lg:col-span-2";
    const statusCol = "col-span-1";
    const actionCol = "col-span-1";
</script>

<div class="mt-6 flex flex-wrap items-end justify-between gap-3 w-full">
    <div role="tablist" class="tabs tabs-lift max-w-3xl sm:max-w-2xl w-full">
        <button
            type="button"
            role="tab"
            class="tab flex-1 gap-2"
            class:tab-active={periodTab === "all"}
            onclick={() => workspace.changeTab("all")}>
            <LayoutList class="size-4 shrink-0" aria-hidden="true" />
            すべて
            <div class="badge badge-sm">
                {rangedMeetings.length}
            </div>
        </button>
        {#each sections as section (section.key)}
            <button
                type="button"
                role="tab"
                class="tab flex-1 gap-2"
                class:tab-active={periodTab === section.key}
                onclick={() => workspace.changeTab(section.key)}>
                <section.icon class="size-4 shrink-0" aria-hidden="true" />
                {section.tabLabel}
                <div class="badge badge-sm">
                    {periods[section.key].length}
                </div>
            </button>
        {/each}
    </div>
    <div class="flex flex-wrap items-end justify-end gap-3">
        <fieldset class="fieldset">
            <legend class="fieldset-legend">実施日（から）</legend>
            <input
                type="date"
                class="input input-sm"
                bind:value={filterDateFrom}
                aria-label="実施日（から）" />
        </fieldset>
        <fieldset class="fieldset">
            <legend class="fieldset-legend">実施日（まで）</legend>
            <input
                type="date"
                class="input input-sm"
                bind:value={filterDateTo}
                aria-label="実施日（まで）" />
        </fieldset>
        {#if onMeetingTargetChange}
            <fieldset class="fieldset">
                <legend class="fieldset-legend">表示対象</legend>
                <select
                    class="select select-sm min-w-40 cursor-pointer"
                    bind:value={meetingTarget}
                    onchange={() => onMeetingTargetChange?.()}
                    aria-label="表示対象">
                    <option value="all">すべて</option>
                    <option value="mentor">自分がメンター</option>
                    <option value="mentee">自分がメンティ</option>
                </select>
            </fieldset>
        {/if}
    </div>
</div>

{#snippet meetingTable(items: MeetingListItem[], empty: string)}
    <div class="mt-4">
        <div class="overflow-x-auto rounded-3xl border border-base-300 bg-base-100 shadow-sm">
            <table class="table w-full block! [&_thead]:contents [&_tbody]:contents">
                <thead>
                    <tr class="bg-base-100 text-base-content/70 {meetingRow}">
                        <th class="font-semibold {deptCol}">部署</th>
                        {#if showAllColumns(meetingTarget)}
                            <th class="font-semibold {menteeColHeader}">メンティー</th>
                            <th class="font-semibold {mentorColHeader}">メンター</th>
                        {:else}
                            <th class="font-semibold {menteeColHeader}">
                                {meetingTarget === "mentee" ? "メンティ" : "メンター"}
                            </th>
                        {/if}
                        <th class="font-semibold {dateCol}">実施予定日</th>
                        <th class="font-semibold {templateCol}">テンプレート</th>
                        <th class="font-semibold {statusCol}">状態</th>
                        <th class="text-right {actionCol}">操作</th>
                    </tr>
                </thead>
                <tbody>
                    {#each items as item (item.uuid)}
                        <tr
                            class="hover:bg-base-200/40 cursor-pointer {meetingRow}"
                            onclick={() => gotoWithBase(`/meetings/${item.uuid}`)}
                            onkeydown={(e) =>
                                e.key === "Enter" && gotoWithBase(`/meetings/${item.uuid}`)}>
                            {#if showAllColumns(meetingTarget)}
                                {@const mentee = item.pairing?.mentee ?? {}}
                                {@const mentor = item.pairing?.mentor ?? {}}
                                {@const menteeDeptName = departmentNameForUser(
                                    mentee.uuid,
                                    deptMaps,
                                )}
                                <td class="text-sm {deptCol}">
                                    <span
                                        class="line-clamp-1 tooltip tooltip-info"
                                        data-tip={menteeDeptName}>
                                        {menteeDeptName || "—"}
                                    </span>
                                </td>
                                <td class={menteeCol}>
                                    <WorkspacePerson
                                        userUuid={mentee.uuid}
                                        name={mentee.name}
                                        status={userStatus(mentee)}
                                        tip={mentee.name}
                                        {directoryUsers}
                                        {deptMaps}
                                        showDepartment={false} />
                                </td>
                                <td class={mentorCol}>
                                    <WorkspacePerson
                                        userUuid={mentor.uuid}
                                        name={mentor.name}
                                        status={userStatus(mentor)}
                                        tip={mentor.name}
                                        {directoryUsers}
                                        {deptMaps}
                                        showDepartment={false} />
                                </td>
                            {/if}
                            {#if showMenteeColumns(meetingTarget)}
                                {@const mentee = item.pairing?.mentee ?? {}}
                                {@const menteeDeptName = departmentNameForUser(
                                    mentee.uuid,
                                    deptMaps,
                                )}
                                <td class="text-sm {deptCol}">
                                    <span
                                        class="line-clamp-1 tooltip tooltip-info"
                                        data-tip={menteeDeptName}>
                                        {menteeDeptName || "—"}
                                    </span>
                                </td>
                                <td class={menteeCol}>
                                    <WorkspacePerson
                                        userUuid={mentee.uuid}
                                        name={mentee.name}
                                        status={userStatus(mentee)}
                                        tip={mentee.name}
                                        {directoryUsers}
                                        {deptMaps}
                                        showDepartment={false} />
                                </td>
                            {/if}
                            {#if showMentorColumns(meetingTarget)}
                                {@const mentor = item.pairing?.mentor ?? {}}
                                {@const mentorDeptName = departmentNameForUser(
                                    mentor.uuid,
                                    deptMaps,
                                )}
                                <td class="text-sm {deptCol}">
                                    <span
                                        class="line-clamp-1 tooltip tooltip-info"
                                        data-tip={mentorDeptName}>
                                        {mentorDeptName || "—"}
                                    </span>
                                </td>
                                <td class={menteeCol}>
                                    <WorkspacePerson
                                        userUuid={mentor.uuid}
                                        name={mentor.name}
                                        status={userStatus(mentor)}
                                        tip={mentor.name}
                                        {directoryUsers}
                                        {deptMaps}
                                        showDepartment={false} />
                                </td>
                            {/if}
                            <td class={dateCol}>
                                <span class="line-clamp-1">{meetingListDateLabel(item)}</span>
                            </td>
                            <td class={templateCol}>
                                <span
                                    class="line-clamp-1 tooltip tooltip-info"
                                    data-tip={item.template?.title || "1on1"}>
                                    {item.template?.title || "1on1"}
                                </span>
                            </td>
                            <td class={statusCol}>
                                <span
                                    class="badge badge-sm whitespace-nowrap {statusBadge(
                                        item.status ?? 0,
                                    )}">
                                    {statusLabel(item.status ?? 0)}
                                </span>
                            </td>
                            <td class="text-right {actionCol}">
                                <div class="flex flex-wrap justify-end gap-1">
                                    {#if canUserAnswerMeeting(item, currentUserUuid)}
                                        <button class="btn btn-xs btn-primary"> 記入 </button>
                                    {:else}
                                        <button class="btn btn-xs btn-ghost"> 閲覧 </button>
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
                onclick={() => gotoWithBase(`/meetings/${item.uuid}`)}
                onkeydown={(e) => e.key === "Enter" && gotoWithBase(`/meetings/${item.uuid}`)}>
                <div class="flex items-start flex-col justify-between gap-2">
                    <div class="min-w-0 w-full flex-1">
                        <div class="flex w-full justify-between items-center">
                            <p class="text-sm text-base-content/70">
                                {item.status === 3
                                    ? (item.implementedAtString ??
                                      item.scheduledAtString ??
                                      "未指定")
                                    : (item.scheduledAtString ?? "未指定")}
                            </p>
                            <span class="badge shrink-0 {statusBadge(item.status ?? 0)}">
                                {statusLabel(item.status ?? 0)}
                            </span>
                        </div>
                        <div class="flex flex-col gap-2 w-full">
                            <label class="cursor-pointer">
                                <p class="label text-xs">メンター</p>
                                <WorkspacePerson
                                    userUuid={mentor?.uuid}
                                    name={mentor?.name}
                                    status={userStatus(mentor)}
                                    nameCss="max-w-32 tooltip tooltip-info"
                                    departmentCss="max-w-32"
                                    tip={mentor.name}
                                    {directoryUsers}
                                    {deptMaps} />
                            </label>
                            <label class="cursor-pointer">
                                <p class="label text-xs">メンティー</p>
                                <WorkspacePerson
                                    userUuid={mentee?.uuid}
                                    name={mentee?.name}
                                    status={userStatus(mentee)}
                                    nameCss="max-w-32 tooltip tooltip-info"
                                    departmentCss="max-w-32"
                                    tip={mentee.name}
                                    {directoryUsers}
                                    {deptMaps} />
                            </label>
                        </div>
                        <div class="flex flex-wrap gap-2 items-center justify-end">
                            {#if canUserAnswerMeeting(item, currentUserUuid)}
                                <button class="btn btn-sm btn-primary">記入</button>
                            {:else}
                                <button class="btn btn-sm btn-ghost btn-outline"> 閲覧 </button>
                            {/if}
                        </div>
                    </div>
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
                {@render meetingTable(items, section.empty)}
            {:else}
                {@render meetingCards(items, section.empty)}
            {/if}
        </section>
    {/each}
{:else if viewMode === "table"}
    {@render meetingTable(singleItems, activeSection?.empty ?? "面談はありません")}
{:else}
    {@render meetingCards(singleItems, activeSection?.empty ?? "面談はありません")}
{/if}
