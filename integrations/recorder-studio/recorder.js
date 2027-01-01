export function recording(sender, consent, userId, session, state, transition) {
  if (!consent || state === "segment.saved") return Promise.resolve(false);
  return sender.send({
    type: "recording." + state,
    userId,
    resourceId: session,
    id: transition,
  });
}
