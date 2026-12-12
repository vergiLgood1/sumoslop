import { Link } from 'react-router';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { StatusPage } from '@/components/status-page';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useAuth } from '@/features/auth/context';
import { cn } from '@/lib/utils';

export function ExclusiveView() {
  const { organization, plan, isLoaded } = useAuth();

  return (
    <PageContainer isLoading={!isLoaded}>
      {plan !== 'pro' ? (
        <StatusPage
          className='py-16'
          icon={<Icons.lock />}
          title='Pro plan required'
          description='This page is only available to organizations on the Pro plan. Upgrade in Billing to unlock it.'
          actions={
            <Link to='/dashboard/billing' className={cn(buttonVariants())}>
              View plans
            </Link>
          }
        />
      ) : (
        <div className='space-y-6'>
          <div>
            <h1 className='flex items-center gap-2 text-3xl font-bold tracking-tight'>
              <Icons.badgeCheck className='text-primary h-7 w-7' />
              Exclusive Area
            </h1>
            <p className='text-muted-foreground'>
              Welcome, <span className='font-semibold'>{organization?.name}</span>! This page
              contains exclusive features for Pro plan organizations.
            </p>
          </div>
          <Card>
            <CardHeader>
              <CardTitle>Thank You for Checking Out the Exclusive Page</CardTitle>
              <CardDescription>
                This means you belong to an organization subscribed to the Pro plan.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className='text-lg'>Have a wonderful day!</div>
            </CardContent>
          </Card>
        </div>
      )}
    </PageContainer>
  );
}