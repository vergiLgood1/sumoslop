/** Request shapes for the profile and password endpoints. */

/** PATCH /me accepts either field on its own, so both stay optional. */
export type ProfileInput = {
  name?: string;
  image_url?: string;
};

export type PasswordInput = {
  old_password: string;
  new_password: string;
};
