export const themeNames = ['classic', 'elegant', 'modern', 'retreat', 'simple', 'busy', 'tech'] as const;
export type ThemeName = (typeof themeNames)[number];
