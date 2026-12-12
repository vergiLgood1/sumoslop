import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig
} from '@/components/ui/chart';
import { formatIDR } from '@/lib/format';

const config = {
  balance: { label: 'Saldo', color: 'var(--chart-1)' }
} satisfies ChartConfig;

export function AreaStats({ data }: { data: Array<{ date: string; balance: number }> }) {
  if (data.length === 0) {
    return (
      <p className='text-muted-foreground py-12 text-center text-sm'>
        Belum ada pergerakan saldo.
      </p>
    );
  }

  return (
    <ChartContainer config={config} className='aspect-auto h-64 w-full'>
      <AreaChart data={data} margin={{ left: 4, right: 4 }}>
        <defs>
          <linearGradient id='fill-balance' x1='0' y1='0' x2='0' y2='1'>
            <stop offset='0%' stopColor='var(--color-balance)' stopOpacity={0.35} />
            <stop offset='100%' stopColor='var(--color-balance)' stopOpacity={0.02} />
          </linearGradient>
        </defs>
        <CartesianGrid vertical={false} />
        <XAxis dataKey='date' tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
        <YAxis
          width={76}
          tickLine={false}
          axisLine={false}
          tickFormatter={(value: number) => formatIDR(value)}
        />
        <ChartTooltip
          content={
            <ChartTooltipContent
              formatter={(value) => formatIDR(Number(value))}
              labelFormatter={(label) => `Tanggal ${label}`}
            />
          }
        />
        <Area
          dataKey='balance'
          type='monotone'
          fill='url(#fill-balance)'
          stroke='var(--color-balance)'
          strokeWidth={2}
        />
      </AreaChart>
    </ChartContainer>
  );
}
