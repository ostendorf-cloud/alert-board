// SPDX-License-Identifier: Elastic-2.0

// The default language has no prefix in its addresses, but people and tools type one. For every
// page of the default language the build writes a redirect page below its prefix, so
// /en-US/guides/x leads to /guides/x. The file server serves static files, so a rule of a running
// server would not reach the image.
//
// The layer also writes redirect pages of its own, for a folder without a page. Their targets lack
// the base path, so below a path they would lead out of the site. They get it here.
import { mkdir, readdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, join, relative, sep } from 'node:path'

const index = 'index.html'

/** The pages of the default language among the files of the site, as paths without slashes around. */
export function defaultPages(files: string[], locales: string[], defaultLocale: string): string[] {
  const others = [...locales, defaultLocale]
  return files
    .filter((file) => file === index || file.endsWith(`/${index}`))
    .map((file) => file.slice(0, -index.length).replace(/\/$/, ''))
    .filter((page) => {
      const first = page.split('/')[0]!
      // Folders of the build start with an underscore, and "devtools" holds previews of the layer.
      return !others.includes(first) && !first.startsWith('_') && first !== 'devtools'
    })
}

/** A redirect page like the ones Nuxt prerenders. The address keeps its query and its anchor. */
export function redirectPage(target: string): string {
  return `<!DOCTYPE html><html><head><script>location.replace("${target}"+location.search+location.hash)</script><meta http-equiv="refresh" content="0; url=${target}"></head></html>`
}

/** Puts the base path in front of the targets of a redirect page that lack it. */
export function withBasePath(html: string, basePath: string): string {
  if (
    !basePath ||
    !/^<!DOCTYPE html><html><head>(<script>location\.replace\([^<]*<\/script>)?<meta http-equiv="refresh"/.test(
      html,
    )
  ) {
    return html
  }
  const add = (match: string, before: string, target: string) =>
    target === basePath || target.startsWith(`${basePath}/`) ? match : `${before}${basePath}${target}`
  return html
    .replace(/(location\.replace\(")(\/(?!\/)[^"]*)/g, add)
    .replace(/(content="0; url=)(\/(?!\/)[^"]*)/g, add)
}

/** Corrects the redirect pages in a folder of static files and adds the ones of the default language. */
export async function writeRedirects(
  publicDir: string,
  locales: string[],
  defaultLocale: string,
  baseUrl: string,
): Promise<void> {
  const basePath = baseUrl.replace(/\/+$/, '')
  const files = (await readdir(publicDir, { recursive: true, withFileTypes: true }))
    .filter((entry) => entry.isFile() && entry.name === index)
    .map((entry) => relative(publicDir, join(entry.parentPath, entry.name)).split(sep).join('/'))
  for (const file of files) {
    const path = join(publicDir, file)
    const html = await readFile(path, 'utf8')
    const fixed = withBasePath(html, basePath)
    if (fixed !== html) await writeFile(path, fixed)
  }
  for (const page of defaultPages(files, locales, defaultLocale)) {
    const path = join(publicDir, defaultLocale, page, index)
    await mkdir(dirname(path), { recursive: true })
    await writeFile(path, redirectPage(`${basePath}/${page}`))
  }
}
