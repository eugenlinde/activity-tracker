import { expect, test } from '@playwright/test'

test('a visitor opens the demo, sees the dashboard and the workouts', async ({ page }) => {
  await page.goto('/demo')
  await expect(page.getByText(/^Demo — /)).toBeVisible()
  await expect(page.getByText(/\d+,\d\s*kg/).first()).toBeVisible()

  await page.getByText('Trennid', { exact: true }).first().click()
  await expect(page).toHaveURL(/\/demo\/activities$/)
  await expect(page.getByText(/^\d+ trenni$/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Uus trenn' })).toBeVisible()
})

test('the weight card shows the date of the latest weigh-in', async ({ page }) => {
  await page.goto('/demo')
  await expect(page.getByText(/\d+,\d\s*kg/).first()).toBeVisible()

  const panel = page.locator('section.panel').filter({ has: page.getByRole('heading', { name: 'Kaal', exact: true }) })
  const date = panel.locator('.stat-row .stat-date')
  await expect(date).toHaveCount(1)
  await expect(date).toBeVisible()
  await expect(date).toHaveText(/^\d{1,2}\.? \S+$/)
})

test('the tab title follows the page and the language', async ({ page }) => {
  await page.goto('/demo')
  await expect(page).toHaveTitle('Töölaud · tracker')

  await page.getByText('Trennid', { exact: true }).first().click()
  await expect(page).toHaveTitle('Trennid · tracker')

  await page.getByText('EN', { exact: true }).click()
  await expect(page).toHaveTitle('Workouts · tracker')
})

test('the owner pages send a visitor to the login page', async ({ page }) => {
  await page.goto('/activities')
  await expect(page).toHaveURL(/\/login/)
  await expect(page).toHaveTitle('tracker')
})
