export const onRequestGet = async () => {
  await new Promise((r) => { setTimeout(r, 60_000) })
  return new Response('too late')
}
