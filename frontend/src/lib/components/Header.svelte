<script lang="ts">
    import { withBase } from "$lib/path";
    import type { AvatarMe } from "$lib/types";
    import { ui } from "$lib/stores/ui.svelte";
    import ThemeSelect from "./ThemeSelect.svelte";
    import UserIcon from "./UserIcon.svelte";
    import { PanelLeft, ChevronRight, User, LogOut, ChevronDown } from "@lucide/svelte";
    import { loadAvatarIcons } from "$lib/avatar-icons";

    let { me, breadcrumb }: { me: AvatarMe; breadcrumb?: string } = $props();

    $effect(() => {
        if (me.uuid) void loadAvatarIcons([me.uuid]);
    });
</script>

<header
    class="sticky top-0 z-30 flex h-16 items-center gap-3 border-b border-base-300 bg-base-100 px-4 md:px-6">
    <button
        type="button"
        class="btn btn-ghost btn-sm btn-square border border-base-300"
        onclick={() => ui.toggleSidebar()}
        aria-label="サイドバーを開閉">
        <PanelLeft class="h-5 w-5" />
    </button>
    <nav class="flex items-center gap-2 text-sm text-base-content/60">
        <a href={withBase("/")} class="hover:text-base-content">ホーム</a>
        {#if breadcrumb}
            <ChevronRight class="h-4 w-4" />
            <span class="font-medium text-base-content">{breadcrumb}</span>
        {/if}
    </nav>
    <div class="ml-auto flex items-center gap-2">
        <ThemeSelect />
        <div class="dropdown dropdown-end group">
            <button type="button" tabindex="0" class="btn btn-ghost btn-sm gap-2">
                <UserIcon uuid={me.uuid} text={me.name ?? ""} width={28} height={28} />
                <span class="hidden sm:inline">{me.name}</span>
                <ChevronDown
                    class="h-4 w-4 opacity-60 transition-transform group-focus-within:rotate-180" />
            </button>
            <ul
                role="menu"
                tabindex="0"
                class="menu dropdown-content z-50 mt-2 w-52 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg">
                <li>
                    <a href={withBase("/setting")}><User class="h-4 w-4 inline" /> 設定</a>
                </li>
                <li>
                    <a href={withBase("/logout")} data-sveltekit-reload>
                        <LogOut class="h-4 w-4 inline" /> ログアウト
                    </a>
                </li>
            </ul>
        </div>
    </div>
</header>
