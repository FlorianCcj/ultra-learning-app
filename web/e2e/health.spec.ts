import { expect, test } from '@playwright/test';

test('the page reaches the API and its database', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('Le service fonctionne.')).toBeVisible();
});
