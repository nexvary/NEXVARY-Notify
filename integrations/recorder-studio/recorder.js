export function recording(sender, consent, userId, session, state, transition) {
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
