// HTTP client for API calls
import { ApiError, ApiResponse } from '../types';

export interface HttpClientConfig {
  baseURL: string;
  headers?: Record<string, string>;
  auth?: {
    type: 'bearer' | 'basic' | 'none';
    token?: string;
    username?: string;
    password?: string;
  };
}

export class HttpClient {
  private baseURL: string;
  private headers: Record<string, string>;
  private authConfig?: HttpClientConfig['auth'];

  constructor(config: HttpClientConfig) {
    this.baseURL = config.baseURL;
    this.headers = {
      'Content-Type': 'application/json',
      ...config.headers,
    };
    this.authConfig = config.auth;
  }

  private buildUrl(path: string): string {
    return `${this.baseURL}${path}`;
  }

  private getAuthHeaders(): Record<string, string> {
    if (!this.authConfig) return {};

    if (this.authConfig.type === 'bearer' && this.authConfig.token) {
      return {
        Authorization: `Bearer ${this.authConfig.token}`,
      };
    }

    if (this.authConfig.type === 'basic' && this.authConfig.username && this.authConfig.password) {
      const credentials = btoa(`${this.authConfig.username}:${this.authConfig.password}`);
      return {
        Authorization: `Basic ${credentials}`,
      };
    }

    return {};
  }

  private async request<T>(
    method: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH',
    path: string,
    options?: {
      body?: any;
      headers?: Record<string, string>;
      query?: Record<string, any>;
    }
  ): Promise<T> {
    const url = new URL(this.buildUrl(path));

    // Add query parameters
    if (options?.query) {
      Object.entries(options.query).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          url.searchParams.append(key, String(value));
        }
      });
    }

    const headers = {
      ...this.headers,
      ...this.getAuthHeaders(),
      ...options?.headers,
    };

    const response = await fetch(url.toString(), {
      method,
      headers,
      body: options?.body ? JSON.stringify(options.body) : undefined,
    });

    if (!response.ok) {
      const error: ApiError = {
        message: `HTTP ${response.status}: ${response.statusText}`,
        status: response.status,
      };
      throw error;
    }

    return response.json();
  }

  async get<T>(path: string, query?: Record<string, any>): Promise<T> {
    return this.request<T>('GET', path, { query });
  }

  async post<T>(path: string, body?: any, options?: { headers?: Record<string, string> }): Promise<T> {
    return this.request<T>('POST', path, { body, headers: options?.headers });
  }

  async put<T>(path: string, body?: any): Promise<T> {
    return this.request<T>('PUT', path, { body });
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>('DELETE', path);
  }

  async patch<T>(path: string, body?: any): Promise<T> {
    return this.request<T>('PATCH', path, { body });
  }

  // Special method for form data (used in file uploads)
  async postFormData<T>(path: string, formData: FormData): Promise<T> {
    const authHeaders = this.getAuthHeaders();
    const response = await fetch(this.buildUrl(path), {
      method: 'POST',
      headers: authHeaders,
      body: formData,
    });

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    return response.json();
  }
}

export function createHttpClient(config: HttpClientConfig): HttpClient {
  return new HttpClient(config);
}
