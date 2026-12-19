import { Link } from 'react-router';

import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle
} from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

import type { ContainerTemplate } from '../api/types';

export type TemplateGridProps = {
  templates: ContainerTemplate[];
  isLoading?: boolean;
  isError?: boolean;
};

export function TemplateGrid({ templates, isLoading, isError }: TemplateGridProps) {
  if (isLoading) {
    return (
      <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-3'>
        {Array.from({ length: 3 }).map((_, index) => (
          <Card key={`skeleton-${index}`}>
            <CardHeader>
              <Skeleton className='h-5 w-40' />
              <Skeleton className='h-4 w-56' />
            </CardHeader>
            <CardContent className='space-y-2'>
              <Skeleton className='h-4 w-44' />
              <Skeleton className='h-4 w-32' />
              <Skeleton className='h-4 w-48' />
            </CardContent>
            <CardFooter>
              <Skeleton className='h-8 w-24' />
            </CardFooter>
          </Card>
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <Card>
        <CardContent className='text-destructive py-10 text-center'>
          Gagal memuat template container. Coba muat ulang halaman.
        </CardContent>
      </Card>
    );
  }

  if (templates.length === 0) {
    return (
      <Card>
        <CardContent className='text-muted-foreground py-10 text-center'>
          Belum ada template container aktif.
        </CardContent>
      </Card>
    );
  }

  return (
    <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-3'>
      {templates.map((template) => (
        <Card key={template.id} className='flex flex-col'>
          <CardHeader>
            <CardTitle>{template.display_name}</CardTitle>
            <CardDescription>{template.description}</CardDescription>
          </CardHeader>
          <CardContent className='flex-1 space-y-2 text-sm'>
            <p className='font-mono text-xs'>{template.image}</p>
            <p>{template.container_port ? `Port ${template.container_port}/TCP` : 'Tanpa port'}</p>
            <p className='text-muted-foreground'>
              {template.default_cpu_millis} mCPU / {template.default_memory_mb} MB
            </p>
          </CardContent>
          <CardFooter>
            <Link
              to={`/dashboard/containers/new?template=${encodeURIComponent(template.id)}`}
              className={cn(buttonVariants())}
              aria-label={`Deploy ${template.display_name}`}
            >
              Deploy
            </Link>
          </CardFooter>
        </Card>
      ))}
    </div>
  );
}
