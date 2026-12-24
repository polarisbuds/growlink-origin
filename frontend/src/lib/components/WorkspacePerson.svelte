<script lang="ts">
    import UserIcon from "#lib/components/UserIcon.svelte";
    import UserStatusBadge from "#lib/components/UserStatusBadge.svelte";
    import {
        departmentNameForUser,
        type PlanningDirectoryUser,
        type UserDepartmentMaps,
    } from "#lib/planning-directory";
    import { findDirectoryUser } from "#lib/workspace-person";

    let {
        imgWidth = 28,
        imgHeight = 28,
        userUuid,
        name = "",
        directoryUsers,
        deptMaps,
        showDepartment = true,
        nameCss = "",
        departmentCss = "",
        status = "active",
        tip = "",
    }: {
        imgWidth?: number;
        imgHeight?: number;
        userUuid?: string;
        name?: string;
        directoryUsers: PlanningDirectoryUser[];
        deptMaps: UserDepartmentMaps;
        showDepartment?: boolean;
        nameCss?: string;
        departmentCss?: string;
        status: "active" | "suspended" | "deleted";
        tip?: string;
    } = $props();

    let directoryUser = $derived(findDirectoryUser(directoryUsers, userUuid));
    let displayName = $derived(name || directoryUser?.name || "—");
    let department = $derived(departmentNameForUser(userUuid, deptMaps) || "—");
    let displayNameCss = $derived(nameCss ?? "");
    let displayDepartmentCss = $derived(departmentCss ?? "");

    let anchor = $state<HTMLSpanElement>();
    let pop = $state<HTMLDivElement>();
    function showTip() {
        if (!anchor || !pop || !tip) return;
        const r = anchor.getBoundingClientRect();
        pop.style.left = `${r.left + r.width / 2}px`;
        pop.style.top = `${r.top - 6}px`;
        pop.showPopover();
    }

    function hideTip() {
        pop?.hidePopover();
    }
</script>

<div class="min-w-0 gap-2 flex flex-1 w-full">
    <span class="flex shrink-0 items-center">
        <UserIcon
            uuid={userUuid}
            text={displayName}
            width={imgWidth}
            height={imgHeight}
            alt={displayName} />
    </span>
    <div class="flex flex-1" class:flex-col={showDepartment}>
        <span class="flex min-w-0 items-center gap-1 text-sm">
            <span
                bind:this={anchor}
                class="truncate {displayNameCss}"
                role="note"
                onmouseenter={showTip}
                onmouseleave={hideTip}>
                {displayName}
            </span>
            <div
                bind:this={pop}
                popover="manual"
                class="pointer-events-none fixed inset-auto m-0 rounded-field bg-info px-2 py-1 text-xs text-info-content shadow
                        -translate-x-1/2 -translate-y-full opacity-0 transition-all transition-discrete duration-200 open:opacity-100 starting:open:opacity-0">
                {tip}
            </div>
            {#if status === "deleted"}
                <UserStatusBadge {status} badgeCss={"shrink-0"} />
            {:else if status == "suspended"}
                <UserStatusBadge {status} badgeCss={"shrink-0"} />
            {/if}
        </span>
        {#if showDepartment}
            <p class="text-xs text-base-content/60 truncate {displayDepartmentCss}">
                {department}
            </p>
        {/if}
    </div>
</div>
