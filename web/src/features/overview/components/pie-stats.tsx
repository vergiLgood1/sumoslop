import { Cell, Pie, PieChart } from 'recharts';

import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig
} from '@/components/ui/chart';
import { formatIDR } from '@/lib/format';

import type { KindSlice } from '../utils';

const PALETTE = ['var(--chart-1)', 'var(--chart-2)', 'var(--chart-3)', 'var(--chart-4)'];

export function PieStats({ data }: { data: KindSlice[] }) {
  if (data.length === 0) {
    return (
      <p className='text-muted-foreground py-12 text-center text-sm'>
        Belum ada transaksi untuk dibandingkan.
      </p>
    );
  }

  const config = Object.fromEntries(
    data.map((slice) => [slice.kind, { label: slice.label }])
  ) satisfies ChartConfig;

  return (
    <ChartContainer config={config} className='mx-auto aspect-square h-64'>
      <PieChart>
        <ChartTooltip
          content={<ChartTooltipContent nameKey='kind' formatter={(value) => formatIDR(Number(value))} />}
        />
        <Pie data={data} dataKey='value' nameKey='kind' innerRadius={52} strokeWidth={2}>
          {data.map((slice, index) => (
            <Cell key={slice.kind} fill={PALETTE[index % PALETTE.length]} />
          ))}
        </Pie>
        <ChartLegend content={<ChartLegendContent nameKey='kind' />} />
      </PieChart>
    </ChartContainer>
  );
}
