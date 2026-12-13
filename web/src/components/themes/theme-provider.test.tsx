import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import ThemeProvider, { useTheme } from './theme-provider';

function ModeProbe() {
  const { theme, resolvedTheme, setTheme } = useTheme();

  return (
    <div>
      <span data-testid='theme'>{theme}</span>
      <span data-testid='resolved'>{resolvedTheme}</span>
      <button type='button' onClick={() => setTheme('light')}>
        light
      </button>
      <button type='button' onClick={() => setTheme('dark')}>
        dark
      </button>
    </div>
  );
}

function renderProbe() {
  return render(
    <ThemeProvider>
      <ModeProbe />
    </ThemeProvider>
  );
}

beforeEach(() => {
  window.localStorage.clear();
  document.documentElement.className = '';
  document.documentElement.style.colorScheme = '';
});

afterEach(() => {
  window.localStorage.clear();
  document.documentElement.className = '';
  document.documentElement.style.colorScheme = '';
});

describe('ThemeProvider', () => {
  it('applies the stored mode before the first interaction', async () => {
    window.localStorage.setItem('theme', 'dark');

    renderProbe();

    await waitFor(() => expect(document.documentElement).toHaveClass('dark'));
    expect(document.documentElement.style.colorScheme).toBe('dark');
    expect(screen.getByTestId('theme')).toHaveTextContent('dark');
    expect(screen.getByTestId('resolved')).toHaveTextContent('dark');
  });

  it('switches the html class and remembers the choice', async () => {
    window.localStorage.setItem('theme', 'dark');
    renderProbe();

    await userEvent.click(screen.getByRole('button', { name: 'light' }));

    await waitFor(() => expect(document.documentElement).not.toHaveClass('dark'));
    expect(document.documentElement.style.colorScheme).toBe('light');
    expect(window.localStorage.getItem('theme')).toBe('light');
    expect(screen.getByTestId('resolved')).toHaveTextContent('light');
  });

  it('falls back to the system mode when nothing is stored', () => {
    renderProbe();

    expect(screen.getByTestId('theme')).toHaveTextContent('system');
    // jsdom has no matchMedia, so the light palette is the fallback.
    expect(screen.getByTestId('resolved')).toHaveTextContent('light');
  });
});
