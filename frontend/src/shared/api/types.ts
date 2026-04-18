export type ApiError = {
  code: string;
  message: string;
  details?: unknown;
  request_id?: string;
};

export type PagedDTO<T> = {
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
  data: T[];
};

export type ApiMetadata = {
  pagination?: PagedDTO<unknown>;
  request_id?: string;
  service?: string;
  timestamp?: string;
  version?: string;

  http_status?: number;
};

export type ApiOk<T> = {
  success: true;
  data: T;
  error?: null;
  metadata?: ApiMetadata;
};

export type ApiErr = {
  success: false;
  data?: null;
  error: ApiError;
  metadata?: ApiMetadata;
};

export type APIResponse<T> = ApiOk<T> | ApiErr;

export const isOk = <T>(r: APIResponse<T>): r is ApiOk<T> => r.success === true;
