import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, loadEnv, type Plugin } from 'vite'

const envDir = '..'

function servePdfjsAssets(): Plugin {
  const packageDir = dirname(fileURLToPath(import.meta.resolve('pdfjs-dist/package.json')))
  const pathsByUrl = new Map(
    ['wasm', 'cmaps', 'standard_fonts'].flatMap((folder) =>
      readdirSync(join(packageDir, folder)).map((name) => [`/pdfjs/${folder}/${name}`, join(packageDir, folder, name)]),
    ),
  )
  return {
    name: 'serve-pdfjs-assets',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const path = pathsByUrl.get(req.url ?? '')
        if (!path) return next()
        if (path.endsWith('.js')) res.setHeader('Content-Type', 'text/javascript')
        if (path.endsWith('.wasm')) res.setHeader('Content-Type', 'application/wasm')
        res.end(readFileSync(path))
      })
    },
    generateBundle() {
      for (const [url, path] of pathsByUrl) {
        this.emitFile({ type: 'asset', fileName: url.slice(1), source: readFileSync(path) })
      }
    },
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, envDir, '')
  return {
    plugins: [react(), tailwindcss(), servePdfjsAssets()],
    envDir,
    server: {
      port: 5173,
      proxy: {
        '/api': `http://localhost:${env.PORT || '8080'}`,
      },
    },
  }
})
