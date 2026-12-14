<script lang="ts">
    import Icon from "$lib/components/Icon.svelte";
    import UserStatusBadge from "$lib/components/UserStatusBadge.svelte";
    import {
        departmentNameForUser,
        type PlanningDirectoryUser,
        type UserDepartmentMaps,
    } from "$lib/planning-directory";
    import { avatarURL, findDirectoryUser } from "$lib/workspace-person";

    let {
        userUuid,
        name = "",
        directoryUsers,
        deptMaps,
        showDepartment = true,
        nameCss = "",
        departmentCss = "",
        status = "active",
    }: {
        userUuid?: string;
        name?: string;
        directoryUsers: PlanningDirectoryUser[];
        deptMaps: UserDepartmentMaps;
        showDepartment?: boolean;
        nameCss?: string;
        departmentCss?: string;
        status: "active" | "suspended" | "deleted";
    } = $props();

    let directoryUser = $derived(findDirectoryUser(directoryUsers, userUuid));
    let displayName = $derived(name || directoryUser?.name || "—");
    let department = $derived(departmentNameForUser(userUuid, deptMaps) || "—");
    let displayNameCss = $derived(nameCss ?? "");
    let displayDepartmentCss = $derived(departmentCss ?? "");
</script>

<div class="min-w-0 gap-2 flex flex-1 w-full">
    <span class="flex items-center">
        <Icon
            url={avatarURL(directoryUser)}
            text={displayName}
            width={28}
            height={28}
            alt={displayName} />
    </span>
    <div class="flex flex-1 flex-col">
        <span class="flex min-w-0 items-center gap-1 text-sm {displayNameCss}">
            <span class="truncate">{displayName}</span>
            {#if status === "deleted"}
                <UserStatusBadge {status} badgeCss={"shrink-0"}
                ></UserStatusBadge>
            {:else if status == "suspended"}
                <UserStatusBadge {status} badgeCss={"shrink-0"}
                ></UserStatusBadge>
            {/if}
        </span>
        {#if showDepartment}
            <p
                class="text-xs text-base-content/60 truncate {displayDepartmentCss}">
                {department}
            </p>
        {/if}
    </div>
</div>
