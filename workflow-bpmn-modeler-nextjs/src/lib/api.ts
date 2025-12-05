// Centralized API utilities for the workflow BPMN modeler

// Base configuration
export const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";
export const FLOWABLE_API_BASE_URL =
  process.env.NEXT_PUBLIC_FLOWABLE_API_BASE_URL || "http://localhost:8080";

// Check if we're in browser environment to use proxy
const getBaseUrl = () => {
  if (typeof window !== "undefined") {
    // In browser, use the proxy routes to avoid CORS
    return window.location.origin;
  }
  // In server-side rendering, use the direct URL
  return API_BASE_URL;
};

const getFlowableBaseUrl = () => {
  if (typeof window !== "undefined") {
    // In browser, use the proxy routes to avoid CORS
    return window.location.origin;
  }
  // In server-side rendering, use the direct URL
  return FLOWABLE_API_BASE_URL;
};

// Endpoint definitions
export const API_ENDPOINTS = {
  // Main application API
  app: `${getBaseUrl()}/api/backend`,

  // Flowable endpoints (using proxy)
  flowableApp: `${getFlowableBaseUrl()}/api/flowable/app-api`,
  flowableService: `${getFlowableBaseUrl()}/api/flowable/service`,
  flowableForm: `${getFlowableBaseUrl()}/api/flowable/form-api`,
  flowableDmn: `${getFlowableBaseUrl()}/api/flowable/dmn-api`,
  flowableProcess: `${getFlowableBaseUrl()}/api/flowable/process-api`,
  flowableTask: `${getFlowableBaseUrl()}/api/flowable/task-api`,
  flowableContent: `${getFlowableBaseUrl()}/api/flowable/content-api`,
  flowableAdmin: `${getFlowableBaseUrl()}/api/flowable/admin`,

  // Additional custom endpoints can be added here
  customService: `${getBaseUrl()}/api/backend/service`,
  formApi: `${getBaseUrl()}/api/backend/form-api`,
  dmnApi: `${getBaseUrl()}/api/backend/dmn-api`,
} as const;

// Type for endpoint keys
export type EndpointKey = keyof typeof API_ENDPOINTS;

// Authentication configuration
export interface AuthConfig {
  type: "bearer" | "basic" | "none";
  token?: string;
  username?: string;
  password?: string;
}

// Default auth configurations for different endpoints
export const AUTH_CONFIGS: Record<string, AuthConfig> = {
  // Basic auth for main app (same as other APIs)
  app: {
    type: "basic",
    username: process.env.NEXT_PUBLIC_API_USERNAME || "rest-admin",
    password: process.env.NEXT_PUBLIC_API_PASSWORD || "test",
  },

  // Basic auth for Flowable APIs
  flowable: {
    type: "basic",
    username: process.env.NEXT_PUBLIC_FLOWABLE_USERNAME || "rest-admin",
    password: process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD || "test",
  },

  // API-specific auth for models API
  models: {
    type: "basic",
    username: process.env.NEXT_PUBLIC_API_USERNAME || "rest-admin",
    password: process.env.NEXT_PUBLIC_API_PASSWORD || "test",
  },
};

// Generic header builder
export const buildHeaders = (
  authConfig: AuthConfig,
  includeContentType: boolean = true
): Record<string, string> => {
  const headers: Record<string, string> = {};

  if (includeContentType) {
    headers["Content-Type"] = "application/json";
  }

  switch (authConfig.type) {
    case "bearer":
      if (authConfig.token) {
        headers["Authorization"] = `Bearer ${authConfig.token}`;
      }
      break;
    case "basic":
      if (authConfig.username && authConfig.password) {
        const basicAuth = btoa(`${authConfig.username}:${authConfig.password}`);
        headers["Authorization"] = `Basic ${basicAuth}`;
      }
      break;
    case "none":
    default:
      // No authentication
      break;
  }

  return headers;
};

// Convenience functions for common auth patterns
export const getAuthHeaders = (includeContentType: boolean = true) => {
  return buildHeaders(AUTH_CONFIGS.app, includeContentType);
};

export const getFlowableAuthHeaders = (includeContentType: boolean = true) => {
  return buildHeaders(AUTH_CONFIGS.flowable, includeContentType);
};

export const getModelsAuthHeaders = (includeContentType: boolean = true) => {
  return buildHeaders(AUTH_CONFIGS.models, includeContentType);
};

// API Client class for making requests
export class ApiClient {
  private endpoint: string;
  private authConfig: AuthConfig;

  constructor(endpointKey: EndpointKey, customAuthConfig?: AuthConfig) {
    this.endpoint = API_ENDPOINTS[endpointKey];

    // Determine auth config based on endpoint
    if (customAuthConfig) {
      this.authConfig = customAuthConfig;
    } else if (endpointKey.startsWith("flowable")) {
      this.authConfig = AUTH_CONFIGS.flowable;
    } else if (endpointKey === "app") {
      this.authConfig = AUTH_CONFIGS.app;
    } else {
      this.authConfig = AUTH_CONFIGS.models;
    }
  }

  private getHeaders(
    includeContentType: boolean = true
  ): Record<string, string> {
    // Refresh token for bearer auth if needed
    if (this.authConfig.type === "bearer" && typeof window !== "undefined") {
      this.authConfig.token = localStorage.getItem("authToken") || undefined;
    }

    return buildHeaders(this.authConfig, includeContentType);
  }

  async get<T>(path: string, params?: Record<string, any>): Promise<T> {
    const url = new URL(`${this.endpoint}${path}`);

    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          url.searchParams.append(key, String(value));
        }
      });
    }

    const response = await fetch(url.toString(), {
      method: "GET",
      headers: this.getHeaders(),
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return response.json();
  }

  async post<T>(
    path: string,
    data?: any,
    options?: { includeContentType?: boolean }
  ): Promise<T> {
    const includeContentType = options?.includeContentType !== false;

    const response = await fetch(`${this.endpoint}${path}`, {
      method: "POST",
      headers: this.getHeaders(includeContentType),
      body: data
        ? includeContentType
          ? JSON.stringify(data)
          : data
        : undefined,
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    if (response.status === 204) {
      // Không có body
      return {} as T; // hoặc `null as unknown as T` tùy bạn muốn
    }

    const text = await response.text();
    return text ? (JSON.parse(text) as T) : ({} as T);
  }

  async put<T>(
    path: string,
    data?: any,
    options?: { includeContentType?: boolean }
  ): Promise<T> {
    const includeContentType = options?.includeContentType !== false;

    const response = await fetch(`${this.endpoint}${path}`, {
      method: "PUT",
      headers: this.getHeaders(includeContentType),
      body: data
        ? includeContentType
          ? JSON.stringify(data)
          : data
        : undefined,
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    if (response.status === 204) {
      // Không có body
      return {} as T; // hoặc `null as unknown as T` tùy bạn muốn
    }

    const text = await response.text();
    return text ? (JSON.parse(text) as T) : ({} as T);
  }

  async delete<T>(path: string): Promise<T> {
    const response = await fetch(`${this.endpoint}${path}`, {
      method: "DELETE",
      headers: this.getHeaders(),
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    // Handle empty responses for DELETE requests
    const text = await response.text();
    return text ? JSON.parse(text) : ({} as T);
  }

  async getText(path: string, params?: Record<string, any>): Promise<string> {
    const url = new URL(`${this.endpoint}${path}`);

    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          url.searchParams.append(key, String(value));
        }
      });
    }

    const response = await fetch(url.toString(), {
      method: "GET",
      headers: this.getHeaders(false), // Don't include content-type for text responses
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return response.text();
  }

  async postText(path: string, data?: any): Promise<string> {
    const response = await fetch(`${this.endpoint}${path}`, {
      method: "POST",
      headers: this.getHeaders(),
      body: data ? JSON.stringify(data) : undefined,
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return response.text();
  }
}

// Factory functions for creating API clients
export const createApiClient = (
  endpointKey: EndpointKey,
  customAuthConfig?: AuthConfig
) => {
  return new ApiClient(endpointKey, customAuthConfig);
};

// Pre-configured clients for common endpoints
export const appApiClient = new ApiClient("app");
export const flowableAppApiClient = new ApiClient("flowableApp");
export const flowableServiceApiClient = new ApiClient("flowableService");
export const flowableFormApiClient = new ApiClient("flowableForm");
export const flowableDmnApiClient = new ApiClient("flowableDmn");
export const flowableProcessApiClient = new ApiClient("flowableProcess");
export const flowableTaskApiClient = new ApiClient("flowableTask");
export const flowableContentApiClient = new ApiClient("flowableContent");
export const formApiClient = new ApiClient("formApi");
export const dmnApiClient = new ApiClient("dmnApi");
export const customServiceApiClient = new ApiClient("customService");

// Utility function for getting endpoint URL
export const getEndpointUrl = (
  endpointKey: EndpointKey,
  path?: string
): string => {
  const baseUrl = API_ENDPOINTS[endpointKey];
  return path ? `${baseUrl}${path}` : baseUrl;
};

// Legacy support - keeping original constants for backward compatibility
export const FLOWABLE_APP_API_BASE_URL = API_ENDPOINTS.flowableApp;

export const handleApiError = (error: any) => {
  console.error("API Error:", error);

  if (error.name === "TypeError" && error.message.includes("fetch")) {
    return {
      message: "Network error. Please check your connection.",
      status: "NETWORK_ERROR",
    };
  }

  if (error.status) {
    return {
      message: error.message || "An error occurred",
      status: error.status,
    };
  }

  return {
    message: error.message || "An unexpected error occurred",
    status: "UNKNOWN_ERROR",
  };
};
