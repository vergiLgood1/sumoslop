import { useState } from 'react';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSeparator,
  FieldSet,
  FieldTitle
} from '@/components/ui/field';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Switch } from '@/components/ui/switch';

import { SettingsSection } from './settings-section';

const NOTIFY_ABOUT = [
  { value: 'all', label: 'Semua aktivitas' },
  { value: 'mentions', label: 'Hanya sebutan dan balasan' },
  { value: 'nothing', label: 'Tidak ada' }
];

const EMAIL = [
  { key: 'productUpdates', label: 'Pembaruan produk', description: 'Fitur baru dan changelog.' },
  {
    key: 'weeklyDigest',
    label: 'Ringkasan mingguan',
    description: 'Rekap pemakaian dan pengeluaran tiap Senin.'
  },
  {
    key: 'securityAlerts',
    label: 'Peringatan keamanan',
    description: 'Masuk baru dan perubahan kata sandi. Disarankan.'
  }
] as const;

const INAPP = [
  { key: 'mentions', label: 'Sebutan', description: 'Saat seseorang menyebut Anda.' },
  { key: 'comments', label: 'Komentar', description: 'Balasan pada produk yang Anda ikuti.' },
  { key: 'usage', label: 'Pemakaian', description: 'Saat saldo atau kuota menipis.' }
] as const;

type Toggles = Record<
  (typeof EMAIL)[number]['key'] | (typeof INAPP)[number]['key'],
  boolean
>;

const DEFAULTS: Toggles = {
  productUpdates: true,
  weeklyDigest: false,
  securityAlerts: true,
  mentions: true,
  comments: true,
  usage: true
};

/**
 * Notification preferences are not stored by the API yet, so this page keeps them in
 * local state and says so. The day the API grows an endpoint, the save call replaces
 * the toast.
 */
export function NotificationsForm() {
  const [notifyAbout, setNotifyAbout] = useState('mentions');
  const [toggles, setToggles] = useState<Toggles>(DEFAULTS);

  return (
    <SettingsSection
      title='Notifikasi'
      description='Pilih apa yang sampai ke Anda. Pilihan ini belum disimpan ke server.'
    >
      <FieldGroup>
        <FieldSet>
          <FieldLegend variant='label'>Beri tahu saya tentang</FieldLegend>
          <RadioGroup value={notifyAbout} onValueChange={(value) => setNotifyAbout(String(value))}>
            {NOTIFY_ABOUT.map((option) => (
              <FieldLabel key={option.value} htmlFor={`notify-${option.value}`}>
                <Field orientation='horizontal'>
                  <FieldContent>
                    <FieldTitle>{option.label}</FieldTitle>
                  </FieldContent>
                  <RadioGroupItem id={`notify-${option.value}`} value={option.value} />
                </Field>
              </FieldLabel>
            ))}
          </RadioGroup>
        </FieldSet>

        <FieldSeparator />

        <FieldSet>
          <FieldLegend variant='label'>Email</FieldLegend>
          <FieldGroup className='gap-4'>
            {EMAIL.map((item) => (
              <Field key={item.key} orientation='horizontal'>
                <FieldContent>
                  <FieldLabel htmlFor={`notify-${item.key}`}>{item.label}</FieldLabel>
                  <FieldDescription>{item.description}</FieldDescription>
                </FieldContent>
                <Switch
                  id={`notify-${item.key}`}
                  checked={toggles[item.key]}
                  onCheckedChange={(checked) =>
                    setToggles((current) => ({ ...current, [item.key]: checked }))
                  }
                />
              </Field>
            ))}
          </FieldGroup>
        </FieldSet>

        <FieldSet>
          <FieldLegend variant='label'>Di aplikasi</FieldLegend>
          <FieldGroup className='gap-4'>
            {INAPP.map((item) => (
              <Field key={item.key} orientation='horizontal'>
                <FieldContent>
                  <FieldLabel htmlFor={`notify-${item.key}`}>{item.label}</FieldLabel>
                  <FieldDescription>{item.description}</FieldDescription>
                </FieldContent>
                <Switch
                  id={`notify-${item.key}`}
                  checked={toggles[item.key]}
                  onCheckedChange={(checked) =>
                    setToggles((current) => ({ ...current, [item.key]: checked }))
                  }
                />
              </Field>
            ))}
          </FieldGroup>
        </FieldSet>

        <div>
          <Button type='button' onClick={() => toast.success('Preferensi notifikasi disimpan')}>
            Simpan preferensi
          </Button>
        </div>
      </FieldGroup>
    </SettingsSection>
  );
}
