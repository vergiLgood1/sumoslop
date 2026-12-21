import { NavGroup } from '@/types';

/**
 * Sidebar groups mirror Sumopod's menu. Items that are not part of the demo stay
 * visible but disabled, and every enabled item points at a working page.
 */
export const navGroups: NavGroup[] = [
  {
    label: 'Overview',
    items: [
      {
        title: 'Dashboard',
        url: '/dashboard/overview',
        icon: 'dashboard',
        shortcut: ['d', 'd']
      }
    ]
  },
  {
    label: 'Learning',
    items: [{ title: 'Learn', url: '#', icon: 'learn', disabled: true }]
  },
  {
    label: 'Services',
    items: [
      {
        title: 'Chat',
        url: '/dashboard/chat',
        icon: 'chat',
        shortcut: ['c', 'c']
      },
      {
        title: 'AI',
        url: '#',
        icon: 'robot',
        isActive: true,
        items: [
          { title: 'Models', url: '/dashboard/ai/models', icon: 'robot' },
          { title: 'Playground', url: '/dashboard/ai/playground', icon: 'chat' },
          { title: 'Usage', url: '/dashboard/ai/usage', icon: 'chart' }
        ]
      },
      { title: 'Apps (Services)', url: '#', icon: 'apps', disabled: true },
      { title: 'API Services', url: '/dashboard/ai/api-keys', icon: 'key' },
      {
        title: 'Managed Payment',
        url: '/dashboard/managed-payment',
        icon: 'managedPayment'
      },
      { title: 'Security Advisor', url: '#', icon: 'securityAdvisor', disabled: true },
      { title: 'Cloud Payments', url: '#', icon: 'cloudPayments', disabled: true }
    ]
  },
  {
    label: 'Infrastructure',
    items: [
      {
        title: 'Pods',
        url: '#',
        icon: 'pods',
        isActive: true,
        items: [
          { title: 'Deployments', url: '/dashboard/containers', icon: 'box' },
          { title: 'Templates', url: '/dashboard/containers/templates', icon: 'box' }
        ]
      },
      { title: 'VPS', url: '#', icon: 'vps', disabled: true },
      { title: 'Database', url: '#', icon: 'database', disabled: true },
      { title: 'Object Storage', url: '#', icon: 'objectStorage', disabled: true },
      { title: 'Domains', url: '#', icon: 'domains', disabled: true }
    ]
  },
  {
    label: 'Communication',
    items: [
      { title: 'Email SMTP', url: '#', icon: 'emailSmtp', disabled: true },
      { title: 'Email Inbox', url: '#', icon: 'emailInbox', disabled: true },
      { title: 'Social API', url: '#', icon: 'socialApi', disabled: true }
    ]
  },
  {
    label: 'Account',
    items: [
      {
        title: 'Billing',
        url: '/dashboard/billing',
        icon: 'billing',
        shortcut: ['b', 'b']
      },
      { title: 'Affiliate', url: '#', icon: 'affiliate', disabled: true },
      {
        title: 'Settings',
        url: '/dashboard/settings',
        icon: 'settings',
        shortcut: ['s', 's']
      },
      { title: 'Support', url: '#', icon: 'support', disabled: true }
    ]
  },
  {
    label: 'Admin',
    items: [
      {
        title: 'Users',
        url: '/dashboard/users',
        icon: 'teams',
        shortcut: ['u', 'u'],
        access: { role: 'admin' }
      },
      {
        title: 'Products',
        url: '/dashboard/product',
        icon: 'product',
        shortcut: ['p', 'p'],
        access: { role: 'admin' }
      }
    ]
  }
];
