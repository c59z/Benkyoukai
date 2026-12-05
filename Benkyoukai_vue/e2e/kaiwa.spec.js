import { test, expect } from '@playwright/test';

test('browse lessons and open a playable audio track', async ({ page }) => {
  await page.goto('/speak');
  const lesson = page.locator('a[href="/speak/playlist/1"]').last();
  await expect(lesson).toBeVisible();
  await lesson.click();
  await expect(page).toHaveURL(/\/speak\/playlist\/1$/);
  await page.getByRole('rowheader', { name: 'Unit1', exact: true }).click();
  await expect(page).toHaveURL(/\/speak\/playlist\/1\/Unit1$/);
  const track = page.locator('#PlayList tr').filter({ has: page.locator('.bi-file-music') }).first();
  await expect(track).toBeVisible();
  await track.click();
  await expect(page.locator('#player-div')).toBeVisible();
  await expect(page.locator('audio source')).toHaveAttribute('src', /\/audio\/1\/Unit1\/.+\.mp3$/i);
  const source = await page.locator('audio source').getAttribute('src');
  const range = await page.request.get(source, { headers: { Range: 'bytes=0-31' } });
  expect(range.status()).toBe(206);
  expect((await range.body()).length).toBe(32);
});
