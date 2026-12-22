import type { Component } from "svelte";
import type { LucideProps } from "@lucide/svelte";

export type AvatarMe = {
    uuid: string;
    name: string;
    email: string;
    imageUri?: string | null;
    isSystemAdmin: boolean;
    isAnalyst: boolean;
    canPairing: boolean;
    canAccessPairs: boolean;
    canSpecifyPair: boolean;
};

export type NavItem = {
    href: string;
    label: string;
    icon: Component<LucideProps>;
    active: boolean;
    childs?: NavItem[];
};
