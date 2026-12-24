<script lang="ts">
    import { onMount } from "svelte";
    import { api } from "#lib/api";
    import { showToast } from "#lib/toast";
    import { Camera, CircleQuestionMark, Trash } from "@lucide/svelte";
    import UserIcon from "#lib/components/UserIcon.svelte";
    import { ensureSession } from "#lib/session";
    import { refreshAvatarIcon } from "#lib/avatar-icons";

    type Profile = {
        name?: string;
        email?: string;
        lineWorksId?: string;
        imageUri?: string | null;
        notifyRemindEnabled?: boolean;
        notifySubmitEnabled?: boolean;
        notifyCancelSubmittedEnabled?: boolean;
        notifyCreateMeetingEnabled?: boolean;
        notifySetImplementDateEnabled?: boolean;
        notifyClearImplementDateEnabled?: boolean;
    };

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

    let form = $state({
        name: "",
        email: "",
        lineWorksId: "",
        notifyRemindEnabled: false,
        notifySubmitEnabled: false,
        notifyCancelSubmittedEnabled: false,
        notifyCreateMeetingEnabled: false,
        notifySetImplementDateEnabled: false,
        notifyClearImplementDateEnabled: false,
    });
    let imageUri = $state<string | null>(null);
    let selfUuid = $state("");
    let fieldError = $state("");
    let iconLoading = $state(false);

    let initial = $derived((form.name || "?").slice(0, 1));
    let hasIcon = $derived(!!imageUri);

    onMount(async () => {
        const me = await ensureSession();
        selfUuid = me?.uuid ?? "";
        const profile = await api<Profile>("GET", "/api/v1/setting/profile");
        form = {
            name: profile.name || "",
            email: profile.email || "",
            lineWorksId: profile.lineWorksId?.split("@")[0] ?? "",
            notifyRemindEnabled: !!profile.notifyRemindEnabled,
            notifySubmitEnabled: !!profile.notifySubmitEnabled,
            notifyCancelSubmittedEnabled: !!profile.notifyCancelSubmittedEnabled,
            notifyCreateMeetingEnabled: !!profile.notifyCreateMeetingEnabled,
            notifySetImplementDateEnabled: !!profile.notifySetImplementDateEnabled,
            notifyClearImplementDateEnabled: !!profile.notifyClearImplementDateEnabled,
        };
        imageUri = profile.imageUri ?? null;
    });

    async function saveProfile() {
        fieldError = "";
        try {
            await api("PUT", "/api/v1/setting", form);
            showToast("保存しました");
        } catch (e) {
            fieldError = apiErrorMessage(e, "保存に失敗しました");
            showToast(fieldError, "error");
        }
    }

    async function uploadIcon(e: Event) {
        const input = e.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        if (!file) return;

        if (!file.type.startsWith("image/")) {
            showToast("画像ファイルを選択してください", "error");
            input.value = "";
            return;
        }
        const sizeByMB = file.size / (1024 * 1024);
        if (sizeByMB > 50) {
            showToast(
                `画像ファイルのサイズは50MB以下で指定してください。現在の画像ファイルのサイズは、${sizeByMB}MBです。`,
                "error",
            );
            input.value = "";
            return;
        }

        iconLoading = true;
        const fd = new FormData();
        fd.append("icon", file);
        try {
            await api("POST", "/api/v1/setting/icon", fd);
            const data = await api<Profile>("GET", "/api/v1/setting/profile");
            imageUri = data.imageUri ?? null;
            if (selfUuid) refreshAvatarIcon(selfUuid);
            showToast("アイコンをアップロードしました");
        } catch {
            showToast("アイコンのアップロードに失敗しました", "error");
        } finally {
            iconLoading = false;
            input.value = "";
        }
    }

    async function deleteIcon() {
        if (iconLoading) return;
        iconLoading = true;
        try {
            await api("DELETE", "/api/v1/setting/icon");
            imageUri = null;
            if (selfUuid) refreshAvatarIcon(selfUuid);
            showToast("アイコンを削除しました");
        } catch {
            showToast("アイコンの削除に失敗しました", "error");
        } finally {
            iconLoading = false;
        }
    }
</script>

<svelte:head><title>設定 - Growlink</title></svelte:head>

<div class="max-w-7xl w-full">
    <h1 class="font-display text-2xl font-semibold">個人設定</h1>
    <p class="text-sm text-base-content/60 mt-1">プロフィールと通知の設定</p>
    <div class="grid grid-cols-5 gap-4">
        <div
            class="mt-6 rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm space-y-5 col-span-3">
            <h2 class="font-semibold">基本情報</h2>

            <div class="flex justify-around gap-2">
                <div class="flex flex-col items-center gap-4 justify-around">
                    <label
                        class="group relative block w-44 cursor-pointer focus-within:outline-none focus-within:ring-2 focus-within:ring-primary/40 focus-within:ring-offset-2 focus-within:ring-offset-base-100"
                        class:pointer-events-none={iconLoading}>
                        <input
                            type="file"
                            class="sr-only"
                            accept="image/*"
                            disabled={iconLoading}
                            onchange={uploadIcon} />
                        <div
                            class="mask mask-squircle relative aspect-square w-full overflow-hidden bg-base-200 border-2 border-base-300 shadow-sm">
                            {#if selfUuid}
                                <UserIcon
                                    uuid={selfUuid}
                                    text={form.name}
                                    width="100%"
                                    height="100%"
                                    roundedFull={false}
                                    alt="" />
                            {:else}
                                <div
                                    class="absolute inset-0 grid place-items-center bg-primary text-4xl font-semibold text-primary-content">
                                    {initial}
                                </div>
                            {/if}

                            <div
                                class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/50 text-white opacity-0 backdrop-blur-[2px] transition-opacity duration-200 group-hover:opacity-100 group-focus-within:opacity-100">
                                <Camera class="h-6 w-6" />
                                <span class="text-sm font-medium"> アイコンを変更 </span>
                            </div>

                            {#if iconLoading}
                                <div
                                    class="absolute inset-0 flex items-center justify-center bg-base-100/80 backdrop-blur-sm">
                                    <span class="loading loading-spinner loading-md text-primary">
                                    </span>
                                </div>
                            {/if}
                        </div>
                        <div class="flex jusitfy-center w-full">
                            <span class="text-xs text-base-content/60">
                                ※50MB以下で指定してください
                            </span>
                        </div>
                    </label>
                    {#if hasIcon}
                        <button
                            type="button"
                            class="btn btn-ghost btn-sm text-error hover:bg-error/10"
                            disabled={iconLoading}
                            onclick={deleteIcon}>
                            <Trash class="h-4 w-4" />
                            アイコンを削除
                        </button>
                    {/if}
                </div>
                <div class="flex flex-col items-start gap-4">
                    <label
                        class="fieldset tooltip w-full flex flex-col"
                        data-tip="登録名の変更は総務人事部へ連絡してください">
                        <span class="text-xs text-base-content/50 self-start"> 氏名 </span>
                        <input class="input mt-1" bind:value={form.name} disabled />
                    </label>

                    <fieldset class="fieldset w-full">
                        <legend class="fieldset-legend">メール</legend>
                        <input
                            class="input mt-1"
                            bind:value={form.email}
                            type="email"
                            disabled
                            aria-label="メール" />
                    </fieldset>

                    <fieldset class="fieldset w-full">
                        <legend class="fieldset-legend">LINE WORKS ID</legend>
                        <div class="join w-full mt-1">
                            <input
                                class="input join-item w-full placeholder-current"
                                class:input-error={!!fieldError}
                                bind:value={form.lineWorksId}
                                placeholder="ローカル部のみ"
                                aria-label="LINE WORKS ID" />
                            <span
                                class="btn join-item no-animation pointer-events-none bg-base-200">
                                @cap
                            </span>
                        </div>
                        <span class="label text-base-content/50 mt-1">
                            ※LINE WORKSのIDが誤っている場合は修正してください
                        </span>
                        {#if fieldError}
                            <span class="label text-error mt-1">
                                {fieldError}
                            </span>
                        {/if}
                    </fieldset>
                </div>
            </div>
            <div class="flex justify-end">
                <button type="button" class="btn btn-primary" onclick={saveProfile}> 保存 </button>
            </div>
        </div>

        <div
            class="mt-6 rounded-3xl border border-base-300 bg-base-100 p-6 shadow-sm flex flex-col justify-between col-span-2">
            <div>
                <h2 class="font-semibold">LINE WORKS通知設定</h2>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-3 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifyRemindEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">回答未提出・面談未実施通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="回答が未提出、面談の未実施のリマインド通知です" />
                    </div>
                </label>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-2 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifySubmitEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">回答提出通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="紐づけられているメンティが回答を提出したことを知らせる通知です" />
                    </div>
                </label>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-2 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifyCancelSubmittedEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">提出取消通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="メンティが一度提出した回答の提出を取り下げたことを通知します" />
                    </div>
                </label>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-2 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifyCreateMeetingEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">面談計画作成通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="面談の計画が作成されたことを通知します。月次の自動作成で作成されたことも通知します" />
                    </div>
                </label>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-2 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifySetImplementDateEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">面談実施予定日変更通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="面談の実施予定日が変更されたことを通知します" />
                    </div>
                </label>
                <label
                    class="label cursor-pointer justify-start gap-3 mt-2 rounded-2xl border border-base-300 px-3 py-3 w-full">
                    <input
                        type="checkbox"
                        class="toggle toggle-primary"
                        bind:checked={form.notifyClearImplementDateEnabled} />
                    <div class="flex justify-between">
                        <span class="label text-sm">面談実施予定日未設定通知</span>
                        <CircleQuestionMark
                            class="w-4 h-4 tooltip tooltip-info"
                            data-tip="面談の実施日が取り下げられた（未設定の状態になった）ことを通知します" />
                    </div>
                </label>
            </div>
            <div class="flex justify-end">
                <button type="button" class="btn btn-outline btn-sm mt-4" onclick={saveProfile}>
                    通知設定を保存
                </button>
            </div>
        </div>
    </div>
</div>
