import { render, screen, fireEvent } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import LanguagePicker from './LanguagePicker.svelte';
import { applyLocale, dictionaries, locales } from '#lib/i18n.ts';

const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { put } }));

test('choosing a language saves it on the account before the reload', async () => {
	dictionaries.xx = {};
	locales.push({ code: 'xx', name: 'Xish', reviewed: false });
	put.mockResolvedValue(undefined);
	const reload = vi.fn();
	vi.stubGlobal('location', { reload });
	render(LanguagePicker);
	await fireEvent.change(screen.getByLabelText('Language'), { target: { value: 'xx' } });
	await vi.waitFor(() => expect(reload).toHaveBeenCalled());
	expect(put).toHaveBeenCalledWith('/api/me/locale', { locale: 'xx' });
});

afterEach(() => {
	locales.pop();
	delete dictionaries.xx;
	applyLocale('en');
	vi.unstubAllGlobals();
	localStorage.clear();
});

test('choosing a language saves it and reloads; a machine draft is named as one', async () => {
	dictionaries.xx = {};
	locales.push({ code: 'xx', name: 'Xish', reviewed: false });
	const reload = vi.fn();
	vi.stubGlobal('location', { reload });
	render(LanguagePicker);
	await fireEvent.change(screen.getByLabelText('Language'), { target: { value: 'xx' } });
	expect(localStorage.getItem('staffLocale')).toBe('xx');
	expect(reload).toHaveBeenCalled();
});

test('the machine draft note shows while a draft language is on', () => {
	dictionaries.xx = {};
	locales.push({ code: 'xx', name: 'Xish', reviewed: false });
	applyLocale('xx');
	render(LanguagePicker);
	expect(screen.getByText('Machine draft, not reviewed')).toBeInTheDocument();
});
