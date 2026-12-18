export type RawPerson = { name: string; email: string };

export type RawGroup = {
    mentor: RawPerson;
    mentees: RawPerson[];
    sharers: RawPerson[];
};

export type BulkPreviewRow = {
    groupIndex: number;
    mentorLabel: string;
    menteeLabel: string;
    error: string;
};

export function parseCsvGroups(text: string): {
    groups: RawGroup[];
    error: string;
} {
    const rows = parseCsvRows(stripBom(text));
    if (rows.length === 0 || rows[0].length === 0) {
        return { groups: [], error: "ファイルが空です" };
    }
    return groupsFromCsvRows(rows);
}

export function parseJsonGroups(text: string): {
    groups: RawGroup[];
    error: string;
} {
    let data: unknown;
    try {
        data = JSON.parse(stripBom(text));
    } catch {
        return { groups: [], error: "JSONの形式が正しくありません" };
    }
    if (!Array.isArray(data)) {
        return { groups: [], error: "JSONは配列にしてください" };
    }
    if (data.length === 0) {
        return { groups: [], error: "登録するペアがありません" };
    }
    return groupsFromJson(data);
}

export function buildLabelPreview(groups: RawGroup[]): BulkPreviewRow[] {
    const rows: BulkPreviewRow[] = new Array(previewCount(groups));
    let idx = 0;
    for (let i = 0; i < groups.length; i++) {
        idx = fillLabelGroup(rows, idx, i, groups[i]);
    }
    return rows;
}

function groupsFromCsvRows(rows: string[][]): {
    groups: RawGroup[];
    error: string;
} {
    let count = 0;
    for (let i = 1; i < rows.length; i++) {
        if (!isBlankRow(rows[i])) count++;
    }
    if (count === 0) return { groups: [], error: "登録するペアがありません" };
    const groups: RawGroup[] = new Array(count);
    let w = 0;
    for (let i = 1; i < rows.length; i++) {
        if (isBlankRow(rows[i])) continue;
        groups[w] = csvRowToGroup(rows[i]);
        w++;
    }
    return { groups, error: "" };
}

function csvRowToGroup(row: string[]): RawGroup {
    let sharerCount = 0;
    for (let i = 2; i < row.length; i++) {
        if (row[i] !== "") sharerCount++;
    }
    const sharers: RawPerson[] = new Array(sharerCount);
    let w = 0;
    for (let i = 1; i < row.length; i++) {
        if (row[i] === "") continue;
        sharers[w] = cellToPerson(row[i]);
        w++;
    }
    return {
        mentor: cellToPerson(row[0] ?? ""),
        mentees: [cellToPerson(row[1] ?? "")],
        sharers: sharers,
    };
}

function groupsFromJson(data: unknown[]): {
    groups: RawGroup[];
    error: string;
} {
    const groups: RawGroup[] = new Array(data.length);
    for (let i = 0; i < data.length; i++) {
        const group = jsonGroup(data[i]);
        if (!group) return { groups: [], error: "mentor と mentees が必要です" };
        groups[i] = group;
    }
    return { groups, error: "" };
}

function jsonGroup(item: unknown): RawGroup | null {
    if (!item || typeof item !== "object") return null;
    const rec = item as {
        mentor?: unknown;
        mentees?: unknown;
        sharers?: unknown;
    };
    if (typeof rec.mentor !== "string" || !Array.isArray(rec.mentees)) return null;
    const mentees: RawPerson[] = new Array(rec.mentees.length);
    for (let i = 0; i < rec.mentees.length; i++) {
        if (typeof rec.mentees[i] !== "string") return null;
        mentees[i] = cellToPerson(rec.mentees[i] as string);
    }
    const sharers = parseJsonSharerStrings(rec.sharers);
    if (sharers === null) return null;
    return { mentor: cellToPerson(rec.mentor), mentees, sharers };
}

function parseJsonSharerStrings(value: unknown): RawPerson[] | null {
    if (value === undefined || value === null) return [];
    if (!Array.isArray(value)) return null;
    const sharers: RawPerson[] = new Array(value.length);
    for (let i = 0; i < value.length; i++) {
        if (typeof value[i] !== "string") return null;
        sharers[i] = cellToPerson(value[i] as string);
    }
    return sharers;
}

function fillLabelGroup(
    rows: BulkPreviewRow[],
    idx: number,
    groupIndex: number,
    group: RawGroup,
): number {
    const mentorLabel = personLabel(group.mentor);
    if (group.mentees.length === 0) {
        rows[idx] = { groupIndex, mentorLabel, menteeLabel: "—", error: "" };
        return idx + 1;
    }
    for (let i = 0; i < group.mentees.length; i++) {
        rows[idx] = {
            groupIndex,
            mentorLabel,
            menteeLabel: personLabel(group.mentees[i]),
            error: "",
        };
        idx++;
    }
    return idx;
}

function personLabel(person: RawPerson): string {
    const name = person.name.trim();
    const email = person.email.trim();
    if (email) return email;
    if (name) return name;
    return "—";
}

function previewCount(groups: RawGroup[]) {
    let n = 0;
    for (let i = 0; i < groups.length; i++) {
        n += groups[i].mentees.length === 0 ? 1 : groups[i].mentees.length;
    }
    return n;
}

function cellToPerson(cell: string): RawPerson {
    const value = cell.trim();
    if (value.includes("@")) return { name: "", email: value };
    return { name: value, email: "" };
}

function isBlankRow(row: string[]) {
    for (let i = 0; i < row.length; i++) {
        if (row[i] !== "") return false;
    }
    return true;
}

function stripBom(text: string) {
    return text.replace(/^\uFEFF/, "");
}

function parseCsvRows(text: string): string[][] {
    const src = text.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
    const rows: string[][] = [];
    let row: string[] = [];
    let cell = "";
    let quoted = false;
    for (let i = 0; i < src.length; i++) {
        const ch = src[i];
        if (quoted) {
            if (ch === '"' && src[i + 1] === '"') {
                cell += '"';
                i++;
                continue;
            }
            if (ch === '"') {
                quoted = false;
                continue;
            }
            cell += ch;
            continue;
        }
        if (ch === '"') {
            quoted = true;
            continue;
        }
        if (ch === ",") {
            row.push(cell.trim());
            cell = "";
            continue;
        }
        if (ch === "\n") {
            row.push(cell.trim());
            rows.push(row);
            row = [];
            cell = "";
            continue;
        }
        cell += ch;
    }
    if (cell.length > 0 || row.length > 0) {
        row.push(cell.trim());
        rows.push(row);
    }
    return rows;
}
