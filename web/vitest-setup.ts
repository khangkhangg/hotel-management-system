import '@testing-library/jest-dom/vitest';

// jsdom does not scroll, and logs "not implemented" for each try.
if (typeof window !== 'undefined') window.scrollTo = () => {};
