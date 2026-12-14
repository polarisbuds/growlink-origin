<script lang="ts">
    import { withBase } from "$lib/path";
    import { statusBadge, statusLabel } from "$lib/status";
    import {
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
    import { goto } from "$app/navigation";

    let {
        items,
        currentUserUuid,
        directoryUsers,
        emptyMessage = "面談はありません",
    }: {
        items: MeetingListItem[];
        currentUserUuid?: string;
        directoryUsers: PlanningDirectoryUser[];
        emptyMessage?: string;
    } = $props();

    let deptMaps = $derived(buildUserDepartmentMaps(directoryUsers));
</script>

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
                {const mentor = item.pairing?.mentor ?? {}}
                {const mentee = item.pairing?.mentee ?? {}}
                <tr
                    class="hover:bg-base-200/40"
                    onclick={() => goto(`/meeting/${item.uuid}`)}
                    onkeydown={(e) =>
                        e.key === "Enter" && goto(`/meeting/${item.uuid}`)}>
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
            {emptyMessage}
        </p>
    {/if}
</div>
