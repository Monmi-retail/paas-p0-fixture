import { Hono } from 'hono'

const app = new Hono()
app.get('/api/items/:id', (c) => c.json({ id: c.req.param('id') }))
app.post('/api/items', async (c) => c.json(await c.req.json(), 201))

export default app
