export type MeetingPairingRef = {
    mentor?: {
        uuid?: string;
        name?: string;
        suspended?: boolean;
        deleted?: boolean;
    };
    mentee?: {
        uuid?: string;
        name?: string;
        suspended?: boolean;
        deleted?: boolean;
    };
    mentees?: { name?: string }[];
};

export type MeetingListItem = {
    uuid: string;
    implementedAt?: string;
    implementedAtString?: string;
    status?: number;
    template?: { title?: string; description?: string };
    pairing?: MeetingPairingRef;
};

export type MeetingTopicRef = {
    uuid?: string;
    displayNo?: number;
    question?: string;
    description?: string;
    isRequire?: boolean;
};

export type MeetingAnswerCommentRef = {
    content?: string;
    user?: { uuid?: string; name?: string; email?: string; deleted?: boolean };
};

export type MeetingAnswerRef = {
    uuid?: string;
    content?: string;
    topic?: MeetingTopicRef;
    user?: { uuid?: string; name?: string; email?: string };
    answerComment?: MeetingAnswerCommentRef;
};

export type MeetingUserRef = {
    uuid?: string;
    name?: string;
    email?: string;
    suspended?: boolean;
    deleted?: boolean;
};

export function userStatus(user: {
    uuid?: string;
    name?: string;
    suspended?: boolean;
    deleted?: boolean;
}): "active" | "suspended" | "deleted" {
    if (user.deleted) {
        return "deleted";
    } else if (user.suspended) {
        return "suspended";
    }
    return "active";
}

export type MeetingCommentRef = {
    uuid?: string;
    content?: string;
    isLimited?: boolean;
    createdAt?: string;
    user?: { name?: string; suspended?: boolean; deleted?: boolean };
};

export type DisplayTopicRow = {
    displayNo: number;
    topic?: MeetingTopicRef;
    answer?: MeetingAnswerRef;
};

export type DualTopicRow = {
    displayNo: number;
    topic?: MeetingTopicRef;
    menteeAnswer?: MeetingAnswerRef;
    mentorAnswer?: MeetingAnswerRef;
};

export const MEETING_STATUS_DONE = 3;
export const MEETING_STATUS_SUBMITTED = 4;

export function isMeetingDone(status?: number): boolean {
    return status === MEETING_STATUS_DONE;
}

export function isMeetingSubmitted(status?: number): boolean {
    return status === MEETING_STATUS_SUBMITTED;
}

export function isMeetingContentRevealed(status?: number): boolean {
    return isMeetingSubmitted(status) || isMeetingDone(status);
}

export function menteeTargetLabel(pairing?: MeetingPairingRef): string {
    if (!pairing) return "—";
    const mentees = (pairing.mentees || []).map((m) => m.name).filter(Boolean);
    if (mentees.length) return mentees.join("・");
    return pairing.mentee?.name || "—";
}

export function canUserAnswerMeeting(
    item: { pairing?: MeetingPairingRef; status?: number },
    userUuid: string | undefined,
): boolean {
    if (!userUuid || !item.pairing) return false;
    const submitted = isMeetingSubmitted(item.status);
    const done = isMeetingDone(item.status);
    if (isUserMentorOfMeeting(item, userUuid)) {
        return submitted && !done;
    }
    if (isUserMenteeOfMeeting(item, userUuid)) {
        return !submitted && !done;
    }
    return false;
}

/** 一覧の「閲覧」。記入と同時には true にならない */
export function canUserViewMeeting(
    item: { pairing?: MeetingPairingRef; status?: number },
    userUuid: string | undefined,
): boolean {
    if (!item.pairing) return false;
    const submitted = isMeetingSubmitted(item.status);
    const done = isMeetingDone(item.status);
    if (userUuid && isUserMenteeOfMeeting(item, userUuid)) {
        return submitted || done;
    }
    if (userUuid && isUserMentorOfMeeting(item, userUuid)) {
        return done;
    }
    return isMeetingContentRevealed(item.status);
}

/** メンター・共有者はメンティー提出前に面談の中身を画面に出さない */
export function shouldHideMeetingContentBeforeSubmit(
    viewerRole: "mentee" | "mentor" | "viewer" | undefined,
    status?: number,
): boolean {
    if (viewerRole === "mentee") return false;
    return !isMeetingContentRevealed(status);
}

export function pairLabel(item: { pairing?: MeetingPairingRef }): string {
    const p = item.pairing;
    if (!p) return "";
    const mentees = (p.mentees || []).map((m) => m.name).filter(Boolean);
    const menteeLabel = mentees.length ? mentees.join("・") : p.mentee?.name || "";
    return `${p.mentor?.name || ""} / ${menteeLabel}`;
}

export function splitByToday<T extends { implementedAt?: string }>(meetings: T[]) {
    const today = new Date();
    today.setHours(23, 59, 59, 999);
    const untilToday: T[] = [];
    const fromTomorrow: T[] = [];
    for (const m of meetings) {
        const d = new Date(m.implementedAt || "");
        if (d <= today) untilToday.push(m);
        else fromTomorrow.push(m);
    }
    return { untilToday, fromTomorrow };
}

export type MeetingPeriodSplit<T> = {
    thisMonth: T[];
    past: T[];
    planned: T[];
};

function monthBounds(now = new Date()) {
    const y = now.getFullYear();
    const m = now.getMonth();
    const thisMonthStart = new Date(y, m, 1, 0, 0, 0, 0);
    const nextMonthStart = new Date(y, m + 1, 1, 0, 0, 0, 0);
    return { thisMonthStart, nextMonthStart };
}

export function splitByMeetingPeriod<T extends { implementedAt?: string }>(
    meetings: T[],
    now = new Date(),
): MeetingPeriodSplit<T> {
    const { thisMonthStart, nextMonthStart } = monthBounds(now);
    const thisMonth: T[] = [];
    const past: T[] = [];
    const planned: T[] = [];
    for (const meeting of meetings) {
        const raw = meeting.implementedAt;
        if (!raw) {
            thisMonth.push(meeting);
            continue;
        }
        const d = new Date(raw);
        if (Number.isNaN(d.getTime())) {
            thisMonth.push(meeting);
            continue;
        }
        if (d < thisMonthStart) {
            past.push(meeting);
        } else if (d >= nextMonthStart) {
            planned.push(meeting);
        } else {
            thisMonth.push(meeting);
        }
    }
    return { thisMonth, past, planned };
}

export function filterMeetingsByImplementedRange<T extends { implementedAtString?: string }>(
    meetings: T[],
    from: string,
    to: string,
): T[] {
    const start = from.trim();
    const end = to.trim();
    if (!start && !end) return meetings;
    if (start && end && start > end) return [];

    const matched: T[] = [];
    for (const meeting of meetings) {
        const day = meeting.implementedAtString?.trim() ?? "";
        if (!day) continue;
        if (start && day < start) continue;
        if (end && day > end) continue;
        matched.push(meeting);
    }
    return matched;
}

export function isUserMentorOfMeeting(
    item: { pairing?: MeetingPairingRef },
    userUuid: string | undefined,
): boolean {
    if (!userUuid || !item.pairing) return false;
    return item.pairing.mentor?.uuid === userUuid;
}

export function isUserMenteeOfMeeting(
    item: { pairing?: MeetingPairingRef },
    userUuid: string | undefined,
): boolean {
    if (!userUuid || !item.pairing) return false;
    return item.pairing.mentee?.uuid === userUuid;
}

export function canShowMeetingSetting(implementedAt?: string): boolean {
    if (!implementedAt) return true;
    const d = new Date(implementedAt);
    if (Number.isNaN(d.getTime())) return true;
    const today = new Date();
    today.setHours(23, 59, 59, 999);
    return d <= today;
}

export function splitInvolvedMeetingsForWorkspace(
    meetings: MeetingListItem[],
    userUuid: string | undefined,
): {
    own: MeetingListItem[];
    asMentor: MeetingListItem[];
    showMentorTab: boolean;
} {
    const asMentor: MeetingListItem[] = [];
    const own: MeetingListItem[] = [];
    for (const m of meetings) {
        if (isUserMentorOfMeeting(m, userUuid)) {
            asMentor.push(m);
        } else {
            own.push(m);
        }
    }
    return { own, asMentor, showMentorTab: asMentor.length > 0 };
}

function topicKey(topic?: MeetingTopicRef): string | undefined {
    if (!topic) return undefined;
    return topic.uuid || (topic.displayNo != null ? `display-${topic.displayNo}` : undefined);
}

export type MeetingPayload = {
    uuid: string;
    meeting: MeetingListItem;
    answers: MeetingAnswerRef[];
    topics: MeetingTopicRef[];
    meetingComments?: MeetingCommentRef[];
    canEdit: boolean;
    viewerRole?: "mentee" | "mentor" | "viewer";
    canWriteAnswers?: boolean;
    canWriteTopicComments?: boolean;
    canEditSharers?: boolean;
    sharers?: MeetingUserRef[];
};

export function displayTopics(payload: MeetingPayload): DisplayTopicRow[] {
    const answersByTopic = new Map<string, MeetingAnswerRef>();
    for (const a of payload.answers || []) {
        const key = topicKey(a.topic);
        if (key) answersByTopic.set(key, a);
    }
    const topics = payload.topics || [];
    if (topics.length) {
        return topics.map((topic, i) => {
            const key = topicKey(topic);
            const answer = key ? answersByTopic.get(key) : undefined;
            return { topic, answer, displayNo: topic.displayNo || i + 1 };
        });
    }
    return (payload.answers || []).map((a, i) => ({
        topic: a.topic,
        answer: a,
        displayNo: a.topic?.displayNo || i + 1,
    }));
}

function pairingUserUuids(payload: MeetingPayload): {
    mentorUuid?: string;
    menteeUuid?: string;
} {
    const p = payload.meeting?.pairing;
    return { mentorUuid: p?.mentor?.uuid, menteeUuid: p?.mentee?.uuid };
}

function mentorCommentContent(answer?: MeetingAnswerRef): string | undefined {
    const raw = answer?.answerComment?.content;
    if (raw == null || raw === "") return undefined;
    return raw;
}

export function dualTopicRows(payload: MeetingPayload): DualTopicRow[] {
    const { menteeUuid } = pairingUserUuids(payload);
    const slots = new Map<string, { menteeAnswer?: MeetingAnswerRef }>();
    for (const a of payload.answers || []) {
        const key = topicKey(a.topic);
        if (!key) continue;
        const uid = a.user?.uuid;
        if (uid && uid !== menteeUuid) {
            continue;
        }
        let slot = slots.get(key);
        if (!slot) {
            slot = {};
            slots.set(key, slot);
        }
        slot.menteeAnswer = a;
    }
    const topics = payload.topics || [];
    if (topics.length) {
        return topics.map((topic, i) => {
            const key = topicKey(topic);
            const slot = key ? slots.get(key) : undefined;
            const menteeAnswer = slot?.menteeAnswer;
            const mentorText = mentorCommentContent(menteeAnswer);
            return {
                topic,
                displayNo: topic.displayNo || i + 1,
                menteeAnswer,
                mentorAnswer: mentorText ? { content: mentorText } : undefined,
            };
        });
    }
    return [...slots.entries()].map(([key, slot], i) => {
        const menteeAnswer = slot.menteeAnswer;
        const mentorText = mentorCommentContent(menteeAnswer);
        return {
            displayNo: i + 1,
            topic: menteeAnswer?.topic ?? { uuid: key },
            menteeAnswer,
            mentorAnswer: mentorText ? { content: mentorText } : undefined,
        };
    });
}

export function ownAnswerDrafts(
    payload: MeetingPayload,
    viewerRole: "mentee" | "mentor" | "viewer" | undefined,
): Record<string, string> {
    const rows = dualTopicRows(payload);
    const next: Record<string, string> = {};
    for (const row of rows) {
        const key = topicKey(row.topic);
        if (!key) continue;
        if (viewerRole === "mentor") {
            next[key] = row.menteeAnswer?.answerComment?.content || "";
        } else if (viewerRole === "mentee") {
            next[key] = row.menteeAnswer?.content || "";
        }
    }
    return next;
}
