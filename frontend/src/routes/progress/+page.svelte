<script lang="ts">
    import { onMount } from "svelte";
    import { api } from "#lib/api";
    import ProgressChart from "#lib/components/ProgressChart.svelte";
    import ProgressDetailModal from "#lib/components/ProgressDetailModal.svelte";
    import type {
        ProgressDepartmentDetail,
        ProgressDepartmentRow,
        ProgressDoneMonthPoint,
    } from "#lib/progress-types";
    import { Building2, Users } from "@lucide/svelte";
    import { withBase } from "#lib/path";
    import { showToast } from "#lib/toast";

    type ProgressViewTab = "departments" | "trend";

    let viewTab = $state<ProgressViewTab>("departments");
    let departmentRows = $state<ProgressDepartmentRow[]>([]);
    let doneTrendPoints = $state<ProgressDoneMonthPoint[]>([]);
    let departmentLoading = $state(false);
    let doneTrendLoading = $state(false);
    let dateFrom = $state("");
    let dateTo = $state("");
    let periodLabel = $state("全期間");

    let detailOpen = $state(false);
    let detailLoading = $state(false);
    let detailTitle = $state("");
    let detailPairings = $state<ProgressDepartmentDetail["pairings"]>([]);

    type ProgressTargetKind = "department" | "team";

    let trendRangeReady = $derived(Boolean(dateFrom && dateTo));

    let chartPoints = $derived(doneTrendPoints.map((p) => ({ label: p.label, done: p.done })));

    async function setTomonthRange() {
        const now = new Date();

        const start = new Date(now.getFullYear(), now.getMonth(), 1);
        const end = new Date(now.getFullYear(), now.getMonth() + 1, 0);

        const formatDate = (dateObj: Date) => {
            const y = dateObj.getFullYear();
            const m = String(dateObj.getMonth() + 1).padStart(2, "0");
            const d = String(dateObj.getDate()).padStart(2, "0");
            return `${y}-${m}-${d}`;
        };
        dateFrom = formatDate(start);
        dateTo = formatDate(end);
    }

    function buildQuery() {
        const p = new URLSearchParams();
        if (dateFrom) p.set("from", dateFrom);
        if (dateTo) p.set("to", dateTo);
        const s = p.toString();
        return s ? `?${s}` : "";
    }

    function updatePeriodLabel() {
        if (dateFrom && dateTo) periodLabel = `${dateFrom} 〜 ${dateTo}`;
        else if (dateFrom) periodLabel = `${dateFrom} 以降`;
        else if (dateTo) periodLabel = `${dateTo} まで`;
        else periodLabel = "全期間";
    }

    async function loadDepartmentTable() {
        departmentLoading = true;
        try {
            const res = await api<{ rows: ProgressDepartmentRow[] }>(
                "GET",
                `/api/v1/progress/departments${buildQuery()}`,
            );
            departmentRows = res.rows ?? [];
        } catch {
            departmentRows = [];
        } finally {
            departmentLoading = false;
        }
    }

    async function loadDoneTrend() {
        if (!dateFrom || !dateTo) {
            doneTrendPoints = [];
            return;
        }
        doneTrendLoading = true;
        try {
            doneTrendPoints = await api<ProgressDoneMonthPoint[]>(
                "GET",
                `/api/v1/progress/done-trend${buildQuery()}`,
            );
        } catch {
            doneTrendPoints = [];
        } finally {
            doneTrendLoading = false;
        }
    }

    async function reloadAll() {
        updatePeriodLabel();
        await Promise.all([loadDepartmentTable(), loadDoneTrend()]);
    }

    async function download() {
        try {
            const res = await fetch(withBase(`/api/v1/progress/download${buildQuery()}`), {
                method: "GET",
            });
            if (!res.ok) {
                let message = "進捗のCSVダウンロードに失敗しました";
                const text = await res.text();
                try {
                    const j = JSON.parse(text) as { error?: string };
                    if (j?.error) message = j.error;
                } catch {
                    /* not json */
                }
                showToast(message, "error");
                return;
            }
            const bom = new Uint8Array([0xef, 0xbb, 0xbf]);
            const blob = new Blob([bom, await res.blob()]);
            const url = URL.createObjectURL(blob);
            const a = document.createElement("a");
            a.href = url;
            a.download = `growlink-progress-${dateFrom}-${dateTo}.csv`;
            document.body.appendChild(a);
            a.click();
            a.remove();
        } catch (err) {
            console.error(err);
        }
    }

    onMount(async () => {
        await setTomonthRange();
        await reloadAll();
    });

    function switchViewTab(tab: ProgressViewTab) {
        viewTab = tab;
    }

    function deptIndent(depth: number) {
        return depth > 0 ? `${"　".repeat(depth)}` : "";
    }

    function closeDetail() {
        detailOpen = false;
    }

    async function openProgressDetail(uuid: string, targetKind: ProgressTargetKind) {
        if (!uuid) return;
        detailOpen = true;
        detailLoading = true;
        detailTitle = "";
        detailPairings = [];
        try {
            const q = buildQuery();
            const sep = q ? `${q}&` : "?";
            const res = await api<ProgressDepartmentDetail>(
                "GET",
                `/api/v1/progress/detail/${uuid}${sep}targetKind=${targetKind}`,
            );
            detailTitle = res.name ?? "";
            detailPairings = res.pairings ?? [];
        } catch {
            detailTitle = "";
            detailPairings = [];
        } finally {
            detailLoading = false;
        }
    }
</script>

<svelte:head><title>進捗 - Growlink</title></svelte:head>

<h1 class="font-display text-2xl font-semibold">進捗</h1>
<p class="mt-1 text-sm text-base-content/60">面談の実施状況の確認</p>

<div role="tablist" class="tabs tabs-border mt-6 max-w-3xl">
    <button
        type="button"
        role="tab"
        class="tab flex-1"
        class:tab-active={viewTab === "departments"}
        onclick={() => switchViewTab("departments")}>
        部署ごとの実施状況
    </button>
    <button
        type="button"
        role="tab"
        class="tab flex-1"
        class:tab-active={viewTab === "trend"}
        onclick={() => switchViewTab("trend")}>
        実施数の遷移
    </button>
</div>

<div class="flex flex-1 justify-between mt-5 items-center">
    <p class="text-sm text-base-content/60">
        表示期間: {periodLabel}
    </p>

    <div class="flex flex-wrap items-end gap-3 justify-end">
        <fieldset class="fieldset">
            <legend class="fieldset-legend">開始日</legend>
            <input type="date" class="input input-sm" bind:value={dateFrom} aria-label="開始日" />
        </fieldset>
        <fieldset class="fieldset">
            <legend class="fieldset-legend">終了日</legend>
            <input type="date" class="input input-sm" bind:value={dateTo} aria-label="終了日" />
        </fieldset>
        <div class="py-1">
            <button type="button" class="btn btn-primary btn-sm" onclick={reloadAll}>
                期間を適用
            </button>
        </div>
        <div class="py-1">
            <button type="button" class="btn btn-secondary btn-sm" onclick={download}>
                ダウンロード
            </button>
        </div>
    </div>
</div>

{#if viewTab === "departments"}
    <section class="mt-3 overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm">
        {#if departmentLoading}
            <p class="p-12 text-center text-sm text-base-content/50">読み込み中…</p>
        {:else if departmentRows.length === 0}
            <p class="p-12 text-center text-sm text-base-content/50">表示するデータがありません</p>
        {:else}
            <div class="overflow-x-auto">
                <table class="table table-sm">
                    <thead>
                        <tr class="border-b border-base-300 bg-base-200/40">
                            <th>部署</th>
                            <th class="text-right">ユーザー数</th>
                            <th class="text-right">ペア数</th>
                            <th class="text-right">未実施[件]</th>
                            <th class="text-right">提出済[件]</th>
                            <th class="text-right">完了[件]</th>
                            <th class="text-right">実施率（ペア）</th>
                            <th class="text-right">計画消化率</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each departmentRows as row (row.isTotal ? "total" : row.uuid + row.name)}
                            <tr
                                class="border-b {row.isTotal
                                    ? 'font-semibold bg-base-200/20'
                                    : 'cursor-pointer hover:bg-base-300/10'}"
                                onclick={() => {
                                    if (!row.isTotal && row.uuid) {
                                        openProgressDetail(row.uuid, "department");
                                    }
                                }}>
                                <td class="gap-2 flex items-center">
                                    {deptIndent(row.depth)}
                                    <Building2 class="h-3 w-3 shrink-0 text-primary/80" />
                                    {row.name}
                                </td>
                                <td class="text-right">{row.userCount}</td>
                                <td class="text-right">{row.pairCount}</td>
                                <td class="text-right">{row.notDoneCount}</td>
                                <td class="text-right">{row.submittedCount}</td>
                                <td class="text-right">{row.doneCount}</td>
                                <td class="text-right">
                                    {row.pairDonePercent.toFixed(1)}%
                                </td>
                                <td class="text-right">
                                    {row.planDonePercent.toFixed(1)}%
                                </td>
                            </tr>
                            {#each row.teams ?? [] as team (team.uuid + team.name)}
                                <tr
                                    class="cursor-pointer border-b border-base-200/80 hover:bg-base-300/10"
                                    onclick={() => openProgressDetail(team.uuid, "team")}>
                                    <td class="gap-2 flex items-center">
                                        {deptIndent(row.depth + 1)}
                                        <Users
                                            class="h-3 w-3 shrink-0 text-primary/80" />{team.name}
                                    </td>
                                    <td class="text-right">{team.userCount}</td>
                                    <td class="text-right">{team.pairCount}</td>
                                    <td class="text-right">
                                        {team.notDoneCount}
                                    </td>
                                    <td class="text-right">
                                        {team.submittedCount}
                                    </td>
                                    <td class="text-right">{team.doneCount}</td>
                                    <td class="text-right">
                                        {team.pairDonePercent.toFixed(1)}%
                                    </td>
                                    <td class="text-right">
                                        {team.planDonePercent.toFixed(1)}%
                                    </td>
                                </tr>
                            {/each}
                        {/each}
                    </tbody>
                </table>
            </div>
        {/if}
    </section>
{:else}
    <section class="mt-3 rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm">
        <div>
            <h2 class="text-lg font-semibold">完了件数</h2>
            <p class="mt-1 text-sm text-base-content/60">表示期間の全部署合計（月別）</p>
        </div>
        <div class="mt-6">
            {#if !trendRangeReady}
                <p class="py-12 text-center text-sm text-base-content/50">
                    開始日と終了日を指定してください
                </p>
            {:else if doneTrendLoading}
                <p class="py-12 text-center text-sm text-base-content/50">読み込み中…</p>
            {:else}
                <ProgressChart points={chartPoints} />
            {/if}
        </div>
    </section>
{/if}

<ProgressDetailModal
    open={detailOpen}
    loading={detailLoading}
    title={detailTitle}
    pairings={detailPairings}
    onClose={closeDetail} />
