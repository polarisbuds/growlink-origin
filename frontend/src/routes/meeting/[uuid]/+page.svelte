<script lang="ts">
    import { onMount } from "svelte";
    import { page } from "$app/state";
    import { api } from "$lib/api";
    import MeetingAnswerPanel from "$lib/components/MeetingAnswerPanel.svelte";
    import MeetingReadPanel from "$lib/components/MeetingReadPanel.svelte";
    import type { MeetingPayload, MeetingUserRef } from "$lib/meeting-helpers";

    let payload = $state<MeetingPayload | null>(null);
    let sharers = $state<MeetingUserRef[]>([]);
    let implementedDate = $state("");

    let uuid = $derived(page.params.uuid);
    let showAnswerPanel = $derived(
        !!payload &&
            (!!payload.canWriteAnswers || !!payload.canWriteTopicComments),
    );
    let pageTitle = $derived(showAnswerPanel ? "面談記入" : "面談閲覧");

    async function loadPayload() {
        payload = await api<MeetingPayload>("GET", `/api/v1/meetings/${uuid}`);
        sharers = payload.sharers || [];
        const raw = payload.meeting?.implementedAt;
        if (raw) {
            const d = new Date(raw);
            if (!Number.isNaN(d.getTime())) {
                implementedDate = d.toISOString().slice(0, 10);
            }
        } else {
            implementedDate = "";
        }
    }

    onMount(loadPayload);
</script>

<svelte:head><title>{pageTitle} - Growlink</title></svelte:head>

{#if payload}
    {#if showAnswerPanel}
        <MeetingAnswerPanel
            {payload}
            {uuid}
            bind:implementedDate
            bind:sharers
            reload={loadPayload} />
    {:else}
        <MeetingReadPanel
            {payload}
            {uuid}
            bind:implementedDate
            bind:sharers
            reload={loadPayload} />
    {/if}
{:else}
    <p class="text-sm text-base-content/60">読み込み中…</p>
{/if}
