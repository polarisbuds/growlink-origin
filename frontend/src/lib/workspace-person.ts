import type { PlanningDirectoryUser } from "#lib/planning-directory";

export function findDirectoryUser(
    users: PlanningDirectoryUser[],
    uuid: string | undefined,
): PlanningDirectoryUser | undefined {
    if (!uuid) return undefined;
    return users.find((u) => u.uuid === uuid);
}
