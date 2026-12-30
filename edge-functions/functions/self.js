// Calls its own address: the first call is allowed, the call of that call is not.
export const onRequestGet = async ({ request }) => {
  const u = new URL(request.url)
  if (u.searchParams.has('end')) return Response.json([200])
  const r = await fetch(`${u.origin}/self`)
  return Response.json([200, ...(r.ok ? await r.json() : [r.status])])
}
