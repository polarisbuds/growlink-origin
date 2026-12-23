declare global {
    namespace App {
        interface PageData {
            breadcrumb?: string;
        }
    }
}

declare module "cally";

declare module "svelte/elements" {
    export interface SVGAttributes<T extends EventTarget = SVGElement> {
        slot?: string;
    }
    export interface HTMLAttributes<T extends EventTarget = HTMLElement> {
        slot?: string;
    }
    export interface SvelteHTMLElements {
        "calendar-range": import("svelte/elements").HTMLAttributes<HTMLElement> & {
            value?: string;
            months?: number;
            locale?: string;
            "first-day-of-week"?: number;
            "show-outside-days"?: boolean;
        };
        "calendar-month": import("svelte/elements").HTMLAttributes<HTMLElement> & {
            offset?: number;
        };
        "calendar-select-year": import("svelte/elements").HTMLAttributes<HTMLElement> & {
            "max-years"?: number;
        };
        "calendar-select-month": import("svelte/elements").HTMLAttributes<HTMLElement> & {
            "format-month"?: string;
        };
    }
}

export {};
