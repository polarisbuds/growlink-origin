<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import PlanningTabs from "$lib/components/PlanningTabs.svelte";
    import { ensureSession, getAvatar } from "$lib/session";
    import { page } from "$app/state";
    import { Plus } from "lucide-svelte";
    import { api } from "$lib/api";

    let { children } = $props();

    let allowed = $state(false);
    let canCreatePair = $state(false);

    let showListHeader = $derived(
        allowed && /^\/planning\/pairs?\/?$/.test(page.url.pathname),
    );
    let showTabs = $derived(
        allowed && !/^\/planning\/pairs\/new\/?$/.test(page.url.pathname),
    );

    onMount(async () => {
        const me = getAvatar() ?? (await ensureSession());
        if (!me?.canAccessPairs) {
            await goto("/planning/meetings");
            return;
        }
        allowed = true;
        const data = await api<{ users?: { uuid: string }[] }>(
            "GET",
            "/api/v1/planning/directory?pairCreation=1",
        );
        canCreatePair = (data.users?.length ?? 0) > 0;
        if (!canCreatePair && /^\/planning\/pairs\/new\/?$/.test(page.url.pathname)) {
            await goto("/planning/pairs");
        }
    });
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
                <div class="flex justify-end items-center">
                    <a class="btn btn-primary btn-sm" href="/planning/pairs/new">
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
{/if}
