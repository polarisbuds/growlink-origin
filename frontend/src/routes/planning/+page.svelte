<script lang="ts">
    import { page } from "$app/state";
    import { goto } from "$app/navigation";
    import { withBase } from "#lib/path";
    import { CalendarDays, FileText, Plus } from "@lucide/svelte";
    import Meetings from "./Meetings.svelte";
    import Templates from "./Templates.svelte";

    type PlanningTab = "meetings" | "templates";

    const tab = $derived(tabFromSearch(page.url.search));
    const TAB_VALUES: PlanningTab[] = ["meetings", "templates"];
    const title = $derived.by(() => {
        if (tab === "templates") return "テンプレート一覧";
        else return "面談一覧";
    });
    const description = $derived.by(() => {
        if (tab === "templates") return "行をクリックして内容を確認できます";
        else return "組織内の面談を一覧表示";
    });
    const href = $derived(withBase(`/planning/${tab}/new`));

    function tabFromSearch(search: string): PlanningTab {
        const value = new URLSearchParams(search).get("tab");
        if (value && TAB_VALUES.includes(value as PlanningTab)) {
            return value as PlanningTab;
        }
        return "meetings";
    }

    function switchTab(name: "meetings" | "templates") {
        goto(withBase(`/planning?tab=${name}`), {
            replaceState: true,
            keepFocus: true,
            noScroll: true,
        });
    }
</script>

<div class="flex flex-wrap items-center justify-between gap-2">
    <div>
        <h1 class="font-display text-2xl font-semibold">{title}</h1>
        <p class="mt-1 text-sm text-base-content/60">{description}</p>
    </div>
    <div class="flex flex-wrap justify-end items-center">
        <a {href} class="btn btn-sm btn-primary">
            <Plus />
            新規作成
        </a>
    </div>
</div>

<div role="tablist" class="tabs tabs-border mt-6 max-w-3xl">
    <button
        type="button"
        role="tab"
        class="tab gap-2 flex-1"
        class:tab-active={tab === "meetings"}
        onclick={() => switchTab("meetings")}>
        <CalendarDays class="h-4 w-4" />面談
    </button>
    <button
        type="button"
        role="tab"
        class="tab gap-2 flex-1"
        class:tab-active={tab === "templates"}
        onclick={() => switchTab("templates")}>
        <FileText class="h-4 w-4" />テンプレート
    </button>
</div>

{#if tab === "meetings"}
    <Meetings />
{:else}
    <Templates />
{/if}
