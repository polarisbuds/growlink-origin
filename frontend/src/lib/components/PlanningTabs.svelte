<script lang="ts">
    import { goto } from "$app/navigation";
    import { withBase } from "$lib/path";
    import CalendarDays from "lucide-svelte/icons/calendar-days";
    import FileText from "lucide-svelte/icons/file-text";

    let { active }: { active: "meetings" | "templates" } = $props();

    function go(href: string) {
        goto(withBase(href));
    }
</script>

<div role="tablist" class="tabs tabs-bordered mt-6 max-w-3xl">
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={active === "meetings"}
        onclick={() => go("/planning/meetings")}>
        <CalendarDays class="h-4 w-4" />面談
    </button>
    <button
        type="button"
        role="tab"
        class="tab gap-2"
        class:tab-active={active === "templates"}
        onclick={() => go("/planning/templates")}>
        <FileText class="h-4 w-4" />テンプレート
    </button>
</div>
