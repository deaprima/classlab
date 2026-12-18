// End-to-end smoke test through the real web app, API and database, in four flows:
//   1. A student requests a lab, the lab head approves it, the student checks in with the room's QR link,
//      checks out with a photo from Chromium's fake camera, and finds it in the history.
//   2. A second student checks out of another lab reporting damage; the lab head finds the report, made
//      from the same photo, on the damage board (BR-12).
//   3. The lab head rejects a request with a reason; the student reads it in the notifications (BR-04).
//   4. TU imports an academic schedule that collides with an approved booking; the preview names it, the
//      import cancels it, and the student is told why (BR-23: the academic schedule always wins).
//
// Check-in only opens 15 minutes before the start, so the API runs with DEV_CLOCK_START set to tomorrow
// 08:50 WIB and the browser clock is moved to the same instant; the test then runs at any hour of the day.
// It uses its own database (classlab_e2e) in the dev Postgres container and never touches the dev data.
//
// Needs: `docker compose up -d` (the classlab-postgres container), Go, and the Playwright Chromium.
// Run with `pnpm smoke:e2e`. Screenshots of a failing step go to SMOKE_SHOTS (default: the OS temp dir).
import { spawn, spawnSync } from 'node:child_process'
import { mkdirSync, mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { chromium } from 'playwright'
import { createServer } from 'vite'

const ROOT = resolve(import.meta.dirname, '../..')
const API_PORT = 8091
const WEB_PORT = 5199
const API = `http://localhost:${API_PORT}`
const BASE = `http://localhost:${WEB_PORT}`
const SHOTS = process.env.SMOKE_SHOTS || join(tmpdir(), 'classlab-e2e')

// The dev compose credentials (docker-compose.yml); the test database is created next to the dev one.
const PG_CONTAINER = 'classlab-postgres'
const DB_NAME = 'classlab_e2e'
const DATABASE_URL = `postgres://classlab:classlab_secret@localhost:5432/${DB_NAME}?sslmode=disable`
// Everything the API and the seed need, so the run does not depend on a local .env (CI has none).
const GO_ENV = {
  ...process.env,
  APP_ENV: 'development',
  DATABASE_URL,
  JWT_SECRET: 'e2e-only-secret-that-is-at-least-32-chars',
}

// Seed accounts (api/internal/seed), all with the published dev password.
const PASSWORD = 'classlab-dev-2026'
const ADMIN = '197501012000011001'
const KALAB = '197805202005011003'
const STUDENT = '2021101001'
const STUDENT_B = '2021101002'
const TU = '198203152008012002'

// Tomorrow in WIB, so the slot is always in the future and inside lab hours (07:00 to 21:00).
const DAY = new Date(Date.now() + 7 * 3600_000 + 24 * 3600_000).toISOString().slice(0, 10)
const START = `${DAY}T08:50:00+07:00`
const RUN = Date.now().toString(36)
const PURPOSE = `Praktikum E2E ${RUN}`
const DAMAGE_PURPOSE = `Praktikum rusak ${RUN}`
const DAMAGE_NOTE = `Proyektor tidak menyala ${RUN}`
const REJECT_PURPOSE = `Rapat ditolak ${RUN}`
const REJECT_REASON = `Lab dipakai kalibrasi alat ${RUN}`
const LECTURE = `Kuliah Basis Data ${RUN}`
const DISPLACED_PURPOSE = `Belajar kelompok ${RUN}`
// The rejected and the displaced requests sit later the same day, away from the 09:00 slots of flows 1 and 2.
const at = (hhmm) => `${DAY}T${hhmm}:00+07:00`
// day_of_week in the schedule CSV: 1 = Monday ... 7 = Sunday.
const DAY_OF_WEEK = new Date(`${DAY}T00:00:00Z`).getUTCDay() || 7

function run(cmd, args, opts = {}) {
  const res = spawnSync(cmd, args, { encoding: 'utf8', ...opts })
  if (res.status !== 0) {
    throw new Error(`${cmd} ${args.join(' ')} failed:\n${res.stderr || res.stdout || res.error}`)
  }
  return res.stdout
}

function psql(sql) {
  return run('docker', ['exec', PG_CONTAINER, 'psql', '-U', 'classlab', '-d', DB_NAME, '-tAc', sql]).trim()
}

function prepareDatabase() {
  run('docker', ['exec', PG_CONTAINER, 'psql', '-U', 'classlab', '-c', `DROP DATABASE IF EXISTS ${DB_NAME} WITH (FORCE)`])
  run('docker', ['exec', PG_CONTAINER, 'psql', '-U', 'classlab', '-c', `CREATE DATABASE ${DB_NAME}`])
  run('docker', [
    'run', '--rm', '--network', `container:${PG_CONTAINER}`,
    '-v', `${join(ROOT, 'api/db/migrations')}:/migrations`,
    'migrate/migrate:v4.18.3', '-path=/migrations', '-database', DATABASE_URL, 'up',
  ])
  run('go', ['run', './cmd/seed'], { cwd: join(ROOT, 'api'), env: GO_ENV })
}

async function startApi() {
  const bin = join(mkdtempSync(join(tmpdir(), 'classlab-e2e-')), process.platform === 'win32' ? 'api.exe' : 'api')
  run('go', ['build', '-o', bin, './cmd/server'], { cwd: join(ROOT, 'api') })
  const api = spawn(bin, [], {
    cwd: join(ROOT, 'api'),
    stdio: ['ignore', 'ignore', 'inherit'],
    env: {
      ...GO_ENV,
      PORT: String(API_PORT),
      // The QR link is built from the first origin, so it points at this test's web server.
      CORS_ALLOWED_ORIGINS: BASE,
      UPLOAD_DIR: mkdtempSync(join(tmpdir(), 'classlab-e2e-uploads-')),
      DEV_CLOCK_START: START,
    },
  })
  for (let i = 0; i < 60; i++) {
    if (api.exitCode !== null) throw new Error(`API exited with code ${api.exitCode}`)
    const ok = await fetch(`${API}/health`).then((r) => r.ok, () => false)
    if (ok) return api
    await new Promise((r) => setTimeout(r, 250))
  }
  api.kill()
  throw new Error('API did not become healthy')
}

async function apiCall(method, path, token, body) {
  const res = await fetch(`${API}/api/v1${path}`, {
    method,
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  })
  const json = await res.json().catch(() => null)
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${JSON.stringify(json)}`)
  return json
}

let failed = false

async function step(name, page, fn) {
  process.stdout.write(`- ${name} ... `)
  try {
    await fn()
    console.log('ok')
  } catch (err) {
    console.log('FAIL')
    if (page) {
      mkdirSync(SHOTS, { recursive: true })
      const file = join(SHOTS, `${name.replace(/[^a-z0-9]+/gi, '_')}.png`)
      await page.screenshot({ path: file, fullPage: true }).catch(() => {})
      console.error(`  screenshot: ${file}`)
    }
    failed = true
    throw err
  }
}

function expectEqual(actual, expected, what) {
  if (actual !== expected) throw new Error(`${what} = ${JSON.stringify(actual)}; want ${JSON.stringify(expected)}`)
}

console.log(`Server and browser clock start at ${START}; slot ${DAY} 09:00 – 10:00.\n`)
prepareDatabase()
const api = await startApi()
process.env.API_PROXY_TARGET = API
const server = await createServer({ server: { port: WEB_PORT, strictPort: true }, logLevel: 'error' })
await server.listen()
const browser = await chromium.launch({
  args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'],
})

async function signIn(identifier) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
  await context.grantPermissions(['camera'], { origin: BASE })
  const page = await context.newPage()
  await page.clock.install({ time: new Date(START) })
  await page.goto(`${BASE}/sign-in`)
  await page.getByLabel('NIM / NIP').fill(identifier)
  await page.getByLabel('Password', { exact: true }).fill(PASSWORD)
  await page.getByRole('button', { name: 'Masuk' }).click()
  await page.waitForURL((url) => !url.pathname.startsWith('/sign-in'))
  return page
}

try {
  let room, room2, adminToken, kalabToken, booking, damageBooking
  await step('admin prepares two lab rooms', null, async () => {
    const login = await apiCall('POST', '/auth/login', null, { identifier: ADMIN, password: PASSWORD })
    adminToken = login.access_token
    const lab = (code, name) => apiCall('POST', '/rooms', adminToken, {
      org_unit_id: login.user.org_unit_id, code, name, type: 'LAB', capacity: 30, facilities: [],
    })
    room = await lab('E2E-LAB', 'Lab Uji E2E')
    room2 = await lab('E2E-LAB-2', 'Lab Uji E2E 2')
  })

  // Flow 2 is set up through the API (the approval screen is covered by flow 1) so its 09:00 check-in is
  // still inside the window when its turn comes.
  await step('second student holds an approved slot in the other lab', null, async () => {
    const student = await apiCall('POST', '/auth/login', null, { identifier: STUDENT_B, password: PASSWORD })
    damageBooking = await apiCall('POST', '/bookings', student.access_token, {
      room_id: room2.id, start_at: at('09:00'), end_at: at('10:00'), purpose: DAMAGE_PURPOSE,
    })
    kalabToken = (await apiCall('POST', '/auth/login', null, { identifier: KALAB, password: PASSWORD })).access_token
    await apiCall('POST', `/bookings/${damageBooking.id}/approve`, kalabToken)
  })

  const student = await signIn(STUDENT)
  await step('student requests the lab from the schedule', student, async () => {
    await student.goto(`${BASE}/schedule?group=LAB&room=${room.id}&date=${DAY}`)
    await student.getByRole('button', { name: `Pilih ${DAY} 09:00` }).click()
    await student.getByRole('button', { name: `Pilih ${DAY} 09:30` }).click()
    await student.getByRole('button', { name: 'Ajukan Ruang' }).click()
    const dialog = student.getByRole('dialog')
    await dialog.getByLabel('Nama kegiatan').fill(PURPOSE)
    const created = student.waitForResponse((r) => r.url().endsWith('/api/v1/bookings') && r.request().method() === 'POST')
    await dialog.getByRole('button', { name: 'Kirim Pengajuan' }).click()
    const res = await created
    expectEqual(res.status(), 201, 'create status')
    booking = await res.json()
    expectEqual(booking.status, 'MENUNGGU', 'new lab booking status')
    await dialog.waitFor({ state: 'detached' })
  })

  const kalab = await signIn(KALAB)
  await step('lab head approves the request', kalab, async () => {
    await kalab.goto(`${BASE}/approvals`)
    await kalab.getByText(PURPOSE).first().waitFor()
    await kalab.getByRole('complementary', { name: 'Detail pengajuan' }).getByRole('button', { name: 'Setujui' }).click()
    const approved = kalab.waitForResponse((r) => r.url().endsWith(`/bookings/${booking.id}/approve`))
    await kalab.getByRole('alertdialog').getByRole('button', { name: 'Setujui' }).click()
    expectEqual((await approved).status(), 200, 'approve status')
  })

  await step('student checks in with the room QR link', student, async () => {
    const qr = await apiCall('GET', `/rooms/${room.id}/qr`, adminToken)
    if (!qr.url.startsWith(`${BASE}/check-in?`)) throw new Error(`QR url ${qr.url} does not point at ${BASE}`)
    await student.goto(qr.url)
    await student.getByText('Check-in berhasil').waitFor()
  })

  await step('student checks out with a camera photo', student, async () => {
    await student.getByRole('link', { name: 'Check-out' }).click()
    await student.getByRole('radio', { name: 'Bersih dan kondisi baik' }).click()
    await student.getByRole('button', { name: 'Buka kamera' }).click()
    // Playwright waits for the shutter to be enabled, which happens once the first frame shows.
    await student.getByRole('button', { name: 'Jepret' }).click()
    await student.getByRole('button', { name: 'Gunakan foto' }).click()
    const done = student.waitForResponse((r) => r.url().endsWith(`/bookings/${booking.id}/check-out`))
    await student.getByRole('button', { name: 'Check-out' }).click()
    expectEqual((await done).status(), 200, 'check-out status')
    await student.getByText('Check-out berhasil').waitFor()
  })

  await step('booking shows in the history', student, async () => {
    await student.goto(`${BASE}/history`)
    await student.getByText(PURPOSE).first().waitFor()
  })

  await step('database holds the finished booking with its photo', null, async () => {
    const row = psql(`SELECT status || ',' || (checked_in_at IS NOT NULL) || ',' || (checkout_attachment_id IS NOT NULL)
      FROM bookings WHERE id = '${booking.id}'`)
    expectEqual(row, 'SELESAI,true,true', 'status, checked in, photo')
    const events = psql(`SELECT string_agg(to_status::text, '>' ORDER BY created_at) FROM booking_events WHERE booking_id = '${booking.id}'`)
    expectEqual(events, 'MENUNGGU>DISETUJUI>BERLANGSUNG>SELESAI', 'status history')
  })

  // Flow 2: a check-out that reports damage.
  const studentB = await signIn(STUDENT_B)
  await step('second student checks in to the other lab', studentB, async () => {
    const qr = await apiCall('GET', `/rooms/${room2.id}/qr`, adminToken)
    await studentB.goto(qr.url)
    await studentB.getByText('Check-in berhasil').waitFor()
  })

  await step('second student checks out reporting damage', studentB, async () => {
    await studentB.getByRole('link', { name: 'Check-out' }).click()
    await studentB.getByRole('radio', { name: 'Ada kerusakan' }).click()
    await studentB.getByLabel('Apa yang rusak?').fill(DAMAGE_NOTE)
    await studentB.getByRole('button', { name: 'Buka kamera' }).click()
    await studentB.getByRole('button', { name: 'Jepret' }).click()
    await studentB.getByRole('button', { name: 'Gunakan foto' }).click()
    const done = studentB.waitForResponse((r) => r.url().endsWith(`/bookings/${damageBooking.id}/check-out`))
    await studentB.getByRole('button', { name: 'Check-out' }).click()
    expectEqual((await done).status(), 200, 'check-out status')
    await studentB.getByText('Check-out berhasil').waitFor()
  })

  await step('lab head finds the report on the damage board', kalab, async () => {
    await kalab.goto(`${BASE}/reports`)
    const fresh = kalab.getByRole('region', { name: 'Kolom Baru' })
    await fresh.getByText(DAMAGE_NOTE).waitFor()
    await fresh.getByText('E2E-LAB-2').waitFor()
  })

  await step('database ties the report to the check-out photo', null, async () => {
    const row = psql(`SELECT b.status || ',' || d.status || ',' || (d.description = '${DAMAGE_NOTE}')
      FROM bookings b JOIN damage_reports d ON d.attachment_id = b.checkout_attachment_id
      WHERE b.id = '${damageBooking.id}'`)
    expectEqual(row, 'SELESAI,BARU,true', 'booking status, report status, report text')
  })

  // Flow 3: a rejection with a reason.
  let rejected
  await step('student sends another lab request', null, async () => {
    const login = await apiCall('POST', '/auth/login', null, { identifier: STUDENT, password: PASSWORD })
    rejected = await apiCall('POST', '/bookings', login.access_token, {
      room_id: room.id, start_at: at('13:00'), end_at: at('14:00'), purpose: REJECT_PURPOSE,
    })
    expectEqual(rejected.status, 'MENUNGGU', 'new lab booking status')
  })

  await step('lab head rejects it with a reason', kalab, async () => {
    await kalab.goto(`${BASE}/approvals`)
    await kalab.getByText(REJECT_PURPOSE).first().click()
    await kalab.getByRole('complementary', { name: 'Detail pengajuan' }).getByRole('button', { name: 'Tolak' }).click()
    const dialog = kalab.getByRole('dialog')
    await dialog.getByLabel('Alasan penolakan').fill(REJECT_REASON)
    const done = kalab.waitForResponse((r) => r.url().endsWith(`/bookings/${rejected.id}/reject`))
    await dialog.getByRole('button', { name: 'Tolak' }).click()
    expectEqual((await done).status(), 200, 'reject status')
    await dialog.waitFor({ state: 'detached' })
  })

  await step('student reads the reason in the notifications', student, async () => {
    await student.goto(`${BASE}/notifications`)
    await student.getByText(`Alasan: ${REJECT_REASON}`, { exact: false }).first().waitFor()
    await student.goto(`${BASE}/bookings`)
    await student.getByText(REJECT_PURPOSE).first().waitFor()
  })

  await step('database holds the rejection and its reason', null, async () => {
    const row = psql(`SELECT status || ',' || (decision_reason = '${REJECT_REASON}') FROM bookings WHERE id = '${rejected.id}'`)
    expectEqual(row, 'DITOLAK,true', 'status, reason')
  })

  // Flow 4: an academic schedule import that displaces an approved booking.
  let displaced
  await step('second student holds an approved afternoon slot', null, async () => {
    const login = await apiCall('POST', '/auth/login', null, { identifier: STUDENT_B, password: PASSWORD })
    displaced = await apiCall('POST', '/bookings', login.access_token, {
      room_id: room.id, start_at: at('15:00'), end_at: at('16:00'), purpose: DISPLACED_PURPOSE,
    })
    await apiCall('POST', `/bookings/${displaced.id}/approve`, kalabToken)
  })

  const tu = await signIn(TU)
  await step('TU previews a schedule import that collides with it', tu, async () => {
    await tu.goto(`${BASE}/manage/imports`)
    const csv = [
      'room_code,title,day_of_week,start_time,end_time,semester_start,semester_end',
      `E2E-LAB,${LECTURE},${DAY_OF_WEEK},15:00,16:00,${DAY},${DAY}`,
    ].join('\n')
    await tu.getByRole('region', { name: 'Unggah berkas' }).locator('input[type=file]').setInputFiles({
      name: 'jadwal-e2e.csv', mimeType: 'text/csv', buffer: Buffer.from(csv),
    })
    await tu.getByRole('region', { name: 'Pratinjau impor' }).getByText('Berkas valid').waitFor()
    await tu.getByRole('complementary', { name: 'Ringkasan penerapan' }).getByText(`E2E-LAB · ${LECTURE}`).waitFor()
  })

  await step('TU applies the import and the booking is cancelled', tu, async () => {
    const applied = tu.waitForResponse((r) => r.url().endsWith('/api/v1/imports/schedules') && r.request().method() === 'POST')
    await tu.getByRole('button', { name: 'Terapkan Impor' }).click()
    expectEqual((await applied).status(), 200, 'import apply status')
    await tu.getByRole('region', { name: 'Hasil impor' }).getByText('1 booking dibatalkan', { exact: false }).waitFor()
  })

  await step('second student is told the schedule took the slot', studentB, async () => {
    await studentB.goto(`${BASE}/notifications`)
    await studentB.getByText(`dibatalkan karena jadwal akademik: ${LECTURE}`, { exact: false }).first().waitFor()
  })

  await step('database holds the cancellation and the lecture', null, async () => {
    const booking = psql(`SELECT status FROM bookings WHERE id = '${displaced.id}'`)
    expectEqual(booking, 'DIBATALKAN', 'displaced booking status')
    const lecture = psql(`SELECT count(*) FROM room_schedules WHERE room_id = '${room.id}' AND source = 'AKADEMIK'
      AND title = '${LECTURE}' AND start_at = '${at('15:00')}'`)
    expectEqual(lecture, '1', 'imported lecture rows')
  })
} catch (err) {
  failed = true
  console.error(`\n${err.stack || err}`)
} finally {
  await browser.close()
  await server.close()
  api.kill()
}

if (failed) process.exit(1)
console.log('\nAll four flows work end to end.')
