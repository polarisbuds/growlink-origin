export type ProgressDoneMonthPoint = {
    year: number;
    month: number;
    label: string;
    done: number;
};

export type ProgressBreakdownRow = {
    uuid: string;
    name: string;
    departmentName?: string;
    pending: number;
    draft: number;
    submitted: number;
    done: number;
    donePercent?: number;
    usersPending?: string[];
    usersDraft?: string[];
    usersSubmitted?: string[];
    usersDone?: string[];
};

export type ProgressDepartmentRow = {
    uuid: string;
    name: string;
    depth: number;
    isTotal: boolean;
    userCount: number;
    pairCount: number;
    notDoneCount: number;
    submittedCount: number;
    submittedPercent: number;
    doneCount: number;
    donePercent: number;
    pairDonePercent: number;
    planDonePercent: number;
    teams?: ProgressTeamRow[];
};

export type ProgressTeamRow = {
    uuid: string;
    name: string;
    isTotal: boolean;
    userCount: number;
    pairCount: number;
    notDoneCount: number;
    submittedCount: number;
    submittedPercent: number;
    doneCount: number;
    donePercent: number;
    pairDonePercent: number;
    planDonePercent: number;
    departments?: string[];
};

export type ProgressDepartmentTable = {
    rows: ProgressDepartmentRow[];
};

export type ProgressDetailPairMeeting = {
    mentorName: string;
    mentorUuid?: string;
    mentorIconUri?: string | null;
    mentorIsSuspended?: boolean | null;
    mentorIsDeleted?: boolean | null;
    menteeName: string;
    menteeUuid?: string;
    menteeIconUri?: string | null;
    menteeIsSuspended?: boolean | null;
    menteeIsDeleted?: boolean | null;
    status: string;
    implementedAt: string;
};

export type ProgressDepartmentDetail = {
    uuid: string;
    name: string;
    pairings: ProgressDetailPairMeeting[];
};
