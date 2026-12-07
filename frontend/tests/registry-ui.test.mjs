import { chromium } from 'playwright'
import { expect } from 'playwright/test'
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import assert from 'node:assert/strict'

// Exercise the generated SPA in a real browser, without public upstream traffic.
const root = path.resolve('.output/public')
const server = createServer(async (req, res) => {
  const file = path.join(
    root,
    decodeURIComponent(new URL(req.url, 'http://localhost').pathname),
  )
  try {
    const body = await readFile(file)
    res.setHeader(
      'content-type',
      file.endsWith('.js')
        ? 'text/javascript'
        : file.endsWith('.css')
          ? 'text/css'
          : 'application/octet-stream',
    )
    res.end(body)
  } catch {
    res.setHeader('content-type', 'text/html')
    res.end(await readFile(path.join(root, 'index.html')))
  }
})
await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
const base = `http://127.0.0.1:${server.address().port}`
const browser = await chromium.launch({
  executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH,
  headless: true,
  args: ['--no-sandbox'],
})
const categories = [
  ['SDK Releases', 'flutter_infra_release'],
  ['Engine & Infra', 'flutter_infra'],
  ['Gradle / Maven', 'download.flutter.io'],
  ['Dart SDK', 'dart-archive'],
]
try {
  for (const viewport of [
    { width: 1440, height: 1000 },
    { width: 390, height: 844 },
  ]) {
    const page = await browser.newPage({ viewport })
    const errors = []
    page.on('pageerror', (e) => errors.push(e.message))
    let kind = 'flutter'
    const requests = []
    const items = categories.map(([, category], i) => ({
      id: `${i}`,
      path: `${category}/object-${i}.zip`,
      category,
      size_bytes: 4096,
      digest: 'a'.repeat(64),
      downloads: 1,
      updated_at: new Date().toISOString(),
      content_type: 'application/zip',
    }))
    await page.route('**/api/**', async (route) => {
      const url = new URL(route.request().url())
      let body = {}
      if (url.pathname === '/api/admin/auth/me') body = { authenticated: false }
      else if (url.pathname.startsWith('/api/public/registries/'))
        body = {
          id: 'test',
          name: `${kind} mirror`,
          slug: 'test',
          type: kind,
          base_path: '/r/test',
          mode: 'proxy',
          visibility: 'public',
          capabilities: {},
        }
      else if (url.pathname.endsWith('/api/artifacts')) {
        requests.push(url.searchParams.get('category'))
        // Keep the old rows visible while a filter request is in flight.
        await new Promise((resolve) => setTimeout(resolve, 150))
        const filtered = items.filter(
          (item) =>
            (!url.searchParams.get('category') ||
              item.category === url.searchParams.get('category')) &&
            (!url.searchParams.get('q') ||
              item.path.includes(url.searchParams.get('q'))),
        )
        body = {
          artifacts: filtered,
          total: filtered.length,
          page: 1,
          limit: 20,
        }
      } else if (url.pathname.endsWith('/api/registry'))
        body = { versions: [], channels: [], download_storage: [] }
      else if (url.pathname.endsWith('/api/modules'))
        body = { modules: [], total: 0 }
      else if (url.pathname.endsWith('/api/projects'))
        body = { projects: [], total: 0 }
      else if (url.pathname.endsWith('/api/packages'))
        body = { packages: [], total: 0 }
      await route.fulfill({ json: body })
    })
    const assertSearch = async () => {
      const group = page.locator('[data-slot="input-group"]:visible').first()
      await group.waitFor()
      const input = group.locator('input')
      await input.fill('flutter')
      assert.equal(
        await input.inputValue(),
        'flutter',
        'v-model must work through the generated group input',
      )
      const inputBox = await input.boundingBox()
      const iconBox = await group.locator('svg').boundingBox()
      const inset = await input.evaluate((el) =>
        parseFloat(getComputedStyle(el).paddingLeft),
      )
      assert.ok(
        iconBox.x + iconBox.width <= inputBox.x + inset,
        'search icon overlaps the text area',
      )
      await input.fill('')
    }
    const assertArtifacts = async (expected) => {
      const rows = page.locator('tbody tr')
      // A matching cell may still belong to the previous, unfiltered table.
      // Wait for both the final row count and each expected artifact path.
      await expect(rows).toHaveCount(expected.length)
      for (const [index, item] of expected.entries()) {
        await expect(rows.nth(index).getByRole('cell').first()).toContainText(
          item.path,
        )
      }
    }
    await page.goto(`${base}/explore/test`)
    await assertSearch()
    await assertArtifacts(items)
    for (const [label, category] of categories) {
      await page.getByRole('button', { name: label, exact: true }).click()
      await assertArtifacts(items.filter((item) => item.category === category))
      assert.equal(requests.at(-1), category)
    }
    await page
      .getByRole('button', { name: 'All Cached Objects', exact: true })
      .click()
    await assertArtifacts(items)
    await page.getByRole('tab', { name: 'Flutter SDK Versions' }).click()
    await assertSearch()
    for (kind of ['goproxy', 'pypi', 'npm', 'pub']) {
      await page.goto(`${base}/explore/test`)
      await assertSearch()
    }
    assert.deepEqual(errors, [], 'browser runtime errors')
    console.log(
      `PASS: category filters, tab switching and search input layout at ${viewport.width}px`,
    )
    await page.close()
  }
} finally {
  await browser.close()
  server.close()
}
