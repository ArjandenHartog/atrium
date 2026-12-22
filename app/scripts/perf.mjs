// Performance check on a seeded heavy account. Prints a table with budgets and exits 1 when one is
// exceeded.
//
//   go run ./cmd/atrium-seed -dir <dir> -size heavy      (in core/, once)
//   ATRIUM_CORE=<core binary> ATRIUM_OUT=out node scripts/perf.mjs <dir>
//
// The data folder is copied first, so the seeded one stays clean. Set PERF_KEEP=1 to skip the copy.
// Chromium hides a window that other windows cover, and a hidden page gets no frames; the flags
// below switch that off so the numbers measure Atrium and not the desktop around it.
import { execFileSync, spawn } from 'node:child_process'
import { cpSync, mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { launch } from './drive.mjs'

const source = process.argv[2]
if (!source) {
  console.error('usage: node scripts/perf.mjs <seeded data dir>')
  process.exit(2)
}
const core = process.env.ATRIUM_CORE
const port = Number(process.env.PERF_PORT ?? 9347)
const work = process.env.PERF_KEEP ? source : mkdtempSync(join(tmpdir(), 'atrium-perf-'))
if (!process.env.PERF_KEEP) cpSync(source, work, { recursive: true })

const rows = []
const check = (name, value, budget, unit = 'ms') => {
  rows.push({ name, value, budget, unit })
}

function startCore() {
  return new Promise((resolve, reject) => {
    const t0 = performance.now()
    const child = spawn(core, ['--data-dir', work], { stdio: ['pipe', 'pipe', 'ignore'] })
    child.on('error', reject)
    child.stdout.on('data', (d) => {
      const m = String(d).match(/\{.*\}/)
      if (m) resolve({ child, ready: performance.now() - t0, ...JSON.parse(m[0]) })
    })
  })
}

// Private memory of the app: the Electron main process, its renderers and the core it started.
function processMemory(pid) {
  const script = `
    $all = Get-CimInstance Win32_Process
    $ids = @(${pid}); $queue = @(${pid})
    while ($queue.Count) { $id = $queue[0]; $queue = @($queue | Select-Object -Skip 1)
      foreach ($k in ($all | Where-Object { $_.ParentProcessId -eq $id })) { $ids += $k.ProcessId; $queue += $k.ProcessId } }
    $core = 0; $other = 0
    foreach ($id in $ids) { $p = Get-Process -Id $id -ErrorAction SilentlyContinue; if ($p) {
      if ($p.ProcessName -like 'atriumd*') { $core += $p.PrivateMemorySize64 } else { $other += $p.PrivateMemorySize64 } } }
    '{"core":' + [math]::Round($core/1MB) + ',"app":' + [math]::Round($other/1MB) + '}'`
  return JSON.parse(
    execFileSync('powershell', ['-NoProfile', '-Command', script]).toString().trim(),
  )
}

const median = (xs) => [...xs].sort((a, b) => a - b)[Math.floor(xs.length / 2)]

// 1. Core API ready and search, measured on a core of their own (no window involved).
if (!core) {
  console.error('set ATRIUM_CORE to the core binary to test')
  process.exit(2)
}
const readies = []
for (let i = 0; i < 3; i++) {
  const c = await startCore()
  readies.push(c.ready)
  c.child.kill()
  await new Promise((r) => setTimeout(r, 400))
}
check('core API ready (median of 3)', Math.round(median(readies)), 300)

const c = await startCore()
await new Promise((r) => setTimeout(r, 15000)) // lets the background index build finish
const search = async (q) => {
  const t = performance.now()
  await (
    await fetch(`http://127.0.0.1:${c.port}/v1/search?limit=30&q=${encodeURIComponent(q)}`, {
      headers: { Authorization: `Bearer ${c.token}` },
    })
  ).json()
  return performance.now() - t
}
const queries = ['meeting', 'coffee', 'from:me', 'has:photo', 'meeting from:sanne']
const times = []
for (const q of queries) {
  await search(q)
  times.push(Math.min(await search(q), await search(q)))
}
check('search in the core, worst of 5 queries', Math.round(Math.max(...times)), 50)
check('search in the core, one letter ("a")', Math.round(await search('a')), 150)
c.child.kill()
await new Promise((r) => setTimeout(r, 500))

// 2. The app.
const p = await launch({
  port,
  demo: false,
  args: [
    '--disable-features=CalculateNativeWinOcclusion',
    '--disable-backgrounding-occluded-windows',
    '--disable-renderer-backgrounding',
    '--js-flags=--expose-gc',
  ],
  env: { ATRIUM_CORE_ARGS: `--data-dir ${work}` },
})
try {
  await p.size(1440, 900)
  const t0 = Date.now()
  await p.waitFor(`document.querySelector('.inbox-list .row-name')`, 60000)
  check('window: first chat list (cold)', Date.now() - t0, 1200)
  await p.sleep(2500)

  const r = await p.evaluate(`(async () => {
    const frame = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
    const out = {}
    // Open a chat: click to the first painted message.
    const opens = []
    for (let i = 1; i <= 8; i++) {
      const row = document.querySelectorAll('.inbox-list .row-wrap')[i]?.querySelector('button, [role=option], a') ?? document.querySelectorAll('.inbox-list .row-wrap')[i]
      if (!row) break
      const before = document.querySelector('.thread')
      const t = performance.now()
      row.click()
      // The chat that was open does not count: wait for the new one.
      while ((document.querySelector('.thread') === before || !document.querySelector('.thread [data-message]')) && performance.now() - t < 3000) await new Promise((r) => setTimeout(r, 0))
      await frame()
      opens.push(performance.now() - t)
      await new Promise((r) => setTimeout(r, 200))
    }
    out.opens = opens
    // Keystrokes in the composer: input event to the next painted frame.
    const box = document.querySelector('.composer textarea')
    const keys = []
    if (box) {
      box.focus()
      const set = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set
      let v = ''
      for (const ch of 'The quick brown fox jumps over the lazy dog') {
        v += ch
        const t = performance.now()
        set.call(box, v)
        box.dispatchEvent(new Event('input', { bubbles: true }))
        await new Promise((r) => requestAnimationFrame(r))
        keys.push(performance.now() - t)
      }
      set.call(box, '')
      box.dispatchEvent(new Event('input', { bubbles: true }))
    }
    out.keys = keys
    // Scrolling: dropped frames while scrolling a scroller for 2 seconds.
    const scroll = async (el, step) => {
      const gaps = []
      let last = performance.now()
      const start = last
      await new Promise((done) => {
        const f = (now) => {
          gaps.push(now - last)
          last = now
          el.scrollTop += step
          if (now - start < 2000) requestAnimationFrame(f)
          else done()
        }
        requestAnimationFrame(f)
      })
      gaps.shift()
      const dropped = gaps.filter((g) => g > 20).length
      return { fps: Math.round((gaps.length / (gaps.reduce((a, b) => a + b, 0) / 1000)) * 10) / 10, dropped, worst: Math.round(Math.max(...gaps)) }
    }
    const scroller = (root) => [...document.querySelectorAll(root + ', ' + root + ' *')].find((e) => e.scrollHeight > e.clientHeight + 500 && getComputedStyle(e).overflowY !== 'visible')
    const inbox = scroller('.inbox-list')
    out.inbox = inbox ? await scroll(inbox, 300) : null
    const thread = scroller('.thread')
    if (thread) thread.scrollTop = thread.scrollHeight
    await frame()
    out.thread = thread ? await scroll(thread, -250) : null
    // Memory.
    out.heapMB = Math.round(performance.memory.usedJSHeapSize / 1048576)
    return out
  })()`)
  if (r.opens.length) check('open chat to painted (median)', Math.round(median(r.opens)), 80)
  if (r.keys.length) check('keystroke to painted frame (median)', Math.round(median(r.keys)), 16)
  else console.log('note: no composer found, keystroke not measured')
  if (r.inbox) check('inbox scroll fps', r.inbox.fps, 55, 'fps')
  if (r.thread) check('thread scroll fps', r.thread.fps, 55, 'fps')
  check('renderer JS heap', r.heapMB, 200, 'MB')
  console.log('scroll detail', JSON.stringify({ inbox: r.inbox, thread: r.thread }))

  // Memory at rest, then 300 chats opened one after the other: what is left must not keep growing.
  const heap = () =>
    p.evaluate(`(async () => {
      window.gc?.()
      await new Promise((r) => setTimeout(r, 200))
      window.gc?.()
      return { mb: Math.round(performance.memory.usedJSHeapSize / 1048576), nodes: document.querySelectorAll('*').length }
    })()`)
  const rest = processMemory(p.pid)
  const before = await heap()
  check('process memory at rest, app (all Electron processes)', rest.app, 700, 'MB')
  check('process memory at rest, core', rest.core, 250, 'MB')
  const marks = []
  for (let i = 0; i < 300; i += 1) {
    await p.evaluate(`(async () => {
      const sc = [...document.querySelectorAll('.inbox-list, .inbox-list *')].find((e) => e.scrollHeight > e.clientHeight + 500)
      if (sc) sc.scrollTop = ${i} * 64
      await new Promise((r) => setTimeout(r, 0))
      const rows = document.querySelectorAll('.inbox-list .row-wrap')
      rows[Math.min(2, rows.length - 1)]?.click()
      const t = performance.now()
      while (!document.querySelector('.thread [data-message]') && performance.now() - t < 1500) await new Promise((r) => setTimeout(r, 0))
    })()`)
    if ((i + 1) % 100 === 0) marks.push({ chats: i + 1, ...(await heap()) })
  }
  const after = processMemory(p.pid)
  console.log('JS heap after 0, 100, 200, 300 chats:', JSON.stringify([before, ...marks]))
  check('JS heap growth, chats 100 to 300', marks[2].mb - marks[0].mb, 25, 'MB')
  check('DOM nodes after 300 chats', marks[2].nodes, 5000, 'nodes')
  check('process memory after 300 chats, app', after.app, 900, 'MB')
  check('process memory after 300 chats, core', after.core, 300, 'MB')
  await p.close().catch(() => {})

  // 500 incoming messages in 10 s, through the demo core's developer-only burst (the same account,
  // copied): frames must keep coming and the newest message must show up.
  const q = await launch({
    port,
    demo: true,
    args: ['--disable-features=CalculateNativeWinOcclusion', '--disable-renderer-backgrounding'],
    env: { ATRIUM_DEMO_BURST: '500:10:6', ATRIUM_DEMO_COPY: work },
  })
  try {
    await q.size(1440, 900)
    await q.waitFor(`document.querySelector('.inbox-list .row-name')`, 60000)
    await q.evaluate(`window.__g = []; window.__lt = 0
      new PerformanceObserver((l) => l.getEntries().forEach((e) => (window.__lt = Math.max(window.__lt, e.duration)))).observe({ entryTypes: ['longtask'] })
      ;(function () { let last = performance.now(); function f(n) { window.__g.push(n - last); last = n; requestAnimationFrame(f) } requestAnimationFrame(f) })()`)
    await q.sleep(18000)
    const b = await q.evaluate(`(() => {
      const g = window.__g.slice(100).sort((a, b) => a - b)
      const text = [...document.querySelectorAll('.row-wrap')].map((e) => e.textContent).join(' ')
      return { p95: Math.round(g[Math.floor(g.length * 0.95)]), worst: Math.round(g[g.length - 1]), longtask: Math.round(window.__lt), shown: /burst 500/.test(text) }
    })()`)
    check('500 messages in 10 s: worst frame', b.worst, 50)
    check('500 messages in 10 s: longest task', b.longtask, 50)
    if (!b.shown) check('500 messages in 10 s: newest message shown', 0, 1, 'of 1')
    console.log('burst detail', JSON.stringify(b))
  } finally {
    await q.close().catch(() => {})
  }
} finally {
  await p.close().catch(() => {})
  if (!process.env.PERF_KEEP) rmSync(work, { recursive: true, force: true })
}

// Higher is better for fps only.
let failed = 0
console.log('\n' + 'check'.padEnd(44) + 'value'.padStart(9) + 'budget'.padStart(9) + '  result')
for (const row of rows) {
  const ok = row.unit === 'fps' ? row.value >= row.budget : row.value <= row.budget
  if (!ok) failed++
  console.log(
    row.name.padEnd(44) +
      `${row.value} ${row.unit}`.padStart(9 + 3) +
      `${row.unit === 'fps' ? '>= ' : '<= '}${row.budget}`.padStart(9) +
      (ok ? '  ok' : '  OVER BUDGET'),
  )
}
process.exit(failed ? 1 : 0)
