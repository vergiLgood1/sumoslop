/** Wire + domain shape of an account row. Ids are uuid strings. */
export type UserRole = 'user' | 'admin';
export type UserStatus = 'active' | 'suspended';

export type User = {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  role: UserRole;
  status: UserStatus;
  image_url: string | null;
  created_at: string;
  updated_at: string;
};

export type UserFilters = {
  page?: number;
  limit?: number;
  roles?: UserRole[] | string;
  search?: string;
  sort?: string;
};

export type UsersResponse = {
  total_users: number;
  offset: number;
  limit: number;
  users: User[];
};

export type UserPatch = {
  role?: UserRole;
  status?: UserStatus;
};
