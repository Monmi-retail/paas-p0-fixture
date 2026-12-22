// Writes dist/index.html. The page exists only after the build command has run: dist is not committed.
import { mkdirSync, writeFileSync } from 'node:fs'

const page = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>edge build check</title></head>
<body><p>edge build check v1</p><p>node ${process.version}</p></body>
</html>
`
mkdirSync('dist', { recursive: true })
writeFileSync('dist/index.html', page)
