export const photoSrc = (slug: string, id: string, w?: 400 | 800 | 1600 | 2400): string => `/api/public/${slug}/photos/${id}${w ? `?w=${w}` : ''}`;

export const photoSet = (slug: string, id: string): string => ([400, 800, 1600, 2400] as const).map((w) => `${photoSrc(slug, id, w)} ${w}w`).join(', ');
