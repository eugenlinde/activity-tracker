import { expect, test } from '@playwright/test'
import { signIn } from './signIn'

test('the test account signs in, logs a weight and sees it on the dashboard', async ({ page }) => {
  await signIn(page)

  const card = page.locator('section.panel', { has: page.getByRole('heading', { name: /^(Kaal|Weight)$/ }) })
  await card.getByRole('button', { name: /Lisa|Add/ }).click()
  await page.locator('.ant-modal input[type="number"]').fill('81.4')
  await page.locator('.ant-modal button[type="submit"]').click()

  await expect(card.locator('.stat')).toHaveText(/81[.,]4/)
})
