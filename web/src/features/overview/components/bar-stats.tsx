import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig
} from '@/components/ui/chart';
import { formatIDR } from '@/lib/format';

import type { DailyFlow } from '../utils';

const config = {
  masuk: { label: 'Masuk', color: 'var(--chart-2)' },
  keluar: { label: 'Keluar', color: 'var(--chart-4)' }
} satisfies ChartConfig;

export function BarStats({ data }: { data: DailyFlow[] }) {
  const empty = data.every((day) => day.masuk === 0 && day.keluar === 0);

  if (empty) {
    return (
      <p className='text-muted-foreground py-12 text-center text-sm'>
        Belum ada transaksi dalam tujuh hari terakhir.
      </p>
    );
  }

  return (
    <ChartContainer config={config} className='aspect-auto h-64 w-full'>
      <BarChart data={data} margin={{ left: 4, right: 4 }}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey='date' tickLine={false} axisLine={false} tickMargin={8} />
        <YAxis
          width={76}
          tickLine={false}
          axisLine={false}
          tickFormatter={(value: number) => formatIDR(value)}
        />
        <ChartTooltip
          content={<ChartTooltipContent formatter={(value) => formatIDR(Number(value))} />}
        />
        <ChartLegend content={<ChartLegendContent />} />
        <Bar dataKey='masuk' fill='var(--color-masuk)' radius={4} />
        <Bar dataKey='keluar' fill='var(--color-keluar)' radius={4} />
      </BarChart>
    </ChartContainer>
  );
}
