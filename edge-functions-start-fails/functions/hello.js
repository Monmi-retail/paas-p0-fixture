const settings = JSON.parse('not json') // fails before any request is answered
export const onRequestGet = () => new Response(settings.text)
