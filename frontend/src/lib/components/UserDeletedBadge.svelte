<script lang="ts">
    let { deleted = false }: { deleted?: boolean } = $props();
</script>

{#if deleted}
    <span class="badge badge-ghost badge-sm shrink-0">削除済み</span>
{/if}