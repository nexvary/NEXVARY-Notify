// Server-side only, after the host validates session ownership and consent.
import { notify } from "../../sdk/typescript/server.js";
export function recording(
  sender: ReturnType<typeof notify>,
  consent: boolean,
  userId: string,
  session: string,
  state:
    | "started"
    | "storage.low"
    | "battery.low"
    | "connection.lost"
    | "connection.restored"
    | "guardian.alert"
    | "stopped"
    | "upload.completed"
    | "upload.failed"
    | "session.completed"
    | "segment.saved",
  transition: string,
) {
  // The authenticated host supplies a stable transition ID for each change.
  // Per-segment events stay local to avoid noisy periodic pushes.
  const allowed = ["started", "stopped", "session.completed", "upload.completed",
    "upload.failed", "storage.low", "battery.low", "connection.lost",
    "connection.restored", "guardian.alert"];
  if (consent !== true || !allowed.includes(state)) return Promise.resolve(false);
  return sender.send({
    type: state === "guardian.alert" ? state : "recording." + state,
    userId,
    resourceId: session,
    id: transition,
  });
}
