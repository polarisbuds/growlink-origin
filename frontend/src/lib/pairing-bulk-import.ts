export type DirectoryPerson = { uuid: string; name: string; email: string };

export type RawPerson = { name: string; email: string };

export type RawGroup = { mentor: RawPerson; mentees: RawPerson[] };

export type BulkPersonInput = { uuid: string; name: string; email: string };

export type BulkPreviewRow = {
	groupIndex: number;
	mentorLabel: string;
	menteeLabel: string;
	error: string;
	mentor: BulkPersonInput | null;
	mentee: BulkPersonInput | null;
};

export type BulkGroupInput = { mentor: BulkPersonInput; mentees: BulkPersonInput[] };

const NEED_ID = "氏名またはメールアドレスを指定してください";
const NOT_FOUND = "ユーザーが見つかりません";
const AMBIGUOUS = "同姓同名のためメールアドレスを指定してください";
const MISMATCH = "氏名とメールアドレスが一致しません";
const DUP_EMAIL = "メールアドレスが重複しています";
const NEED_MENTEE = "メンティが指定されていません";
const SAME_USER = "メンターと同じユーザをメンティに指定できません";
const DUP_FILE = "ファイル内で同じペアが重複しています";
const DUP_EXISTING = "登録済みのペアです";

export function parseCsvGroups(text: string): { groups: RawGroup[]; error: string } {
	const rows = parseCsvRows(stripBom(text));
	if (rows.length === 0 || rows[0].length === 0) {
		return { groups: [], error: "ファイルが空です" };
	}
	if (rows[0][0].toLowerCase() !== "mentor") {
		return { groups: [], error: "先頭列は mentor にしてください" };
	}
	return groupsFromCsvRows(rows);
}

export function parseJsonGroups(text: string): { groups: RawGroup[]; error: string } {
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

export function buildPreview(
	groups: RawGroup[],
	users: DirectoryPerson[],
	existing: Set<string>,
): BulkPreviewRow[] {
	const rows: BulkPreviewRow[] = new Array(previewCount(groups));
	const seen = new Set<string>();
	let idx = 0;
	for (let i = 0; i < groups.length; i++) {
		idx = fillPreviewGroup(rows, idx, i, groups[i], users, existing, seen);
	}
	return rows;
}

export function bulkRequestFromRows(rows: BulkPreviewRow[]): { groups: BulkGroupInput[] } | null {
	const counts = menteeCounts(rows);
	if (!counts) return null;
	const groups: BulkGroupInput[] = new Array(counts.length);
	const filled = new Array<number>(counts.length).fill(0);
	for (let g = 0; g < counts.length; g++) {
		groups[g] = {
			mentor: { uuid: "", name: "", email: "" },
			mentees: new Array(counts[g]),
		};
	}
	for (let i = 0; i < rows.length; i++) {
		const row = rows[i];
		const slot = filled[row.groupIndex];
		if (slot === 0) groups[row.groupIndex].mentor = row.mentor as BulkPersonInput;
		groups[row.groupIndex].mentees[slot] = row.mentee as BulkPersonInput;
		filled[row.groupIndex] = slot + 1;
	}
	return { groups };
}

export function pairKey(mentorUuid: string, menteeUuid: string) {
	return `${mentorUuid}\0${menteeUuid}`;
}

function groupsFromCsvRows(rows: string[][]): { groups: RawGroup[]; error: string } {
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
	let menteeCount = 0;
	for (let i = 1; i < row.length; i++) {
		if (row[i] !== "") menteeCount++;
	}
	const mentees: RawPerson[] = new Array(menteeCount);
	let w = 0;
	for (let i = 1; i < row.length; i++) {
		if (row[i] === "") continue;
		mentees[w] = cellToPerson(row[i]);
		w++;
	}
	return { mentor: cellToPerson(row[0] ?? ""), mentees };
}

function groupsFromJson(data: unknown[]): { groups: RawGroup[]; error: string } {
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
	const rec = item as { mentor?: unknown; mentees?: unknown };
	if (!rec.mentor || typeof rec.mentor !== "object" || !Array.isArray(rec.mentees)) return null;
	const mentees: RawPerson[] = new Array(rec.mentees.length);
	for (let i = 0; i < rec.mentees.length; i++) {
		const person = jsonPerson(rec.mentees[i]);
		if (!person) return null;
		mentees[i] = person;
	}
	const mentor = jsonPerson(rec.mentor);
	if (!mentor) return null;
	return { mentor, mentees };
}

function jsonPerson(item: unknown): RawPerson | null {
	if (!item || typeof item !== "object") return null;
	const rec = item as { name?: unknown; email?: unknown };
	return {
		name: typeof rec.name === "string" ? rec.name : "",
		email: typeof rec.email === "string" ? rec.email : "",
	};
}

function fillPreviewGroup(
	rows: BulkPreviewRow[],
	idx: number,
	groupIndex: number,
	group: RawGroup,
	users: DirectoryPerson[],
	existing: Set<string>,
	seen: Set<string>,
) {
	const mentor = resolvePerson(users, group.mentor.name, group.mentor.email);
	if (group.mentees.length === 0) {
		rows[idx] = previewRow(groupIndex, mentor, emptyResolved(), joinIssue(mentor.error, NEED_MENTEE));
		return idx + 1;
	}
	for (let i = 0; i < group.mentees.length; i++) {
		const mentee = resolvePerson(users, group.mentees[i].name, group.mentees[i].email);
		rows[idx] = previewRow(groupIndex, mentor, mentee, rowError(mentor, mentee, existing, seen));
		idx++;
	}
	return idx;
}

function rowError(
	mentor: ResolvedPerson,
	mentee: ResolvedPerson,
	existing: Set<string>,
	seen: Set<string>,
) {
	let error = joinIssue(mentor.error, mentee.error);
	if (!mentor.person || !mentee.person) return error;
	if (mentor.person.uuid === mentee.person.uuid) return joinIssue(error, SAME_USER);
	const key = pairKey(mentor.person.uuid, mentee.person.uuid);
	if (seen.has(key)) error = joinIssue(error, DUP_FILE);
	else if (existing.has(key)) error = joinIssue(error, DUP_EXISTING);
	seen.add(key);
	return error;
}

type ResolvedPerson = { person: BulkPersonInput | null; label: string; error: string };

function resolvePerson(users: DirectoryPerson[], name: string, email: string): ResolvedPerson {
	const n = name.trim();
	const e = email.trim().toLowerCase();
	if (!n && !e) return { person: null, label: "", error: NEED_ID };
	if (e) return resolveByEmail(users, n, e);
	return resolveByName(users, n);
}

function resolveByEmail(users: DirectoryPerson[], name: string, email: string): ResolvedPerson {
	let found: DirectoryPerson | null = null;
	for (let i = 0; i < users.length; i++) {
		if (users[i].email.trim().toLowerCase() !== email) continue;
		if (found) return { person: null, label: email, error: DUP_EMAIL };
		found = users[i];
	}
	if (!found) return { person: null, label: email, error: NOT_FOUND };
	if (name && found.name.trim() !== name) return { person: null, label: name, error: MISMATCH };
	return { person: { uuid: found.uuid, name, email }, label: found.name, error: "" };
}

function resolveByName(users: DirectoryPerson[], name: string): ResolvedPerson {
	let found: DirectoryPerson | null = null;
	for (let i = 0; i < users.length; i++) {
		if (users[i].name.trim() !== name) continue;
		if (found) return { person: null, label: name, error: AMBIGUOUS };
		found = users[i];
	}
	if (!found) return { person: null, label: name, error: NOT_FOUND };
	return { person: { uuid: found.uuid, name, email: "" }, label: found.name, error: "" };
}

function previewRow(
	groupIndex: number,
	mentor: ResolvedPerson,
	mentee: ResolvedPerson,
	error: string,
): BulkPreviewRow {
	return {
		groupIndex,
		mentorLabel: mentor.label || "—",
		menteeLabel: mentee.label || "—",
		error,
		mentor: mentor.person,
		mentee: mentee.person,
	};
}

function emptyResolved(): ResolvedPerson {
	return { person: null, label: "", error: "" };
}

function menteeCounts(rows: BulkPreviewRow[]): number[] | null {
	if (rows.length === 0) return null;
	let max = 0;
	for (let i = 0; i < rows.length; i++) {
		if (rows[i].error || !rows[i].mentor || !rows[i].mentee) return null;
		if (rows[i].groupIndex > max) max = rows[i].groupIndex;
	}
	const counts = new Array<number>(max + 1).fill(0);
	for (let i = 0; i < rows.length; i++) counts[rows[i].groupIndex]++;
	return counts;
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

function joinIssue(a: string, b: string) {
	if (!a) return b;
	if (!b) return a;
	return `${a}。${b}`;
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
