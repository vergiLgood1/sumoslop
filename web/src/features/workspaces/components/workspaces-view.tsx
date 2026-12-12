import { Link } from 'react-router';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle
} from '@/components/ui/empty';
import { workspacesInfoContent } from '@/config/infoconfig';
import { useAuth } from '@/features/auth/context';
import { Can } from '@/features/auth/components/can';
import { cn } from '@/lib/utils';

export function WorkspacesView() {
  const { organization, plan } = useAuth();

  return (
    <PageContainer
      pageTitle='Workspaces'
      pageDescription='Manage your workspaces and switch between them'
      infoContent={workspacesInfoContent}
    >
      {organization ? (
        <div className='space-y-4'>
          <Card>
            <CardHeader>
              <CardTitle className='flex flex-wrap items-center gap-2'>
                <Icons.workspace className='text-muted-foreground h-5 w-5' />
                {organization.name}
                <Badge variant='secondary'>Active</Badge>
                {plan === 'pro' && <Badge>Pro</Badge>}
              </CardTitle>
              <CardDescription>
                Workspace slug: <span className='font-mono'>{organization.slug}</span>
              </CardDescription>
            </CardHeader>
            <CardContent className='flex flex-wrap items-center justify-between gap-3'>
              <p className='text-muted-foreground text-sm'>
                Workspace ID: <span className='font-mono'>{organization.id}</span>
              </p>
              <div className='flex flex-wrap gap-2'>
                <Link
                  to='/dashboard/workspaces/team'
                  className={cn(buttonVariants({ variant: 'outline' }))}
                >
                  <Icons.teams />
                  View team
                </Link>
                <Can role='admin'>
                  <Link
                    to='/dashboard/workspaces/team'
                    className={cn(buttonVariants({ variant: 'default' }))}
                  >
                    <Icons.settings />
                    Manage
                  </Link>
                </Can>
              </div>
            </CardContent>
          </Card>

          <p className='text-muted-foreground text-sm'>
            Your session is scoped to this workspace. Members, roles and billing all belong to{' '}
            <span className='text-foreground font-medium'>{organization.name}</span>.
          </p>
        </div>
      ) : (
        <Empty className='border py-16'>
          <EmptyHeader>
            <EmptyMedia variant='icon'>
              <Icons.workspace />
            </EmptyMedia>
            <EmptyTitle>No workspace yet</EmptyTitle>
            <EmptyDescription>
              Your account is not attached to a workspace. Sign in with a workspace account to see
              it here.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      )}
    </PageContainer>
  );
}