<script lang="ts">
    import Icon from "$lib/components/Icon.svelte";
    import { getCachedAvatarIcon, loadAvatarIcons, subscribeAvatarIcons } from "$lib/avatar-icons";

    let {
        uuid,
        url = null,
        text = null,
        width,
        height,
        roundedFull = true,
        alt = "",
    }: {
        uuid?: string | null;
        url?: string | null;
        text?: string | null;
        width: number | string;
        height: number | string;
        roundedFull?: boolean | undefined;
        alt?: string;
    } = $props();

    let cacheTick = $state(0);

    $effect(() => subscribeAvatarIcons(() => cacheTick++));

    let base64 = $derived.by(() => {
        cacheTick;
        if (!uuid) return null;
        const cached = getCachedAvatarIcon(uuid);
        return cached === undefined ? null : cached;
    });

    $effect(() => {
        const id = uuid?.trim();
        if (!id) return;
        if (getCachedAvatarIcon(id) !== undefined) return;
        void loadAvatarIcons([id]);
    });
</script>

<Icon {width} {height} {url} {text} {alt} {roundedFull} base64={base64 ?? undefined} />
