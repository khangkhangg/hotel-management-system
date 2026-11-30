// Same rule as the API (reviews.go, privateDetail): the first room or date a public reply names, or ''.
const detail = /\broom\s*#?\d+|\b\d{1,2}\s*(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*|\b\d{1,2}[/.-]\d{1,2}\b/i;

export const privateDetail = (text: string) => text.match(detail)?.[0] ?? '';
