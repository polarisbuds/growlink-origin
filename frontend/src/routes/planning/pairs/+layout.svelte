<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { appPathName, withBase } from "$lib/path";
    import PlanningTabs from "$lib/components/PlanningTabs.svelte";
    import { ensureSession, getAvatar } from "$lib/session";
    import { page } from "$app/state";
    import { ChevronDown, Plus } from "lucide-svelte";
    import { api } from "$lib/api";
    import PairBulkImportModal from "$lib/components/PairBulkImportModal.svelte";

    let { children } = $props();

    let allowed = $state(false);
    let canCreatePair = $state(false);
    let importOpen = $state(false);
    let importFormat = $state<"csv" | "json">("csv");

    let showListHeader = $derived(
        allowed &&
            /^\/planning\/pairs?\/?$/.test(appPathName(page.url.pathname)),
    );
    let showTabs = $derived(
        allowed &&
            !/^\/planning\/pairs\/new\/?$/.test(appPathName(page.url.pathname)),
    );

    onMount(async () => {
        const me = getAvatar() ?? (await ensureSession());
        if (!me?.canAccessPairs) {
            await goto(withBase("/planning/meetings"));
            return;
        }
        allowed = true;
        const data = await api<{ users?: { uuid: string }[] }>(
            "GET",
            "/api/v1/planning/directory?pairCreation=1",
        );
        canCreatePair = (data.users?.length ?? 0) > 0;
        if (
            !canCreatePair &&
            /^\/planning\/pairs\/new\/?$/.test(appPathName(page.url.pathname))
        ) {
            await goto(withBase("/planning/pairs"));
        }
    });

    function openImport(format: "csv" | "json") {
        (document.activeElement as HTMLElement | null)?.blur();
        importFormat = format;
        importOpen = true;
    }
</script>

{#if allowed}
    {#if showListHeader}
        <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
                <h1 class="font-display text-2xl font-semibold">ペア一覧</h1>
                <p class="mt-1 text-sm text-base-content/60">
                    メンターとメンティの 1:1 ペア
                </p>
            </div>
            {#if canCreatePair}
                <div class="flex justify-end items-center gap-2">
                    <div class="dropdown dropdown-end">
                        <button
                            type="button"
                            tabindex="0"
                            class="btn btn-outline btn-sm gap-1"
                        >
                            一括登録
                            <ChevronDown class="h-4 w-4 opacity-60" />
                        </button>
                        <ul
                            class="menu dropdown-content z-50 mt-2 w-36 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg"
                        >
                            <li>
                                <button
                                    type="button"
                                    onclick={() => openImport("csv")}
                                >
                                    CSV
                                </button>
                            </li>
                            <li>
                                <button
                                    type="button"
                                    onclick={() => openImport("json")}
                                >
                                    JSON
                                </button>
                            </li>
                        </ul>
                    </div>
                    <a
                        class="btn btn-primary btn-sm"
                        href={withBase("/planning/pairs/new")}
                    >
                        <Plus></Plus>
                        新規作成
                    </a>
                </div>
            {/if}
        </div>
    {/if}
    {#if showTabs}
        <PlanningTabs active="pairs" />
    {/if}
    {@render children()}
    <PairBulkImportModal
        open={importOpen}
        format={importFormat}
        onClose={() => (importOpen = false)}
    />
{/if}
