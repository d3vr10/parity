import {
  create,
  fromBinary,
  fromJson,
  toBinary,
  toJson,
  type JsonValue,
} from "@bufbuild/protobuf";
import {
  EnvelopeSchema,
  Type,
} from "./gen/parity/gateway/v1/gateway_pb";
import {
  SignalingPayloadSchema,
  type SignalingPayload,
} from "./gen/parity/gateway/v1/signaling_pb";

export function envelopeSignaling(payload: SignalingPayload): string {
  const body = toBinary(SignalingPayloadSchema, payload);
  const env = create(EnvelopeSchema, {
    type: Type.SIGNALING,
    payload: body,
  });
  return JSON.stringify(toJson(EnvelopeSchema, env));
}

export function parseEnvelope(data: string): SignalingPayload | null {
  const raw = JSON.parse(data) as JsonValue;
  const env = fromJson(EnvelopeSchema, raw);
  if (env.type !== Type.SIGNALING || env.payload.length === 0) {
    return null;
  }
  return fromBinary(SignalingPayloadSchema, env.payload);
}

export function gatewayURL(): string {
  return import.meta.env.VITE_GATEWAY_WS ?? "ws://127.0.0.1:8081/ws";
}
