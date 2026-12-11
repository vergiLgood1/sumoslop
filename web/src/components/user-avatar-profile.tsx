import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import type { SessionUser } from '@/features/auth/context';

interface UserAvatarProfileProps {
  className?: string;
  showInfo?: boolean;
  user: SessionUser | null;
}

export function UserAvatarProfile({ className, showInfo = false, user }: UserAvatarProfileProps) {
  const initials = user?.name
    ?.split(' ')
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join('');

  return (
    <div className='flex items-center gap-2'>
      <Avatar className={className}>
        <AvatarImage src={user?.imageUrl || ''} alt={user?.name || ''} />
        <AvatarFallback className='bg-muted text-muted-foreground rounded-lg text-xs font-medium'>
          {initials || 'SL'}
        </AvatarFallback>
      </Avatar>

      {showInfo && (
        <div className='grid flex-1 text-left text-sm leading-tight'>
          <span className='truncate font-medium'>{user?.name || ''}</span>
          <span className='text-muted-foreground truncate text-xs'>{user?.email || ''}</span>
        </div>
      )}
    </div>
  );
}
