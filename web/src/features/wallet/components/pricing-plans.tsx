import { Icons } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { formatIDR } from '@/lib/format';

type Plan = {
  id: string;
  name: string;
  price: number;
  description: string;
  features: string[];
  highlighted?: boolean;
};

/** Shown for comparison only: nothing on the API charges a subscription yet. */
export const pricingPlans: Plan[] = [
  {
    id: 'free',
    name: 'Gratis',
    price: 0,
    description: 'Untuk mencoba alur deploy dan panggilan AI.',
    features: ['1 container aktif', '1 API key', 'Dukungan komunitas']
  },
  {
    id: 'pro',
    name: 'Pro',
    price: 250000,
    description: 'Untuk proyek pribadi yang sudah jalan.',
    features: ['5 container aktif', '5 API key', 'Antrian lebih cepat', 'Log 30 hari'],
    highlighted: true
  },
  {
    id: 'business',
    name: 'Bisnis',
    price: 750000,
    description: 'Untuk tim kecil dengan beberapa layanan.',
    features: ['20 container aktif', 'API key tanpa batas', 'Anggota tim', 'Dukungan prioritas']
  }
];

export type PricingPlansProps = {
  onChoose: () => void;
};

export function PricingPlans({ onChoose }: PricingPlansProps) {
  return (
    <div className='space-y-4'>
      <div>
        <p className='text-sm font-medium'>Paket</p>
        <p className='text-muted-foreground text-sm'>
          Paket belum ditagih otomatis di versi ini. Top up saldo, lalu pakai sesuai kebutuhan.
        </p>
      </div>

      <div className='grid gap-4 md:grid-cols-3'>
        {pricingPlans.map((plan) => (
          <Card key={plan.id} className={plan.highlighted ? 'border-primary' : undefined}>
            <CardHeader>
              <div className='flex items-center justify-between'>
                <CardTitle>{plan.name}</CardTitle>
                {plan.highlighted && <Badge>Paling sering dipakai</Badge>}
              </div>
              <CardDescription>{plan.description}</CardDescription>
            </CardHeader>
            <CardContent className='space-y-4'>
              <p className='text-2xl font-semibold tabular-nums'>
                {plan.price === 0 ? 'Gratis' : `${formatIDR(plan.price)} / bulan`}
              </p>
              <ul className='space-y-1.5'>
                {plan.features.map((feature) => (
                  <li key={feature} className='flex items-center gap-2 text-sm'>
                    <Icons.check className='text-muted-foreground size-4 shrink-0' />
                    {feature}
                  </li>
                ))}
              </ul>
              <Button
                variant={plan.highlighted ? 'default' : 'outline'}
                className='w-full'
                onClick={onChoose}
              >
                Top up saldo
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
