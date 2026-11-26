<script lang="ts">
    import { useSortable } from "@dnd-kit-svelte/svelte/sortable";
    import { CollisionPriority } from "@dnd-kit/abstract";
    import { closestCenter } from "@dnd-kit/collision";
    import { SortableKeyboardPlugin } from "@dnd-kit/dom/sortable";

    import type { Snippet } from "svelte";
    import type { OrgTreeNode } from "./org-tree-dnd";
    import { orgSiblingGroupKey } from "./org-tree-dnd";

    type Props = {
        node: OrgTreeNode;
        index: number;
        collapsed: boolean;
        row: Snippet<
            [handleRef: import("svelte/attachments").Attachment<Element>]
        >;
    };

    let { node, index, collapsed = false, row }: Props = $props();

    const group = $derived(
        orgSiblingGroupKey(node).slice(node.kind.length + 2),
    );

    const { ref, handleRef } = useSortable({
        id: () => node.uuid,
        index: () => index,
        type: () => node.kind,
        accept: () => node.kind,
        group: () => group,
        data: () => ({ group }),
        collisionPriority: CollisionPriority.Low,
        collisionDetector: () => closestCenter,
        plugins: [SortableKeyboardPlugin],
    });
</script>

<div
    {@attach ref}
    class="flex items-center gap-2 px-4 transition-colors
    {collapsed
        ? 'h-0 py-0 overflow-hidden opacity-0 pointer-events-none border-0'
        : 'py-3 hover:bg-base-200/40'}"
    style="padding-left: {1 + node.depth * 1.2}rem"
    aria-hidden={collapsed}>
    {@render row(handleRef)}
</div>
