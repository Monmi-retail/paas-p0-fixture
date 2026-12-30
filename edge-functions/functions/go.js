export const onRequestGet = () => new Response(null, { status: 302, headers: { location: 'http://10.0.0.1/' } })
