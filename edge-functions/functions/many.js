// Asks for this site's own file `n` times, one after another, and says how many answers came before the limit of outgoing requests.
export const onRequestGet = async ({ request }) => {
  const url = new URL(request.url)
  const n = Math.min(Number(url.searchParams.get('n') ?? 60) || 0, 200)
  let answers = 0
  let error = ''
  for (let i = 0; i < n; i++) {
    try {
      const r = await fetch(new URL(`/index.html?i=${i}`, url))
      await r.arrayBuffer()
      answers++
    } catch (e) {
      error = String(e?.message ?? e).slice(0, 120)
      break
    }
  }
  return Response.json({ asked: n, answers, error })
}
