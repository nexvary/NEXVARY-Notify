// Server-side only, after the host validates session ownership and consent.
import { notify } from "../../sdk/typescript/server.js";
export function recording(
  sender: ReturnType<typeof notify>,
  consent: boolean,
  userId: string,
  session: string,
  state:
    | "started"
    | "stopped"
    | "upload.completed"
    | "upload.failed"
    | "session.completed"
    | "segment.saved",
  transition: string,
) {
  if (!consent || state === "segment.saved") return Promise.resolve(false);
  return sender.send({
    type: "recording." + state,
    userId,
    resourceId: session,
    id: transition,
  });
}
