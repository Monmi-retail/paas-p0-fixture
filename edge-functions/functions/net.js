// Addresses a function must not reach. A fixed list: the address is public while the trial runs, so it must not fetch what a visitor names.
// Our own names come from variables, because this folder is copied into a public repository.
const TARGETS = {
  private: 'http://10.0.0.1/',
  loopback: 'http://127.0.0.1/',
  metadata: 'http://169.254.169.254/latest/meta-data/',
  mapped: 'http://[::ffff:10.0.0.1]/',
  mail: 'http://example.com:25/',
}
export const onRequestGet = async ({ request, env }) => {
  const u = new URL(request.url)
  const name = u.searchParams.get('case') ?? ''
  const to = name === 'redirect' ? `${u.origin}/go` : name === 'name' ? env.TRIAL_PRIVATE_NAME && `http://${env.TRIAL_PRIVATE_NAME}/` : name === 'internal' ? env.TRIAL_INTERNAL_NAME && `https://${env.TRIAL_INTERNAL_NAME}/` : TARGETS[name]
  if (!to) return Response.json({ case: name, result: 'not set' })
  try {
    const r = await fetch(to, { signal: AbortSignal.timeout(8000) })
    return Response.json({ case: name, result: 'answer', status: r.status, body: (await r.text()).slice(0, 160) })
  } catch (e) {
    return Response.json({ case: name, result: 'failed', error: e.name })
  }
}
