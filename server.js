'use strict'
// Answers GET / with `select 1` from the connected Monmi database. Rehearsal only: it prints no address and no password.
const http = require('node:http')
const { Pool } = require('pg')

const { DATABASE_URL, DATABASE_CA, PORT = '8080' } = process.env
let pool = null
if (DATABASE_URL && DATABASE_CA) {
  const url = new URL(DATABASE_URL)
  url.searchParams.delete('sslmode') // the certificate below takes its place, and the name is still checked
  pool = new Pool({ connectionString: url.href, ssl: { ca: DATABASE_CA }, max: 1, connectionTimeoutMillis: 5000, query_timeout: 5000 })
  pool.on('error', () => console.error('an idle connection was lost'))
}

async function answer() {
  if (!pool) return [503, { ok: false, why: 'DATABASE_URL and DATABASE_CA are not both set; connect the database, then deploy' }]
  try {
    const r = await pool.query("select 1 as one, current_setting('server_version') as version, (select ssl from pg_stat_ssl where pid = pg_backend_pid()) as tls")
    return [200, { ok: r.rows[0].one === 1, ...r.rows[0] }]
  } catch (e) {
    return [503, { ok: false, why: String(e.code || 'timeout') }] // the text of an error can name the host
  }
}

const server = http.createServer(async (req, res) => {
  const [status, body] = req.url === '/healthz' ? [200, { ok: true }] : await answer()
  res.writeHead(status, { 'content-type': 'application/json', 'cache-control': 'no-store' }).end(JSON.stringify(body) + '\n')
})
server.listen(Number(PORT), '0.0.0.0')
process.on('SIGTERM', () => server.close(() => process.exit(0)))
