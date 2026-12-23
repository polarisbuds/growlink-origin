<script lang="ts">
    import type { AvatarMe, NavItem } from "#lib/types";
    import { buildNavigation, settingsNav } from "#lib/navigation";
    import { ui } from "#lib/stores/ui.svelte";
    import Logo from "./Logo.svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { withBase } from "#lib/path";
    import { fade } from "svelte/transition";
    import { ChevronDown } from "@lucide/svelte";
    import { active } from "d3";

    let { me, pathname }: { me: AvatarMe; pathname: string } = $props();

    let hoveredHref = $state<string | null>(null);

    let navigation = $derived(buildNavigation(pathname, me, page.url.search));
    let navSettings = $derived(settingsNav(pathname));

    function navLinkClass(active: boolean) {
        return active
            ? "bg-primary/10 text-primary"
            : "text-base-content/60 hover:bg-base-200 hover:text-base-content";
    }

    function childNavLinkClass(active: boolean) {
        return active
            ? "bg-primary/3 text-primary"
            : "text-base-content/60 hover:bg-base-200 hover:text-base-content";
    }

    function onCollapsePointerEnter(href: string, mobile: boolean) {
        if (mobile) return;
        hoveredHref = href;
    }

    function onCollapsePointerLeave(href: string, mobile: boolean) {
        if (mobile) return;
        if (hoveredHref === href) hoveredHref = null;
    }

    function onCollapseFocusOut(href: string, event: FocusEvent) {
        const root = event.currentTarget as HTMLElement;
        if (!root.contains(event.relatedTarget as Node | null) && hoveredHref === href) {
            hoveredHref = null;
        }
    }

    function isCollapseOpen(item: NavItem, expanded: boolean, mobile: boolean): boolean {
        if (!expanded) return false;
        if (item.active) return true;
        if (mobile) return false;
        return hoveredHref === item.href;
    }

    function navigateTo(href: string) {
        onNavClick();
        goto(withBase(href));
    }

    function onNavClick() {
        ui.closeMobileDrawer();
    }
</script>

{#snippet navChildButton(child: NavItem)}
    {@const ChildIcon = child.icon}
    <button
        type="button"
        class="flex h-9 w-full cursor-pointer items-center gap-2 rounded-lg pl-11 pr-3 text-sm font-medium transition whitespace-nowrap {childNavLinkClass(
            child.active,
        )}"
        aria-current={child.active ? "page" : undefined}
        onclick={() => navigateTo(child.href)}>
        <ChildIcon class="h-4 w-4 shrink-0" />
        <span class="whitespace-nowrap">{child.label}</span>
    </button>
{/snippet}

{#snippet navRow(item: NavItem, expanded: boolean, mobile: boolean)}
    {@const Icon = item.icon}
    {#if item.childs?.length}
        {@const open = isCollapseOpen(item, expanded, mobile)}
        <div
            class="collapse rounded-xl group"
            class:collapse-open={open}
            role="group"
            onmouseenter={() => onCollapsePointerEnter(item.href, mobile)}
            onmouseleave={() => onCollapsePointerLeave(item.href, mobile)}
            onfocusin={() => onCollapsePointerEnter(item.href, mobile)}
            onfocusout={(e) => onCollapseFocusOut(item.href, e)}>
            <button
                type="button"
                class="collapse-title flex h-11 min-h-11 w-full cursor-pointer items-center gap-3 rounded-xl px-4 py-0 text-sm font-medium transition whitespace-nowrap {navLinkClass(
                    item.active,
                )}"
                aria-expanded={open}
                aria-current={item.active ? "page" : undefined}
                onclick={() => navigateTo(item.href)}>
                <Icon class="h-5 w-5 shrink-0" />
                {#if expanded}
                    <span
                        class="flex flex-1 items-center justify-between whitespace-nowrap"
                        transition:fade>
                        {item.label}
                        <ChevronDown
                            class="h-4 w-4 opacity-60 transition-transform group-hover:rotate-180 group-focus-within:rotate-180 {item.active
                                ? 'rotate-180'
                                : ''}" />
                    </span>
                {/if}
            </button>
            <div class="collapse-content px-0! pb-1! pt-0!" inert={!open}>
                <div class="space-y-0.5">
                    {#each item.childs as child (child.href)}
                        {@render navChildButton(child)}
                    {/each}
                </div>
            </div>
        </div>
    {:else}
        <button
            type="button"
            class="flex h-11 w-full cursor-pointer items-center gap-3 rounded-xl px-4 text-sm font-medium transition whitespace-nowrap {navLinkClass(
                item.active,
            )}"
            onclick={() => navigateTo(item.href)}>
            <Icon class="h-5 w-5 shrink-0" />
            {#if expanded}
                <span class="whitespace-nowrap" transition:fade>{item.label}</span>
            {/if}
        </button>
    {/if}
{/snippet}

{#snippet sidebarBody(expanded: boolean, mobile = false)}
    {@const SettingsIcon = navSettings.icon}
    <div class="flex h-16 shrink-0 items-center gap-3 border-b border-base-300 px-6">
        <div class="grid h-8 w-8 place-items-center rounded-xl">
            <Logo />
        </div>
        {#if expanded}
            <div>
                <div
                    class="font-display cursor-default text-sm font-semibold whitespace-nowrap"
                    transition:fade>
                    Growlink
                </div>
                <div
                    class="cursor-default mt-0.5 text-[10px] text-base-content/50 whitespace-nowrap"
                    transition:fade>
                    1on1 ミーティング
                </div>
            </div>
        {/if}
    </div>
    <nav
        aria-label="メインナビゲーション"
        class="flex-1 min-h-0 space-y-1 overflow-y-auto p-3 overflow-x-hidden">
        {#each navigation as item (item.href)}
            {@render navRow(item, expanded, mobile)}
        {/each}
    </nav>
    <div class="mt-auto shrink-0 border-t border-base-300 p-3 overflow-x-hidden">
        <button
            type="button"
            class="flex h-11 w-full cursor-pointer items-center gap-3 rounded-xl px-4 text-sm font-medium transition whitespace-nowrap {navLinkClass(
                navSettings.active,
            )}"
            onclick={() => navigateTo(navSettings.href)}>
            <SettingsIcon class="h-5 w-5 shrink-0" />
            {#if expanded}
                <span class="whitespace-nowrap" transition:fade>{navSettings.label}</span>
            {/if}
        </button>
    </div>
{/snippet}

{#if ui.mobileDrawerOpen}
    <div class="fixed inset-0 z-40 md:hidden" aria-hidden={false}>
        <button
            type="button"
            class="absolute inset-0 bg-black/40"
            aria-label="メニューを閉じる"
            onclick={() => ui.closeMobileDrawer()}></button>
        <aside
            class="relative z-50 flex h-full w-64 max-w-[85vw] flex-col border-r border-base-300 bg-base-100 shadow-xl">
            {@render sidebarBody(true, true)}
        </aside>
    </div>
{/if}

<aside
    class="hidden shrink-0 border-r border-base-300 bg-base-100 transition-[width] duration-200 md:flex md:flex-col {ui.sidebarOpen
        ? 'w-64'
        : 'w-20'}">
    {@render sidebarBody(ui.sidebarOpen, false)}
</aside>
