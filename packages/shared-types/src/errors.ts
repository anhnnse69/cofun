export const ERROR_CODES = [
  "AUTH_UNAUTHORIZED",
  "AUTH_FORBIDDEN",
  "AUTH_TOKEN_EXPIRED",
  "AUTH_SESSION_REVOKED",
  "VALIDATION_FAILED",
  "RESOURCE_NOT_FOUND",
  "CONFLICT",
  "ROOM_ACCESS_DENIED",
  "WS_BAD_MESSAGE",
  "WS_RESUME_INVALID",
  "MESSAGE_DUPLICATE_NONCE",
  "RATE_LIMITED",
  "AI_QUOTA_EXCEEDED",
  "AI_DISABLED_BY_ADMIN",
  "UPLOAD_TYPE_NOT_ALLOWED",
  "UPLOAD_SIZE_EXCEEDED",
  "UPLOAD_PRESIGN_FAILED",
  "INTERNAL_ERROR",
  "DEPENDENCY_UNAVAILABLE",
] as const;

export type ErrorCode = (typeof ERROR_CODES)[number];

export type ErrorDetails = Record<string, unknown>;

// Shared by REST and WS. Never put secrets or raw tokens in details.
export interface ApiError {
  code: ErrorCode;
  message: string;
  request_id: string;
  details?: ErrorDetails;
}

export interface RestErrorResponse {
  error: ApiError;
}

export interface WsErrorData extends ApiError {
  nonce?: string;
}

export interface WsErrorEvent {
  op: "ERROR";
  data: WsErrorData;
}

export const IDEMPOTENCY_HEADER = "Idempotency-Key";
