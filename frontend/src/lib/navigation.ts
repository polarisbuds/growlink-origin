import {
    Briefcase,
    BuildingComplex,
    CalendarDays,
    ChartNoAxesColumn,
    FileText,
    House,
    ScrollText,
    Settings,
    Shield,
    ShieldCogCorner,
    UserGroup,
    Users,
} from "@lucide/svelte";
import type { AvatarMe, NavItem } from "./types";

function planningTab(search: string, pathname: string): "meetings" | "templates" {
    if (pathname.startsWith("/planning/templates")) return "templates";
    const tab = new URLSearchParams(search).get("tab");
    if (tab === "templates") return "templates";
    return "meetings";
}

function managementTab(
    search: string,
): "users" | "pairings" | "departments" | "roles" | "settings" {
    const tab = new URLSearchParams(search).get("tab");
    const valid = ["users", "pairings", "departments", "roles", "settings"] as const;
    if (tab && (valid as readonly string[]).includes(tab)) {
        return tab as (typeof valid)[number];
    }
    return "users";
}

export function buildNavigation(pathname: string, me: AvatarMe, search = ""): NavItem[] {
    const planningActive = pathname.startsWith("/planning");
    const planningTabValue = planningTab(search, pathname);

    const nav: NavItem[] = [
        {
            href: "/",
            label: "ワークスペース",
            icon: House,
            active: pathname === "/" || pathname === "/workspace",
        },
        {
            href: "/planning",
            label: "プランニング",
            icon: CalendarDays,
            active: planningActive,
            childs: [
                {
                    href: "/planning?tab=meetings",
                    label: "面談",
                    icon: CalendarDays,
                    active: planningActive && planningTabValue === "meetings",
                },
                {
                    href: "/planning?tab=templates",
                    label: "テンプレート",
                    icon: FileText,
                    active: planningActive && planningTabValue === "templates",
                },
            ],
        },
    ];
    if (me.isSystemAdmin) {
        const managementActive = pathname.startsWith("/management");
        const managementTabValue = managementTab(search);
        nav.push({
            href: "/management",
            label: "管理",
            icon: Shield,
            active: managementActive,
            childs: [
                {
                    href: "/management?tab=users",
                    label: "ユーザ一覧",
                    icon: Users,
                    active: managementActive && managementTabValue === "users",
                },
                {
                    href: "/management?tab=pairings",
                    label: "ペア一覧",
                    icon: UserGroup,
                    active: managementActive && managementTabValue === "pairings",
                },
                {
                    href: "/management?tab=departments",
                    label: "組織一覧",
                    icon: BuildingComplex,
                    active: managementActive && managementTabValue === "departments",
                },
                {
                    href: "/management?tab=roles",
                    label: "役職一覧",
                    icon: Briefcase,
                    active: managementActive && managementTabValue === "roles",
                },
                {
                    href: "/management?tab=settings",
                    label: "システム設定",
                    icon: ShieldCogCorner,
                    active: managementActive && managementTabValue === "settings",
                },
            ],
        });
        nav.push({
            href: "/log",
            label: "ログ",
            icon: ScrollText,
            active: pathname.startsWith("/log"),
        });
    }
    if (me.isAnalyst || me.isSystemAdmin) {
        nav.push({
            href: "/progress",
            label: "進捗",
            icon: ChartNoAxesColumn,
            active: pathname.startsWith("/progress"),
        });
    }
    return nav;
}

export function settingsNav(pathname: string): NavItem {
    return {
        href: "/setting",
        label: "設定",
        icon: Settings,
        active: pathname.startsWith("/setting"),
    };
}
