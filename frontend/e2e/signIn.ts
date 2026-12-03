import { readFileSync } from 'node:fs'
import { expect, type Page } from '@playwright/test'

export const TEST_EMAIL = 'e2e@e2e.invalid'

export async function signIn(page: Page) {
  const password = readFileSync(new URL('../../build/e2e-password', import.meta.url), 'utf8')
  await page.goto('/login')
  await page.locator('input[type="email"]').fill(TEST_EMAIL)
  await page.locator('input[type="password"]').fill(password)
  await page.locator('button[type="submit"]').click()
  await expect(page).not.toHaveURL(/\/login/)
}
