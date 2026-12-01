import { writable } from "svelte/store";

export const pairingListRefresh = writable(0);

export function bumpPairingListRefresh() {
	pairingListRefresh.update((value) => value + 1);
}
