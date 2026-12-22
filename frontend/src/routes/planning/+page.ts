import type { PageLoad } from "./$types";

export const load: PageLoad = ({ url }) => {
    const tab = url.searchParams.get("tab");
    const breadcrumb = tab === "templates" ? "テンプレート" : "全ての面談";
    return { breadcrumb };
};
