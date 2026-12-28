// SPDX-License-Identifier: Elastic-2.0

// Gives the web app and the API of the local environment one address, as the Ingress of the chart
// does. An answer passes through as it arrives, so the live updates work.
import { createServer, request } from 'node:http'

createServer((req, res) => {
  const upstream = request(
    {
      hostname: req.url.startsWith('/v1/') ? 'api' : 'web',
      port: 8080,
      method: req.method,
      path: req.url,
      headers: req.headers,
    },
    (reply) => {
      res.writeHead(reply.statusCode, reply.headers)
      reply.pipe(res)
    },
  )
  upstream.on('error', () => {
    if (!res.headersSent) res.writeHead(502)
    res.end()
  })
  res.on('close', () => upstream.destroy())
  req.pipe(upstream)
}).listen(3000)
