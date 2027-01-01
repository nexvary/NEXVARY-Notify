// Server runtimes only. Pass environment from the host.
export function notify(env: Record<string, string | undefined>) {
  return {
    async send({
      type,
      userId,
      resourceId,
      id = crypto.randomUUID(),
    }: {
      type: string;
      userId: string;
      resourceId: string;
      id?: string;
    }) {
      const base = env.NEXVARY_NOTIFY_URL || "";
      if (
        env.NEXVARY_NOTIFY_ENABLED !== "true" ||
        !/^https:\/\/|^http:\/\/127\.0\.0\.1(:\d+)?$/.test(base)
      )
        return false;
      for (let i = 0; i < 2; i++) {
        try {
          const r = await fetch(base + "/api/v1/events", {
            method: "POST",
            redirect: "error",
            headers: {
              Authorization: "Bearer " + env.NEXVARY_NOTIFY_TOKEN,
              "Content-Type": "application/json",
            },
            body: JSON.stringify({
              event_id: id,
              type,
              recipient: { user_id: userId },
              resource_id: resourceId,
            }),
            signal: AbortSignal.timeout(2000),
          });
          if (r.status < 500) return r.status === 202;
        } catch {}
      }
      return false;
    },
  };
}
