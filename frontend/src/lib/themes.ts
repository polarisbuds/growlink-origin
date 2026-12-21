export type ThemeOption = { value: string; label: string };

export const THEME_KEY = "growlink-theme";
export const DEFAULT_THEME = "growlink";

export const themeOptions: ThemeOption[] = [
    { value: "growlink", label: "Growlink" },
    { value: "wine", label: "Wine" },
    { value: "sea", label: "Sea" },
    { value: "light", label: "Light" },
    { value: "dark", label: "Dark" },
    { value: "cupcake", label: "Cupcake" },
    { value: "bumblebee", label: "Bumblebee" },
    { value: "emerald", label: "Emerald" },
    { value: "corporate", label: "Corporate" },
    { value: "synthwave", label: "Synthwave" },
    { value: "retro", label: "Retro" },
    { value: "cyberpunk", label: "Cyberpunk" },
    { value: "valentine", label: "Valentine" },
    { value: "halloween", label: "Halloween" },
    { value: "garden", label: "Garden" },
    { value: "forest", label: "Forest" },
    { value: "aqua", label: "Aqua" },
    { value: "lofi", label: "Lofi" },
    { value: "pastel", label: "Pastel" },
    { value: "fantasy", label: "Fantasy" },
    { value: "wireframe", label: "Wireframe" },
    { value: "black", label: "Black" },
    { value: "luxury", label: "Luxury" },
    { value: "dracula", label: "Dracula" },
    { value: "cmyk", label: "Cmyk" },
    { value: "autumn", label: "Autumn" },
    { value: "business", label: "Business" },
    { value: "acid", label: "Acid" },
    { value: "lemonade", label: "Lemonade" },
    { value: "night", label: "Night" },
    { value: "coffee", label: "Coffee" },
    { value: "winter", label: "Winter" },
    { value: "dim", label: "Dim" },
    { value: "nord", label: "Nord" },
    { value: "sunset", label: "Sunset" },
    { value: "caramellatte", label: "Caramellatte" },
    { value: "abyss", label: "Abyss" },
    { value: "silk", label: "Silk" },
];

export function applyTheme(theme: string) {
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem(THEME_KEY, theme);
}
