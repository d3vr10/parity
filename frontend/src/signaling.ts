import {
  create,
  fromBinary,
  fromJson,
  toBinary,
  toJson,
  type JsonValue,
} from "@bufbuild/protobuf";
import { EnvelopeSchema, Type } from "./gen/parity/gateway/v1/gateway_pb";
import {
  CallControlPayloadSchema,
  type CallControlPayload,
} from "./gen/parity/calls/v1/call_control_pb";
import {
  SignalingPayloadSchema,
  type SignalingPayload,
} from "./gen/parity/gateway/v1/signaling_pb";

export type ParsedGatewayMessage =
  | { kind: "signaling"; payload: SignalingPayload }
  | { kind: "call_control"; payload: CallControlPayload };

export function envelopeSignaling(payload: SignalingPayload): string {
  const body = toBinary(SignalingPayloadSchema, payload);
  const env = create(EnvelopeSchema, {
    type: Type.SIGNALING,
    payload: body,
  });
  return JSON.stringify(toJson(EnvelopeSchema, env));
}

export function envelopeCallControl(payload: CallControlPayload): string {
  const body = toBinary(CallControlPayloadSchema, payload);
  const env = create(EnvelopeSchema, {
    type: Type.CALL_CONTROL,
    payload: body,
  });
  return JSON.stringify(toJson(EnvelopeSchema, env));
}

/** Parse WebSocket JSON message (gateway Envelope). */
export function parseGatewayEnvelope(data: string): ParsedGatewayMessage | null {
  const raw = JSON.parse(data) as JsonValue;
  const env = fromJson(EnvelopeSchema, raw);
  if (env.payload.length === 0) {
    return null;
  }
  if (env.type === Type.SIGNALING) {
    return {
      kind: "signaling",
      payload: fromBinary(SignalingPayloadSchema, env.payload),
    };
  }
  if (env.type === Type.CALL_CONTROL) {
    return {
      kind: "call_control",
      payload: fromBinary(CallControlPayloadSchema, env.payload),
    };
  }
  return null;
}

/** @deprecated use parseGatewayEnvelope */
export function parseEnvelope(data: string): SignalingPayload | null {
  const m = parseGatewayEnvelope(data);
  if (m?.kind === "signaling") {
    return m.payload;
  }
  return null;
}
