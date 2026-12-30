// Computes `n` rounds; without `n` it never ends. The clock stands still while code runs, so the work is counted in rounds, not in time.
export const onRequestGet = ({ request }) => {
  const q = new URL(request.url).searchParams.get('n')
  const n = q === null ? Infinity : Number(q)
  let x = 1
  for (let i = 0; i < n; i++) x = (Math.imul(x, 31) + i) | 0
  return new Response(`done ${x}`)
}
