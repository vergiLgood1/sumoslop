import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';

/**
 * Light/dark mode, implemented here instead of next-themes. next-themes ships a
 * <script> element so a Next server render can set the class before hydration; in this
 * client-only app React never executes that script and logs an error for it. index.html
 * carries the same snippet inline, so the first paint already has the right class.
 */

export type Theme = 'light' | 'dark' | 'system';
type ResolvedTheme = 'light' | 'dark';

type ThemeContextValue = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
  resolvedTheme: ResolvedTheme;
  systemTheme: ResolvedTheme;
  themes: Theme[];
};

type ThemeProviderProps = {
  children: React.ReactNode;
  defaultTheme?: Theme;
  storageKey?: string;
};

const STORAGE_KEY = 'theme';
const DARK_QUERY = '(prefers-color-scheme: dark)';

const ThemeContext = createContext<ThemeContextValue | undefined>(undefined);

function isTheme(value: string | null | undefined): value is Theme {
  return value === 'light' || value === 'dark' || value === 'system';
}

function prefersDark(): boolean {
  return typeof window !== 'undefined' && window.matchMedia?.(DARK_QUERY).matches === true;
}

function resolve(theme: Theme): ResolvedTheme {
  return theme === 'system' ? (prefersDark() ? 'dark' : 'light') : theme;
}

function applyTheme(theme: Theme) {
  const root = document.documentElement;
  const dark = resolve(theme) === 'dark';

  // Hold transitions for one frame so the palette swap is instant, not a slow fade.
  const style = document.createElement('style');
  style.textContent = '*,*::before,*::after{transition:none!important}';
  document.head.appendChild(style);

  root.classList.toggle('dark', dark);
  root.style.colorScheme = dark ? 'dark' : 'light';

  window.getComputedStyle(document.body);
  window.setTimeout(() => style.remove(), 1);
}

export default function ThemeProvider({
  children,
  defaultTheme = 'system',
  storageKey = STORAGE_KEY
}: ThemeProviderProps) {
  const [theme, setThemeState] = useState<Theme>(() => {
    try {
      const stored = window.localStorage.getItem(storageKey);
      return isTheme(stored) ? stored : defaultTheme;
    } catch {
      return defaultTheme;
    }
  });
  const [systemTheme, setSystemTheme] = useState<ResolvedTheme>(() =>
    prefersDark() ? 'dark' : 'light'
  );

  const setTheme = useCallback(
    (next: Theme) => {
      setThemeState(next);
      try {
        window.localStorage.setItem(storageKey, next);
      } catch {
        // Private mode: the mode still applies to this tab.
      }
    },
    [storageKey]
  );

  useEffect(() => {
    applyTheme(theme);
  }, [theme]);

  useEffect(() => {
    const media = window.matchMedia?.(DARK_QUERY);
    if (!media) return;

    const onChange = () => {
      setSystemTheme(media.matches ? 'dark' : 'light');
      setThemeState((current) => {
        if (current === 'system') applyTheme('system');
        return current;
      });
    };

    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
  }, []);

  useEffect(() => {
    const onStorage = (event: StorageEvent) => {
      if (event.key !== storageKey) return;
      setThemeState(isTheme(event.newValue) ? event.newValue : defaultTheme);
    };

    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
  }, [storageKey, defaultTheme]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      setTheme,
      resolvedTheme: resolve(theme),
      systemTheme,
      themes: ['light', 'dark', 'system']
    }),
    [theme, setTheme, systemTheme]
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const context = useContext(ThemeContext);
  return (
    context ?? {
      theme: 'system',
      setTheme: () => {},
      resolvedTheme: 'light',
      systemTheme: 'light',
      themes: ['light', 'dark', 'system']
    }
  );
}
