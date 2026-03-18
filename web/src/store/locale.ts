import { create } from 'zustand';
import locales from '../locales';

interface LocaleState {
  lang: string;
  setLang: (lang: string) => void;
  t: (key: string, params?: Record<string, string | number>) => string;
}

export const useLocaleStore = create<LocaleState>((set, get) => ({
  lang: localStorage.getItem('lang') || 'zh-CN',
  setLang: (lang: string) => {
    localStorage.setItem('lang', lang);
    set({ lang });
  },
  t: (key: string, params?: Record<string, string | number>) => {
    const { lang } = get();
    const dict = locales[lang] || locales['zh-CN'];
    let text = dict[key] || key;
    if (params) {
      Object.entries(params).forEach(([k, v]) => {
        text = text.replace(`{${k}}`, String(v));
      });
    }
    return text;
  },
}));
