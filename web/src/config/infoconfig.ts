import type { InfobarContent } from '@/components/ui/infobar';

export const workspacesInfoContent: InfobarContent = {
  title: 'Workspaces Management',
  sections: [
    {
      title: 'Overview',
      description:
        'Every account belongs to exactly one workspace, and the API scopes every request to it. This page shows the workspace your session is signed into, with its name, slug and ID.',
      links: []
    },
    {
      title: 'Team Members',
      description:
        'Open Team Management to see who has access to the workspace and the role each member holds. Admins can invite people; the API decides what the invite may grant.',
      links: [{ title: 'Team Management', url: '/dashboard/workspaces/team' }]
    },
    {
      title: 'Workspace Data',
      description:
        'Products, users, the wallet and its transactions all belong to the workspace. Nothing is shared between accounts, and the server checks the workspace on every request.',
      links: []
    },
    {
      title: 'Server-Side Permissions',
      description:
        'The session payload carries the role, permissions and plan used to hide controls this account cannot use. Every mutation is still checked by the API; the sidebar filter is only there to avoid dead ends.',
      links: [{ title: 'Settings', url: '/dashboard/settings' }]
    }
  ]
};

export const teamInfoContent: InfobarContent = {
  title: 'Team Management',
  sections: [
    {
      title: 'Overview',
      description:
        'This page lists the members of your workspace, their role and their status. The first row is the account you are signed in as.',
      links: []
    },
    {
      title: 'Roles',
      description:
        'Admins can manage the catalogue, users and billing. Members can use the workspace but cannot change who else has access. The role comes from the API session, not from the browser.',
      links: []
    },
    {
      title: 'Inviting Members',
      description:
        'The Invite member action is available to admins only. The API validates the invite and records who sent it.',
      links: []
    },
    {
      title: 'Navigation Visibility',
      description:
        'The sidebar reads the same session snapshot through the `useNav` hook: items can require an admin role, a permission, or a paid plan. Navigation items are configured in `src/config/nav-config.ts`.',
      links: []
    }
  ]
};

export const productInfoContent: InfobarContent = {
  title: 'Product Management',
  sections: [
    {
      title: 'Overview',
      description:
        'The Products page allows you to manage your product catalog. You can view all products in a table format with server-side functionality including sorting, filtering, pagination, and search capabilities. Use the "Add New" button to create new products.',
      links: [
        {
          title: 'Product Management Guide',
          url: '#'
        }
      ]
    },
    {
      title: 'Adding Products',
      description:
        'To add a new product, click the "Add New" button in the page header. You will be taken to a form where you can enter product details including name, description, price, category, and upload product images.',
      links: [
        {
          title: 'Adding Products Documentation',
          url: '#'
        }
      ]
    },
    {
      title: 'Editing Products',
      description:
        'You can edit existing products by clicking on a product row in the table. This will open the product edit form where you can modify any product information. Changes are saved automatically when you submit the form.',
      links: [
        {
          title: 'Editing Products Guide',
          url: '#'
        }
      ]
    },
    {
      title: 'Deleting Products',
      description:
        'Products can be deleted from the product listing table. Click the delete action for the product you want to remove. You will be asked to confirm the deletion before the product is permanently removed from your catalog.',
      links: [
        {
          title: 'Product Deletion Policy',
          url: '#'
        }
      ]
    },
    {
      title: 'Table Features',
      description:
        'The product table includes several powerful features to help you manage large product catalogs efficiently. You can sort columns by clicking on column headers, filter products using the filter controls, navigate through pages using pagination, and quickly find products using the search functionality.',
      links: [
        {
          title: 'Table Features Documentation',
          url: '#'
        },
        {
          title: 'Sorting and Filtering Guide',
          url: '#'
        }
      ]
    },
    {
      title: 'Product Fields',
      description:
        'Each product can have the following fields: Name (required), Description (optional text), Price (numeric value), Category (for organizing products), and Image Upload (for product photos). All fields can be edited when creating or updating a product.',
      links: [
        {
          title: 'Product Fields Specification',
          url: '#'
        }
      ]
    }
  ]
};
