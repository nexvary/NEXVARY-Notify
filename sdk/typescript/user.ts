export function inbox(token: string, base = "") {
  return async function call(
    path: string,
    data?: unknown,
    method = data ? "POST" : "GET",
  ) {
    const r = await fetch(base + "/api/v1/" + path, {
      method,
      redirect: "error",
      headers: {
        Authorization: "Bearer " + token,
        "Content-Type": "application/json",
      },
      body: JSON.stringify(data),
      signal: AbortSignal.timeout(5000),
    });
    if (!r.ok) throw Error(String(r.status));
    return r.json();
  };
}
