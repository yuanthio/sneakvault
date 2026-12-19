export type AuthUser = {
  id: string;
  name: string;
  email: string;
  role: string;
};

export type AuthTokens = {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: AuthUser;
};

export type Address = {
  id: string;
  recipient_name: string;
  phone: string;
  street_address: string;
  city: string;
  postal_code: string;
  is_default: boolean;
  created_at: string;
  updated_at?: string;
};

export type ApiSuccess<T> = {
  success: true;
  data: T;
};
