// The value never leaves: only its hash does. It is printed once on purpose, so the log must show it hidden.
export const onRequestGet = async ({ env }) => {
  const v = env.TRIAL_SECRET
  if (!v) return Response.json({ set: false })
  console.log(`secret in the log: ${v}`)
  const h = new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(v)))
  return Response.json({ set: true, sha256: Array.from(h, (b) => b.toString(16).padStart(2, '0')).join('') })
}
