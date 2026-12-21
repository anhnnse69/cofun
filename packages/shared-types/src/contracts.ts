import type { ErrorCode } from "./errors";

// Snowflake BIGINT on the wire: decimal string only, never a JSON number.
export type SnowflakeString = string;
export type IsoDateTime = string;

export interface AttachmentMetadata {
  url: string;
  name: string;
  size: number;
  mime: string;
}

export interface WsEnvelope<TOp extends string, TData> {
  op: TOp;
  event_id: SnowflakeString;
  room_id: string;
  ts: IsoDateTime;
  nonce?: string;
  data: TData;
}

export interface MsgSendData {
  room_id: string;
  nonce: string;
  content: string;
  attachments?: AttachmentMetadata[];
}

export interface MsgAckData {
  nonce: string;
  message_id: SnowflakeString;
  event_id: SnowflakeString;
  status: "sent";
}

export interface MsgCreateData {
  message_id: SnowflakeString;
  nonce: string;
  content: string;
  attachments?: AttachmentMetadata[];
}

export interface PomoStateData {
  status: "idle" | "running" | "paused";
  phase: "focus" | "break";
  started_at: IsoDateTime | null;
  duration_sec: number;
  server_time_offset: number;
}

export interface AiChunkData {
  nonce: string;
  delta: string;
  index: number;
}

export type MsgSendEvent = WsEnvelope<"MSG_SEND", MsgSendData>;
export type MsgAckEvent = WsEnvelope<"MSG_ACK", MsgAckData>;
export type MsgCreateEvent = WsEnvelope<"MSG_CREATE", MsgCreateData>;
export type PomoStateEvent = WsEnvelope<"POMO_STATE", PomoStateData>;
export type AiChunkEvent = WsEnvelope<"AI_CHUNK", AiChunkData>;

export type ClientWsEvent = MsgSendEvent;
export type ServerWsEvent = MsgAckEvent | MsgCreateEvent | PomoStateEvent | AiChunkEvent;

export interface AiInvokeRequest {
  room_id: string;
  nonce: string;
  prompt: string;
  mode: "summary" | "tutor";
}

// Kept here so consumers do not redefine the error code source of truth.
export type { ErrorCode };
