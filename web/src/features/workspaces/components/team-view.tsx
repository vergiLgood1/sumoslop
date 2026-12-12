import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle
} from '@/components/ui/card';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';
import { teamInfoContent } from '@/config/infoconfig';
import { Can } from '@/features/auth/components/can';
import { useAuth } from '@/features/auth/context';

type TeamMember = {
  id: string;
  name: string;
  email: string;
  role: 'Admin' | 'Member';
  status: 'Active' | 'Invited';
};

const fixtureMembers: TeamMember[] = [
  {
    id: 'm-sarah',
    name: 'Sarah Connor',
    email: 'sarah.connor@example.com',
    role: 'Member',
    status: 'Active'
  },
  {
    id: 'm-alex',
    name: 'Alex Rivera',
    email: 'alex.rivera@example.com',
    role: 'Member',
    status: 'Active'
  },
  {
    id: 'm-maya',
    name: 'Maya Chen',
    email: 'maya.chen@example.com',
    role: 'Member',
    status: 'Invited'
  }
];

function initials(name: string) {
  return name
    .split(' ')
    .map((part) => part[0])
    .filter(Boolean)
    .slice(0, 2)
    .join('')
    .toUpperCase();
}

export function WorkspacesTeamView() {
  const { user, organization } = useAuth();

  const members: TeamMember[] = user
    ? [
        {
          id: user.id,
          name: user.name,
          email: user.email,
          role: user.role === 'admin' ? 'Admin' : 'Member',
          status: 'Active'
        },
        ...fixtureMembers
      ]
    : fixtureMembers;

  return (
    <PageContainer
      pageTitle='Team Management'
      pageDescription='Manage your workspace team, members, roles, security and more.'
      infoContent={teamInfoContent}
    >
      <Card>
        <CardHeader>
          <CardTitle className='flex flex-wrap items-center gap-2'>
            <Icons.teams className='text-muted-foreground h-5 w-5' />
            {organization?.name ?? 'Workspace'} members
            <Badge variant='secondary'>{members.length}</Badge>
          </CardTitle>
          <CardDescription>
            People with access to this workspace and the role they hold.
          </CardDescription>
        </CardHeader>
        <CardContent className='flex flex-col gap-4'>
          <div className='flex flex-wrap items-center justify-between gap-3'>
            <p className='text-muted-foreground text-sm'>
              Admins can invite members and change roles.
            </p>
            <Can role='admin'>
              <Button size='sm'>
                <Icons.plusCircle />
                Invite member
              </Button>
            </Can>
          </div>

          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Member</TableHead>
                <TableHead>Role</TableHead>
                <TableHead>Status</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {members.map((member) => (
                <TableRow key={member.id}>
                  <TableCell>
                    <div className='flex items-center gap-3'>
                      <Avatar size='sm'>
                        <AvatarFallback>{initials(member.name)}</AvatarFallback>
                      </Avatar>
                      <div className='flex min-w-0 flex-col'>
                        <span className='truncate font-medium'>{member.name}</span>
                        <span className='text-muted-foreground truncate text-xs'>
                          {member.email}
                        </span>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge variant={member.role === 'Admin' ? 'default' : 'outline'}>
                      {member.role}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <Badge variant={member.status === 'Active' ? 'secondary' : 'outline'}>
                      {member.status}
                    </Badge>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </PageContainer>
  );
}