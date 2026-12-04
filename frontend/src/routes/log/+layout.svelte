<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { withBase } from "$lib/path";
    import { ensureSession, getAvatar } from "$lib/session";

    let { children } = $props();
    let allowed = $state(false);

    onMount(async () => {
        const me = getAvatar() ?? (await ensureSession());
        if (!me?.isSystemAdmin) {
            await goto(withBase("/"));
            return;
        }
        allowed = true;
    });
</script>

{#if allowed}
    {@render children()}
{/if}
