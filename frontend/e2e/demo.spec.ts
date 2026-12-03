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

test('the owner pages send a visitor to the login page', async ({ page }) => {
  await page.goto('/activities')
  await expect(page).toHaveURL(/\/login/)
})
