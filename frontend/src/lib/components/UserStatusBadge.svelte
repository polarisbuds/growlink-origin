<script lang="ts">
    let {
        status = "active",
        badgeCss = "",
    }: {
        status: "active" | "suspended" | "deleted";
        badgeCss?: string;
    } = $props();
</script>

{#if status === "active"}
    <span class="badge badge-success badge-sm {badgeCss}"> 有効 </span>
{:else if status === "suspended"}
    <span class="badge badge-error badge-sm {badgeCss}"> 停止中 </span>
{:else if status === "deleted"}
    <span class="badge badge-ghost badge-sm {badgeCss}">削除済み</span>
{/if}
