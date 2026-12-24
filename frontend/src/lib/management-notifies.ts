import { api, apiGetCached } from "#lib/api";

export type RemindSettings = {
    notifyStartWeek: number;
    notifyTime: string;
    notifyAtMonday: boolean;
    notifyAtTuesday: boolean;
    notifyAtWednesday: boolean;
    notifyAtThursday: boolean;
    notifyAtFriday: boolean;
};

export function remindWeekdayUuidsFromFlags(flags: {
    notifyAtMonday: boolean;
    notifyAtTuesday: boolean;
    notifyAtWednesday: boolean;
    notifyAtThursday: boolean;
    notifyAtFriday: boolean;
}): string[] {
    const out: string[] = [];
    if (flags.notifyAtMonday) out.push("monday");
    if (flags.notifyAtTuesday) out.push("tuesday");
    if (flags.notifyAtWednesday) out.push("wednesday");
    if (flags.notifyAtThursday) out.push("thursday");
    if (flags.notifyAtFriday) out.push("friday");
    return out;
}

export const LINE_WORKS_MESSAGE_META = [
    {
        title: "未提出",
        description: "回答の未提出を通知する通知文です。「メンティーにのみ」通知が送信されます。",
        allows: {
            ctrl: false,
            insertUpd: true,
        },
    },
    {
        title: "未実施",
        description: "面談の未実施を通知する通知文です。「メンターにのみ」通知が送信されます。",
        allows: {
            ctrl: false,
            insertUpd: true,
        },
    },
    {
        title: "提出",
        description:
            "回答を記入し提出したことを通知する通知文です。「メンターにのみ」通知が送信されます。",
        allows: {
            ctrl: false,
            insertUpd: true,
        },
    },
    {
        title: "提出取消",
        description:
            "回答済みを取り消したことを通知する通知文です。「メンターにのみ」通知が送信されます。",
        allows: {
            ctrl: false,
            insertUpd: true,
        },
    },
    {
        title: "面談作成(自動)",
        description: `月次の面談計画が作成されたことを通知する通知文です。
「メンター」・「メンティー」ともに通知が送信されます。`,
        allows: {
            ctrl: true,
            insertUpd: false,
        },
    },
    {
        title: "面談作成(手動)",
        description: `面談計画が操作で作成されたことを通知する通知文です。作成者により通知先は以下に分岐します。
・「メンティー」が作成した場合は、「メンターにのみ」に通知が送信されます。
・「メンター」が作成した場合は、「メンティーにのみ」に通知が送信されます。`,
        allows: {
            ctrl: true,
            insertUpd: true,
        },
    },
    {
        title: "面談日設定",
        description: `面談の実施日を設定したことを通知する通知文です。
・「メンター」が削除した場合は「メンティーにのみ」通知が送信されます。
・「メンティー」が削除した場合は「メンターにのみ」通知が送信されます。`,
        allows: {
            ctrl: true,
            insertUpd: true,
        },
    },
    {
        title: "面談日削除",
        description: `面談の実施日を手動で削除したことを通知する通知文です。
・「メンター」が削除した場合は「メンティーにのみ」通知が送信されます。
・「メンティー」が削除した場合は「メンターにのみ」通知が送信されます。`,
        allows: {
            ctrl: true,
            insertUpd: true,
        },
    },
] as const;
export type LineWorksMessageRow = {
    no: number;
    uuid: string;
    title: string;
    content: string;
    description: string;
    allows: {
        ctrl: boolean;
        insertUpd: boolean;
    };
};
export async function loadLineWorksMessages(): Promise<LineWorksMessageRow[]> {
    try {
        const data = await apiGetCached<{
            messages?: { no: number; uuid: string; title: string; content: string }[];
        }>("/api/v1/management/settings/line-works-messages");
        const rows = (data.messages ?? []).map((row) => {
            const meta = lineWorksMessageMeta(row.title);
            return { ...row, ...meta };
        });
        rows.sort((a, b) => a.order - b.order);
        return rows.map(({ order: _order, ...row }) => row);
    } catch {
        return [];
    }
}

export type PeriodicMeetingIgnoreRow = {
    uuid: string;
    description: string;
    ignoredAtFrom: string;
    ignoredAtTo: string;
    createdByUserId: number;
    createdByUserUuid: string;
    createdByUserName: string;
    createdAt: string;
};

const PERIODIC_MEETING_IGNORES_PATH = "/api/v1/management/settings/periodic-meeting-ignores";

export async function loadPeriodicMeetingIgnores(): Promise<PeriodicMeetingIgnoreRow[]> {
    const data = await api<{ items?: PeriodicMeetingIgnoreRow[] }>(
        "GET",
        PERIODIC_MEETING_IGNORES_PATH,
    );
    return data.items ?? [];
}

export async function createPeriodicMeetingIgnore(input: {
    description: string;
    ignoredAtFrom: string;
    ignoredAtTo: string;
}): Promise<PeriodicMeetingIgnoreRow> {
    return api<PeriodicMeetingIgnoreRow>("POST", PERIODIC_MEETING_IGNORES_PATH, input);
}

export async function deletePeriodicMeetingIgnore(uuid: string): Promise<void> {
    await api("DELETE", `${PERIODIC_MEETING_IGNORES_PATH}/${uuid}`);
}

export function tokyoYmdFromISO(iso: string): string {
    return new Intl.DateTimeFormat("en-CA", {
        timeZone: "Asia/Tokyo",
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
    }).format(new Date(iso));
}

export function formatTokyoDate(iso: string): string {
    return new Intl.DateTimeFormat("ja-JP", {
        timeZone: "Asia/Tokyo",
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
    }).format(new Date(iso));
}

export function formatTokyoDateTime(iso: string): string {
    return new Intl.DateTimeFormat("ja-JP", {
        timeZone: "Asia/Tokyo",
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
    }).format(new Date(iso));
}

export function tokyoDayStartISO(ymd: string): string {
    return `${ymd}T00:00:00+09:00`;
}

export function tokyoDayEndISO(ymd: string): string {
    return `${ymd}T23:59:59+09:00`;
}

export function parseCallyRange(value: string): { from: string; to: string } | null {
    const [from, to] = value.split("/");
    if (!from || !to) return null;
    return { from, to };
}

export function ymdInIgnoreRange(
    ymd: string,
    fromYmd: string,
    toYmd: string,
): boolean {
    return ymd >= fromYmd && ymd <= toYmd;
}

export function ymdRangesOverlap(
    fromA: string,
    toA: string,
    fromB: string,
    toB: string,
): boolean {
    return fromA <= toB && toA >= fromB;
}

export function callyRangeOverlapsExistingIgnores(
    range: { from: string; to: string },
    existing: PeriodicMeetingIgnoreRow[],
): boolean {
    const { from, to } = range;
    if (from > to) return true;
    for (let idx = 0; idx < existing.length; idx++) {
        const row = existing[idx];
        const exFrom = tokyoYmdFromISO(row.ignoredAtFrom);
        const exTo = tokyoYmdFromISO(row.ignoredAtTo);
        if (ymdRangesOverlap(from, to, exFrom, exTo)) return true;
    }
    return false;
}

export async function loadRemind(): Promise<RemindSettings | null> {
    try {
        const data = await apiGetCached<{
            notifyStartWeek?: number;
            notifyTime?: string;
            notifyAtMonday?: boolean;
            notifyAtTuesday?: boolean;
            notifyAtWednesday?: boolean;
            notifyAtThursday?: boolean;
            notifyAtFriday?: boolean;
        }>("/api/v1/management/settings/remind");
        return {
            notifyStartWeek:
                data.notifyStartWeek && data.notifyStartWeek >= 1 ? data.notifyStartWeek : 1,
            notifyTime: (data.notifyTime || "09:00").slice(0, 5),
            notifyAtMonday: data.notifyAtMonday ?? true,
            notifyAtTuesday: data.notifyAtTuesday ?? true,
            notifyAtWednesday: data.notifyAtWednesday ?? true,
            notifyAtThursday: data.notifyAtThursday ?? true,
            notifyAtFriday: data.notifyAtFriday ?? true,
        };
    } catch {
        return null;
    }
}

export function lineWorksMessageMeta(title: string) {
    const idx = LINE_WORKS_MESSAGE_META.findIndex((m) => m.title === title);
    const meta = idx >= 0 ? LINE_WORKS_MESSAGE_META[idx] : undefined;
    return {
        order: idx >= 0 ? idx : LINE_WORKS_MESSAGE_META.length,
        description: meta?.description ?? "",
        allows: {
            ctrl: meta?.allows.ctrl ?? false,
            insertUpd: meta?.allows.insertUpd ?? false,
        },
    };
}
