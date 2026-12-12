import { Link } from 'react-router';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useAuth } from '@/features/auth/context';
import { cn } from '@/lib/utils';

function initials(name: string) {
  return (
    name
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('') || '?'
  );
}

/** Read-only view of the signed-in account; editing lives under Settings → Profil. */
export function ProfilePage() {
  const { user } = useAuth();

  return (
    <PageContainer pageTitle='Profil' pageDescription='Akun yang sedang masuk di perangkat ini.'>
      <Card className='max-w-xl'>
        <CardHeader>
          <div className='flex items-center gap-4'>
            <Avatar className='size-16'>
              {user?.imageUrl && <AvatarImage src={user.imageUrl} alt='' />}
              <AvatarFallback className='text-lg'>{initials(user?.name ?? '')}</AvatarFallback>
            </Avatar>
            <div className='flex flex-col gap-1'>
              <CardTitle>{user?.name ?? '—'}</CardTitle>
              <CardDescription>{user?.email ?? '—'}</CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className='flex flex-col gap-4'>
          <div className='flex flex-wrap items-center gap-2'>
            <Badge variant='secondary'>{user?.role === 'admin' ? 'Admin' : 'Pengguna'}</Badge>
            <Badge variant={user?.status === 'suspended' ? 'destructive' : 'outline'}>
              {user?.status === 'suspended' ? 'Ditangguhkan' : 'Aktif'}
            </Badge>
          </div>
          <Link
            to='/dashboard/settings/profile'
            className={cn(buttonVariants({ variant: 'outline' }), 'w-fit')}
          >
            <Icons.edit /> Ubah profil
          </Link>
        </CardContent>
      </Card>
    </PageContainer>
  );
}
