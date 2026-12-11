/** Wire types: exactly what the session envelope carries on the JSON boundary. */
export type WireUser = {
  id: string;
  email: string;
  name: string;
  role: 'user' | 'admin';
  status: 'active' | 'suspended';
  image_url?: string | null;
  created_at?: string;
  updated_at?: string;
};

export type WireOrganization = {
  id: string;
  name: string;
  slug: string;
};

export type WireSession = {
  user: WireUser;
  plan: string;
  permissions: string[];
  organization: WireOrganization | null;
};

/** Domain types: camelCase, owned by the app. */
export type SessionUser = {
  id: string;
  name: string;
  email: string;
  imageUrl?: string;
  role: 'user' | 'admin';
  status: 'active' | 'suspended';
};

export type SessionOrganization = {
  id: string;
  name: string;
  slug: string;
};

export type SessionPayload = {
  user: SessionUser;
  plan: 'free' | 'pro';
  permissions: string[];
  organization: SessionOrganization | null;
};
