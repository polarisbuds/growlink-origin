<script lang="ts">
    let {
        text = "",
        endLength = 3,
    }: {
        text?: string;
        endLength?: number;
    } = $props();

    let containerWidth = $state(0);
    let fullTextWidth = $state(0);

    const isOverflow = $derived(fullTextWidth > containerWidth && containerWidth > 0);
    const startText = $derived(text.slice(0, -endLength));
    const endText = $derived(text.slice(-endLength));

    function observeWidth(node: Element, callback: (width: number) => {}) {
        const observer = new ResizeObserver((entries) => {
            for (const entry of entries) {
                callback(entry.contentRect.width);
            }
        });
        observer.observe(node);
        return {
            destroy() {
                observer.disconnect();
            },
        };
    }
</script>

<div
    class="relative w-full overflow-hidden whitespace-nowrap"
    use:observeWidth={(w) => (containerWidth = w)}>
    <span
        aria-hidden="true"
        class="invisible absolute left-0 top-0 pointer-events-none whitespace-nowrap"
        use:observeWidth={(w) => (fullTextWidth = w)}>
        {text}
    </span>

    {#if isOverflow && text.length > endLength}
        <!-- はみ出る場合：中央を「 ... 」にして表示 -->
        <div class="flex items-center w-full">
            <span class="overflow-hidden whitespace-nowrap">{startText}</span>
            <span class="shrink-0 px-1">...</span>
            <span class="shrink-0">{endText}</span>
        </div>
    {:else}
        <!-- 収まる場合：そのまま1行で表示 -->
        <span>{text}</span>
    {/if}
</div>
