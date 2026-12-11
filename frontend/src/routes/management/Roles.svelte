<script lang="ts">
    import { api } from "$lib/api";
    import { showToast } from "$lib/toast";
    import Trash2 from "lucide-svelte/icons/trash-2";
    import {
        loadOptions as loadOptionsApi,
        loadRoles as loadRolesApi,
        type RoleItem,
    } from "$lib/management-roles";
    import type { Options } from "$lib/management-departments";
    let {
        roles = $bindable<RoleItem[]>([]),
        options = $bindable<Options>({
            departments: [],
            teams: [],
            roles: [],
        }),
        rolesLoading = $bindable(true),
    } = $props();

    function apiErrorMessage(e: unknown, fallback: string): string {
        if (e instanceof Error) {
            try {
                const j = JSON.parse(e.message) as { error?: string };
                if (j?.error) return j.error;
            } catch {
                /* not json */
            }
            if (e.message && e.message !== "unauthorized") return e.message;
        }
        return fallback;
    }

    let createRoleOpen = $state(false);
    let createRoleForm = $state({ name: "" });
    let editRoleOpen = $state(false);
    let editRoleForm = $state({ uuid: "", name: "" });
    let confirmOpen = $state(false);
    let confirmTitle = $state("");
    let confirmMessage = $state("");
    let confirmAction = $state<(() => void | Promise<void>) | null>(null);
    let confirmOnCancel = $state<(() => void) | null>(null);
    let confirmDanger = $state(false);

    async function loadOptions() {
        const o = await loadOptionsApi();
        if (o) options = o;
    }

    async function loadRoles() {
        rolesLoading = true;
        roles = await loadRolesApi();
        rolesLoading = false;
    }

    function openCreateRoleModal() {
        createRoleForm = { name: "" };
        createRoleOpen = true;
    }

    async function saveCreateRole() {
        try {
            await api("POST", "/api/v1/management/roles", createRoleForm);
        } catch (e) {
            showToast(apiErrorMessage(e, "役職の登録に失敗しました"), "error");
            return;
        }
        createRoleOpen = false;
        await Promise.all([loadRoles(), loadOptions()]);
        showToast("役職を登録しました");
    }

    function openEditRoleModal(role: RoleItem) {
        editRoleForm = { uuid: role.uuid, name: role.name };
        editRoleOpen = true;
    }

    async function saveEditRole() {
        try {
            await api("PUT", `/api/v1/management/roles/${editRoleForm.uuid}`, {
                name: editRoleForm.name,
            });
        } catch (e) {
            showToast(apiErrorMessage(e, "役職の更新に失敗しました"), "error");
            return;
        }
        editRoleOpen = false;
        await Promise.all([loadRoles(), loadOptions()]);
        showToast("役職を更新しました");
    }

    function askDeleteRole(role: RoleItem) {
        confirmDanger = true;
        confirmOnCancel = null;
        confirmTitle = "削除の確認";
        confirmMessage = `役職「${role.name}」を削除しますか？`;
        confirmAction = async () => {
            try {
                await api("DELETE", `/api/v1/management/roles/${role.uuid}`);
            } catch (e) {
                showToast(apiErrorMessage(e, "削除に失敗しました"), "error");
                return;
            }
            await Promise.all([loadRoles(), loadOptions()]);
            showToast("役職を削除しました");
        };
        confirmOpen = true;
    }

    async function runConfirm() {
        confirmOpen = false;
        const action = confirmAction;
        confirmAction = null;
        confirmOnCancel = null;
        if (action) await action();
    }

    function cancelConfirm() {
        confirmOpen = false;
        if (confirmOnCancel) confirmOnCancel();
        confirmAction = null;
        confirmOnCancel = null;
    }

    function closeModals() {
        if (confirmOpen) {
            cancelConfirm();
            return;
        }
        createRoleOpen = false;
        editRoleOpen = false;
    }

    function onWindowKeydown(e: KeyboardEvent) {
        if (e.key === "Escape") closeModals();
    }
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="mt-6 max-w-7xl">
    <div class="flex justify-end mb-4">
        <button
            type="button"
            class="btn btn-primary btn-sm"
            onclick={openCreateRoleModal}>
            役職を追加
        </button>
    </div>
    <div
        class="overflow-hidden rounded-3xl border border-base-300 bg-base-100 shadow-sm">
        {#if rolesLoading}
            <div class="p-6 space-y-3">
                {#each Array(3) as _, i (i)}
                    <div class="skeleton h-10 w-full rounded-xl"></div>
                {/each}
            </div>
        {:else if roles.length === 0}
            <div class="p-12 text-center text-base-content/50 text-sm">
                役職が登録されていません
            </div>
        {:else}
            <table class="table">
                <thead>
                    <tr class="text-base-content/70">
                        <th>役職名</th>
                        <th class="w-40 text-right">操作</th>
                    </tr>
                </thead>
                <tbody>
                    {#each roles as role (`role-${role.uuid}`)}
                        <tr>
                            <td class="font-medium">{role.name}</td>
                            <td class="text-right">
                                <div class="flex justify-end gap-2">
                                    <button
                                        type="button"
                                        class="btn btn-ghost btn-sm"
                                        onclick={() => openEditRoleModal(role)}>
                                        名称変更
                                    </button>
                                    <button
                                        type="button"
                                        class="btn btn-ghost btn-sm text-error"
                                        onclick={() => askDeleteRole(role)}
                                        aria-label="削除">
                                        <Trash2 class="h-4 w-4" />
                                    </button>
                                </div>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {/if}
    </div>
</div>

<dialog class="modal backdrop-blur-sm" class:modal-open={confirmOpen}>
    <div class="modal-box">
        <h3 class="font-bold">{confirmTitle}</h3>
        <p class="py-4 text-sm text-base-content/80">{confirmMessage}</p>
        <div class="modal-action">
            <button type="button" class="btn btn-ghost" onclick={cancelConfirm}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn"
                class:btn-error={confirmDanger}
                class:btn-primary={!confirmDanger}
                onclick={runConfirm}>
                {confirmDanger ? "確定" : "変更する"}
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={cancelConfirm}>close</button>
    </form>
</dialog>

<dialog class="modal backdrop-blur-sm" class:modal-open={createRoleOpen}>
    <div class="modal-box max-w-md">
        <h3 class="font-bold text-lg">役職を追加</h3>
        <label class="form-control mt-4">
            <span class="label-text font-medium">役職名</span>
            <input
                class="input input-bordered"
                bind:value={createRoleForm.name} />
        </label>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (createRoleOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={saveCreateRole}>
                追加
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (createRoleOpen = false)}>
            close
        </button>
    </form>
</dialog>

<dialog class="modal backdrop-blur-sm" class:modal-open={editRoleOpen}>
    <div class="modal-box max-w-md">
        <h3 class="font-bold text-lg">役職名の変更</h3>
        <label class="form-control mt-4">
            <span class="label-text font-medium">役職名</span>
            <input
                class="input input-bordered"
                bind:value={editRoleForm.name} />
        </label>
        <div class="modal-action">
            <button
                type="button"
                class="btn btn-ghost"
                onclick={() => (editRoleOpen = false)}>
                キャンセル
            </button>
            <button
                type="button"
                class="btn btn-primary"
                onclick={saveEditRole}>
                保存
            </button>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button type="button" onclick={() => (editRoleOpen = false)}>
            close
        </button>
    </form>
</dialog>
