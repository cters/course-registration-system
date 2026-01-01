// Authentication and authorization utilities
export type AuthType = 'bearer' | 'basic' | 'none';

export interface AuthConfig {
  type: AuthType;
  token?: string;
  username?: string;
  password?: string;
}

export function getBasicAuthHeader(username: string, password: string): string {
  const credentials = btoa(`${username}:${password}`);
  return `Basic ${credentials}`;
}

export function getBearerAuthHeader(token: string): string {
  return `Bearer ${token}`;
}

export function buildAuthHeaders(config: AuthConfig): Record<string, string> {
  switch (config.type) {
    case 'bearer':
      return config.token ? { Authorization: getBearerAuthHeader(config.token) } : {};
    case 'basic':
      return config.username && config.password
        ? { Authorization: getBasicAuthHeader(config.username, config.password) }
        : {};
    case 'none':
    default:
      return {};
  }
}

// Default authentication configs
export const getDefaultAuthConfig = (): AuthConfig => {
  return {
    type: 'basic',
    username: process.env.NEXT_PUBLIC_API_USERNAME || 'rest-admin',
    password: process.env.NEXT_PUBLIC_API_PASSWORD || 'test',
  };
};

export const getFlowableAuthConfig = (): AuthConfig => {
  return {
    type: 'basic',
    username: process.env.NEXT_PUBLIC_FLOWABLE_USERNAME || 'rest-admin',
    password: process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD || 'test',
  };
};
