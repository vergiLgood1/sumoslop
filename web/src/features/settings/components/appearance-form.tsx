import { useSyncExternalStore } from 'react';
import { useTheme } from '@/components/themes/theme-provider';

import { Icons } from '@/components/icons';
import { useThemeConfig } from '@/components/themes/active-theme';
import { THEMES } from '@/components/themes/theme.config';
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldLabel,
  FieldLegend,
  FieldSet,
  FieldTitle
} from '@/components/ui/field';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { useSidebar } from '@/components/ui/sidebar';
import { cn } from '@/lib/utils';

import { SettingsSection } from './settings-section';

const MODES = [
  { value: 'light', label: 'Terang', icon: Icons.sun },
  { value: 'dark', label: 'Gelap', icon: Icons.moon },
  { value: 'system', label: 'Sistem', icon: Icons.laptop }
] as const;

// The mode is only known in the browser; render no selection until mounted.
const subscribeNoop = () => () => {};
function useMounted() {
  return useSyncExternalStore(
    subscribeNoop,
    () => true,
    () => false
  );
}

/** Applies instantly, like the header's theme picker: there is nothing to save. */
export function AppearanceForm() {
  const { activeTheme, setActiveTheme } = useThemeConfig();
  const { theme, resolvedTheme, setTheme } = useTheme();
  const { open, setOpen } = useSidebar();
  const mounted = useMounted();
  const dark = mounted && resolvedTheme === 'dark';

  return (
    <SettingsSection
      title='Tampilan'
      description='Pilih tema dan mode. Perubahan langsung terlihat dan diingat di perangkat ini.'
    >
      <FieldSet>
        <FieldLegend variant='label'>Tema</FieldLegend>
        <FieldDescription>Tiap kartu digambar dengan warna tema itu sendiri.</FieldDescription>
        <RadioGroup
          value={activeTheme}
          onValueChange={(value) => setActiveTheme(String(value))}
          className='grid-cols-2 sm:grid-cols-3'
        >
          {THEMES.map((option) => (
            <FieldLabel
              key={option.value}
              htmlFor={`theme-${option.value}`}
              className='gap-0 overflow-hidden'
            >
              <ThemeSwatch theme={option.value} dark={dark} />
              <Field orientation='horizontal'>
                <FieldTitle className='flex-1'>{option.name}</FieldTitle>
                <RadioGroupItem id={`theme-${option.value}`} value={option.value} />
              </Field>
            </FieldLabel>
          ))}
        </RadioGroup>
      </FieldSet>

      <FieldSet>
        <FieldLegend variant='label'>Mode</FieldLegend>
        <RadioGroup
          value={mounted ? (theme ?? 'system') : ''}
          onValueChange={(value) => {
            if (value === 'light' || value === 'dark' || value === 'system') setTheme(value);
          }}
          className='grid-cols-3'
        >
          {MODES.map(({ value, label, icon: Icon }) => (
            <FieldLabel key={value} htmlFor={`mode-${value}`}>
              <Field orientation='horizontal'>
                <FieldContent className='flex-row items-center gap-2'>
                  <Icon className='text-muted-foreground size-4' />
                  <FieldTitle>{label}</FieldTitle>
                </FieldContent>
                <RadioGroupItem id={`mode-${value}`} value={value} />
              </Field>
            </FieldLabel>
          ))}
        </RadioGroup>
      </FieldSet>

      <FieldSet>
        <FieldLegend variant='label'>Sidebar</FieldLegend>
        <FieldDescription>Bagaimana sidebar mulai terbuka di desktop. ⌘B kapan saja.</FieldDescription>
        <RadioGroup
          value={open ? 'expanded' : 'collapsed'}
          onValueChange={(value) => setOpen(value === 'expanded')}
          className='grid-cols-2'
        >
          {[
            { value: 'expanded', label: 'Terbuka', hint: 'Ikon dan label' },
            { value: 'collapsed', label: 'Tertutup', hint: 'Hanya ikon' }
          ].map((option) => (
            <FieldLabel key={option.value} htmlFor={`sidebar-${option.value}`}>
              <Field orientation='horizontal'>
                <FieldContent>
                  <FieldTitle>{option.label}</FieldTitle>
                  <FieldDescription>{option.hint}</FieldDescription>
                </FieldContent>
                <RadioGroupItem id={`sidebar-${option.value}`} value={option.value} />
              </Field>
            </FieldLabel>
          ))}
        </RadioGroup>
      </FieldSet>
    </SettingsSection>
  );
}

/** A tiny dashboard drawn inside its own `data-theme`, so that theme's tokens apply here only. */
function ThemeSwatch({ theme, dark }: { theme: string; dark: boolean }) {
  return (
    <div
      aria-hidden='true'
      data-theme={theme}
      className={cn(
        'bg-sidebar flex h-[80px] w-full gap-[6px] border-b p-[6px] font-sans',
        dark && 'dark'
      )}
    >
      <div className='flex w-[20px] flex-col gap-[4px] pt-[4px]'>
        <span className='bg-sidebar-primary size-[12px] rounded-sm' />
        <span className='bg-sidebar-foreground/30 h-[4px] w-[12px] rounded-full' />
        <span className='bg-sidebar-foreground/30 h-[4px] w-[12px] rounded-full' />
      </div>
      <div className='bg-background text-foreground flex flex-1 flex-col gap-[4px] rounded-md p-[6px] shadow-xs'>
        <span className='text-[10px] leading-none font-semibold'>Aa</span>
        <div className='flex flex-1 items-end gap-[2px]'>
          {[45, 70, 55, 90, 65].map((h, i) => (
            <span key={i} className='bg-chart-1 flex-1 rounded-[2px]' style={{ height: `${h}%` }} />
          ))}
        </div>
        <span className='bg-primary h-[6px] w-[32px] rounded-full' />
      </div>
    </div>
  );
}
