<script lang="ts">
    import { DragDropProvider } from "@dnd-kit-svelte/svelte";
    import type { DragEndEvent, DragOverEvent } from "@dnd-kit-svelte/svelte";
    import { move } from "@dnd-kit/helpers";
    import Building2 from "lucide-svelte/icons/building-2";
    import Users from "lucide-svelte/icons/users";
    import ChevronRight from "lucide-svelte/icons/chevron-right";
    import Grip from "lucide-svelte/icons/grip";
    import OrgTreeSortableRow from "./OrgTreeSortableRow.svelte";
    import {
        buildOrgSiblingOrders,
        flatPlaceholderIndex,
        moveVisibleBlock,
        removeVisibleBlock,
        siblingIndex,
        visibleBlockRange,
        visibleNodesSignature,
        type OrgTreeNode,
    } from "./org-tree-dnd";

    type Props = {
        orgTree: OrgTreeNode[];
        visibleNodes: OrgTreeNode[];
        expandedDeptUuids: Set<string>;
        onToggleExpand: (uuid: string) => void;
        onOpen: (n: OrgTreeNode) => void;
        onCreateDept: (parentUuid: string) => void;
        onCreateTeam: (parentUuid: string) => void;
        onReorder: (
            kind: "department" | "team",
            uuid: string,
            index: number,
        ) => Promise<void>;
    };

    type DragPreview = {
        key: string;
        kind: "department" | "team";
        uuid: string;
        targetIndex: number;
        flatIndex: number;
        node: OrgTreeNode;
    };

    let {
        orgTree,
        visibleNodes,
        expandedDeptUuids,
        onToggleExpand,
        onOpen,
        onCreateDept,
        onCreateTeam,
        onReorder,
    }: Props = $props();

    let displayNodes = $state<OrgTreeNode[]>([]);
    let siblingOrders = $state<Record<string, string[]>>({});
    let pinnedOrder = $state(false);
    let dragPreview = $state<DragPreview | null>(null);

    const visibleSig = $derived(visibleNodesSignature(visibleNodes));
    let prevVisibleSig = $state("");

    $effect(() => {
        if (dragPreview) return;
        const serverVis = visibleSig;
        if (pinnedOrder) {
            if (prevVisibleSig === visibleSig) return;
            else {
                displayNodes = visibleNodes.map((n) => ({ ...n }));
                siblingOrders = buildOrgSiblingOrders(orgTree);
                pinnedOrder = false;
                return;
            }
        } else {
            siblingOrders = buildOrgSiblingOrders(orgTree);
        }
        if (serverVis !== visibleNodesSignature(displayNodes)) {
            displayNodes = visibleNodes.map((n) => ({ ...n }));
        }
    });

    function findOrgNode(uuid: string): OrgTreeNode | undefined {
        return (
            displayNodes.find((n) => n.uuid === uuid) ??
            visibleNodes.find((n) => n.uuid === uuid) ??
            orgTree.find((n) => n.uuid === uuid)
        );
    }

    function toDisplayFlatIndex(
        full: OrgTreeNode[],
        uuid: string,
        withoutIndex: number,
    ): number {
        const range = visibleBlockRange(full, uuid);
        if (!range) return withoutIndex;
        const blockLen = range.end - range.start + 1;
        return withoutIndex >= range.start
            ? withoutIndex + blockLen
            : withoutIndex;
    }

    function syncDragPreview(event: DragOverEvent | DragEndEvent): boolean {
        if (event.operation.canceled) {
            prevVisibleSig = "";
            pinnedOrder = false;
            return false;
        }
        const source = event.operation.source;
        if (!source) {
            return false;
        }
        const kind = source.type;
        if (kind !== "department" && kind !== "team") {
            return false;
        }
        const group = String(
            (source.data as { group?: string } | undefined)?.group ?? "",
        );
        const key = `${kind}::${group}`;
        const prev = siblingOrders[key];
        if (!prev) {
            return false;
        }
        const uuid = String(source.id);
        const next = move(prev, event);
        const targetIndex = next.indexOf(uuid);
        const oldIndex = prev.indexOf(uuid);
        if (targetIndex < 0 || targetIndex === oldIndex) {
            return false;
        }
        const withoutDrag = removeVisibleBlock(displayNodes, uuid);
        const flatIndex = flatPlaceholderIndex(
            withoutDrag,
            kind,
            group,
            targetIndex,
            prev.length,
        );
        if (flatIndex == null) {
            return false;
        }
        const node = findOrgNode(uuid);
        if (!node) {
            return false;
        }

        if (
            dragPreview &&
            dragPreview.uuid === uuid &&
            dragPreview.targetIndex === targetIndex &&
            dragPreview.flatIndex === flatIndex
        ) {
            return true;
        }

        dragPreview = { key, kind, uuid, targetIndex, flatIndex, node };
        return true;
    }

    function handleDragOver(event: DragOverEvent) {
        if (!syncDragPreview(event)) {
            dragPreview = null;
        }
    }

    function isCollapsedDuringDrag(n: OrgTreeNode): boolean {
        if (!dragPreview) return false;
        const range = visibleBlockRange(displayNodes, dragPreview.uuid);
        if (!range) return n.uuid === dragPreview.uuid;
        const i = displayNodes.findIndex((x) => x.uuid === n.uuid);
        return i >= range.start && i <= range.end;
    }

    function applyOptimisticDrop(preview: DragPreview, event: DragEndEvent) {
        const prevIds = siblingOrders[preview.key];
        if (!prevIds) {
            return;
        }
        const nextIds = move(prevIds, event);
        const moved = moveVisibleBlock(
            displayNodes,
            preview.uuid,
            preview.flatIndex,
        );
        if (moved) {
            displayNodes = moved;
        }
        siblingOrders = { ...siblingOrders, [preview.key]: nextIds };
        prevVisibleSig = visibleSig;
        pinnedOrder = true;
    }

    async function handleDragEnd(event: DragEndEvent) {
        const preview = dragPreview;
        if (event.canceled) {
            dragPreview = null;
            pinnedOrder = false;
            prevVisibleSig = "";
            return;
        }
        if (preview) {
            const prev = siblingOrders[preview.key];
            if (prev && prev.indexOf(preview.uuid) !== preview.targetIndex) {
                applyOptimisticDrop(preview, event);
                dragPreview = null;
                try {
                    await onReorder(
                        preview.kind,
                        preview.uuid,
                        preview.targetIndex,
                    );
                } catch {
                    /* parent reverts via loadOrgTree */
                }
            } else {
                dragPreview = null;
                pinnedOrder = false;
            }
            return;
        }

        const source = event.operation.source;
        if (!source) return;
        const kind = source.type;
        if (kind !== "department" && kind !== "team") return;
        const group = String(
            (source.data as { group?: string } | undefined)?.group ?? "",
        );
        const key = `${kind}::${group}`;
        const prev = siblingOrders[key];
        if (!prev) return;
        const next = move(prev, event);
        const changed = prev.some((id, i) => id !== next[i]);
        if (!changed) return;
        const uuid = String(source.id);
        const newIndex = next.indexOf(uuid);
        if (newIndex < 0) return;
        try {
            await onReorder(kind, uuid, newIndex);
        } catch {
            /* parent reverts */
        }
    }
</script>

{#snippet orderPlaceholder(node: OrgTreeNode)}
    <div
        class="flex items-center gap-2 px-3 py-2.5 mx-2 my-0.5 rounded-xl border border-dashed border-primary/50 bg-primary/5"
        style="padding-left: {1 + node.depth * 1.2}rem"
        aria-hidden="true">
        <span class="w-6 shrink-0"></span>
        <span class="w-6 shrink-0"></span>
        {#if node.kind === "department"}
            <Building2 class="h-4 w-4 shrink-0 text-primary/40" />
        {:else}
            <Users class="h-4 w-4 shrink-0 text-primary/40" />
        {/if}
        <span class="font-medium text-base-content/45">{node.name}</span>
    </div>
{/snippet}

<DragDropProvider onDragOver={handleDragOver} onDragEnd={handleDragEnd}>
    <div class="divide-y divide-base-200">
        {#each displayNodes as n, flatIdx (n.kind + "-" + n.uuid)}
            {#if dragPreview && toDisplayFlatIndex(displayNodes, dragPreview.uuid, dragPreview.flatIndex) === flatIdx}
                {@render orderPlaceholder(dragPreview.node)}
            {/if}
            <OrgTreeSortableRow
                node={n}
                index={siblingIndex(siblingOrders, n)}
                collapsed={isCollapsedDuringDrag(n)}>
                {#snippet row(handleRef)}
                    {#if n.kind === "department"}
                        {#if (n.departmentCount && n.departmentCount > 0) || (n.teamCount && n.teamCount > 0)}
                            <button
                                type="button"
                                class="btn btn-ghost btn-xs btn-square shrink-0"
                                aria-label="部署を展開"
                                onclick={() => onToggleExpand(n.uuid)}>
                                <ChevronRight
                                    class="h-4 w-4 transition-transform {expandedDeptUuids.has(
                                        n.uuid,
                                    )
                                        ? 'rotate-90'
                                        : ''}" />
                            </button>
                        {:else}
                            <span class="w-6 shrink-0"></span>
                        {/if}
                        <Building2 class="h-4 w-4 shrink-0 text-primary/80" />
                        <button
                            type="button"
                            class="min-w-0 flex-1 text-left"
                            onclick={() => onOpen(n)}>
                            <span class="font-medium">{n.name}</span>
                        </button>
                        {#if false}
                            <button
                                type="button"
                                class="btn btn-ghost btn-xs"
                                onclick={() => onCreateDept(n.uuid)}
                                >部署を追加</button>
                            <button
                                type="button"
                                class="btn btn-ghost btn-xs"
                                onclick={() => onCreateTeam(n.uuid)}
                                >チームを追加</button>
                        {/if}
                        <button
                            type="button"
                            class="btn btn-ghost btn-xs"
                            onclick={() => onOpen(n)}>詳細</button>
                        <button
                            type="button"
                            class="btn btn-ghost btn-xs btn-square shrink-0 cursor-grab active:cursor-grabbing touch-none"
                            aria-label="並べ替え"
                            {@attach handleRef}>
                            <Grip class="h-4 w-4 opacity-50" />
                        </button>
                    {:else}
                        <span class="w-6 shrink-0"></span>
                        <Users class="h-4 w-4 shrink-0 text-primary/80" />
                        <button
                            type="button"
                            class="min-w-0 flex-1 text-left"
                            onclick={() => onOpen(n)}>
                            <span class="font-medium">{n.name}</span>
                        </button>
                        <button
                            type="button"
                            class="btn btn-ghost btn-xs"
                            onclick={() => onOpen(n)}>編集</button>
                        <button
                            type="button"
                            class="btn btn-ghost btn-xs btn-square shrink-0 cursor-grab active:cursor-grabbing touch-none"
                            aria-label="並べ替え"
                            {@attach handleRef}>
                            <Grip class="h-4 w-4 opacity-50" />
                        </button>
                    {/if}
                {/snippet}
            </OrgTreeSortableRow>
        {/each}
        {#if dragPreview && toDisplayFlatIndex(displayNodes, dragPreview.uuid, dragPreview.flatIndex) === displayNodes.length}
            {@render orderPlaceholder(dragPreview.node)}
        {/if}
    </div>
</DragDropProvider>
