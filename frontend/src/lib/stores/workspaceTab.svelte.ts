const TAB_STORAGE_KEY = "growlink.workspace_tab";
const VIEW_MODE_STORAGE_KEY = "growlink.workspace_view_mode";

const WORKSPACE_TABS = ["all", "thisMonth", "past", "planned"] as const;
export type WorkspaceTab = (typeof WORKSPACE_TABS)[number];

const VIEW_MODES = ["card", "table"] as const;
export type WorkspaceViewMode = (typeof VIEW_MODES)[number];

function isWorkspaceTab(value: string | null): value is WorkspaceTab {
    return WORKSPACE_TABS.some((tab) => tab === value);
}

function isWorkspaceViewMode(value: string | null): value is WorkspaceViewMode {
    return VIEW_MODES.some((mode) => mode === value);
}

function readWorkspaceTab(): WorkspaceTab {
    if (typeof localStorage === "undefined") return "all";
    const v = localStorage.getItem(TAB_STORAGE_KEY);
    if (!isWorkspaceTab(v)) return "all";
    return v;
}

function readViewMode(): WorkspaceViewMode {
    if (typeof localStorage === "undefined") return "table";
    const v = localStorage.getItem(VIEW_MODE_STORAGE_KEY);
    if (!isWorkspaceViewMode(v)) return "table";
    return v;
}

class WorkspaceStore {
    workspaceTab = $state<WorkspaceTab>(readWorkspaceTab());
    viewMode = $state<WorkspaceViewMode>(readViewMode());

    changeTab(tab: WorkspaceTab) {
        this.workspaceTab = tab;
        if (typeof localStorage === "undefined") return;
        localStorage.setItem(TAB_STORAGE_KEY, tab);
    }

    changeViewMode(mode: WorkspaceViewMode) {
        this.viewMode = mode;
        if (typeof localStorage === "undefined") return;
        localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode);
    }
}

export const workspace = new WorkspaceStore();
