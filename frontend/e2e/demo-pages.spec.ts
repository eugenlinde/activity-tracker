import { expect, test, type Page } from '@playwright/test'

type ApiCall = { method: string; path: string; status: number }

test('every demo page loads its data without a failed API call', async ({ page }) => {
  const apiCalls: ApiCall[] = []
  const consoleErrors: string[] = []
  const pageErrors: string[] = []
  let seenCalls = 0

  page.on('response', (response) => {
    const path = new URL(response.url()).pathname
    if (path.startsWith('/api/')) {
      apiCalls.push({ method: response.request().method(), path, status: response.status() })
    }
  })
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text())
  })
  page.on('pageerror', (error) => {
    pageErrors.push(String(error))
  })

  async function expectHealthy(current: Page, pageName: string) {
    await current.waitForLoadState('networkidle')
    const failed = apiCalls
      .filter((call) => call.status >= 400)
      .map((call) => `${call.method} ${call.path} ${call.status}`)
    expect(failed, `${pageName}: failed API calls`).toEqual([])
    expect(apiCalls.length, `${pageName}: no API response arrived in this step`).toBeGreaterThan(
      seenCalls,
    )
    seenCalls = apiCalls.length
    expect(consoleErrors, `${pageName}: console errors`).toEqual([])
    expect(pageErrors, `${pageName}: uncaught page errors`).toEqual([])
    await expect(current.locator('.ant-alert-error'), `${pageName}: error message shown`).toHaveCount(0)
    await expect(current.getByText('Trenni ei leitud'), `${pageName}: workout not found`).toHaveCount(0)
    await expect(
      current.getByText('Demo ei ole praegu saadaval.'),
      `${pageName}: demo unavailable`,
    ).toHaveCount(0)
  }

  await test.step('dashboard', async () => {
    await page.goto('/demo')
    await expect(page.getByText(/^Demo — /)).toBeVisible()
    await expect(page.getByText(/\d+,\d\s*kg/).first()).toBeVisible()
    await expect(page.getByText(/\d+,\d\s*%/).first()).toBeVisible()
    await expect(page.locator('rect.chart-bar').first()).toBeAttached()
    await expect(page.getByText('Laadin…')).toHaveCount(0)
    await expectHealthy(page, 'dashboard')
  })

  await test.step('workouts', async () => {
    await page.getByText('Trennid', { exact: true }).first().click()
    await expect(page).toHaveURL(/\/demo\/activities$/)
    await expect(page.getByText(/^[1-9]\d* trenni$/)).toBeVisible()
    const row = page.locator('a.workout-toggle').first()
    await expect(row).toBeVisible()
    await expect(row.locator('.workout-summary')).not.toBeEmpty()
    await expect(page.getByText('Trenne veel pole.')).toHaveCount(0)
    await expectHealthy(page, 'workouts')
  })

  await test.step('one workout', async () => {
    const mediaResponse = page.waitForResponse(
      (response) =>
        response.request().method() === 'GET' &&
        /^\/api\/activities\/\d+\/media$/.test(new URL(response.url()).pathname),
    )
    await page.locator('a.workout-toggle').first().click()
    await expect(page).toHaveURL(/\/demo\/activities\/\d+$/)
    expect((await mediaResponse).status()).toBe(200)
    await expect(page.locator('h1', { hasText: 'Trenn' }).first()).toBeVisible()
    const card = page.locator('article.exercise-card').first()
    await expect(card).toBeVisible()
    await expect(card.locator('strong').first()).not.toBeEmpty()
    await expectHealthy(page, 'one workout')
  })

  await test.step('diet', async () => {
    await page.getByText('Toitumine', { exact: true }).first().click()
    await expect(page).toHaveURL(/\/demo\/diet$/)
    await expect(page.locator('h1', { hasText: 'Toitumine' })).toBeVisible()
    const counters = page.locator('.diet-counter-value')
    await expect(counters).toHaveCount(5)
    for (const counter of await counters.all()) {
      await expect(counter).toHaveText(/^\d+$/)
    }
    await expectHealthy(page, 'diet')
    await page.getByRole('button', { name: 'Eelmine kuu' }).click()
    await expect(page.locator('.diet-mark').first()).toBeVisible()
    await expectHealthy(page, 'diet previous month')
  })

  await test.step('aerobic', async () => {
    await page.getByText('Aeroobne', { exact: true }).first().click()
    await expect(page).toHaveURL(/\/demo\/aerobic$/)
    const row = page.locator('article.aerobic-row').first()
    await expect(row).toBeVisible()
    await expect(row.locator('.aerobic-minutes')).toHaveText(/^\d+$/)
    await expect(page.getByText('Aeroobset trenni pole veel kirjas.')).toHaveCount(0)
    await expectHealthy(page, 'aerobic')
  })
})
