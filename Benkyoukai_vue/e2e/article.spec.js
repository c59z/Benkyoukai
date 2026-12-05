import { test, expect, register, login, logout } from './fixtures.js';

test('publish an article and interact with it through the detail page', async ({ page, account }) => {
  await register(page, account);
  await login(page, account);
  const title = `E2E ${account.username}`;
  await page.goto('/write');
  await page.locator('input#titleInput').nth(0).fill(title);
  await page.locator('input#titleInput').nth(1).fill('e2e');
  await page.locator('#summaryInput').fill('Browser end-to-end test');
  await page.locator('.my-editor textarea').first().fill('# E2E article content');
  const [posted] = await Promise.all([
    page.waitForResponse(r => r.url().endsWith('/api/article/postArticle')),
    page.locator('.option-div .btn-success').click(),
  ]);
  expect((await posted.json()).code).toBe(200);
  await expect(page).toHaveURL(/\/$/);
  const article = page.getByRole('link', { name: title, exact: true }).first();
  await expect(article).toBeVisible();
  await article.click();
  await expect(page.locator('#article-detail h1').first()).toHaveText(title);
  await expect(page.locator('.main-body')).toContainText('E2E article content');

  const like = page.locator('.option-btn').filter({ has: page.locator('svg.bi-hand-thumbs-up') });
  await like.click();
  await expect(page.locator('.option-btn svg.bi-hand-thumbs-up-fill')).toBeVisible();
  await page.locator('.option-btn').filter({ has: page.locator('svg.bi-star') }).click();
  await expect(page.locator('.option-btn svg.bi-star-fill')).toBeVisible();
  await page.locator('#Comments textarea').fill('E2E comment');
  const [commented] = await Promise.all([
    page.waitForResponse(r => r.url().includes('/api/article/addComment')),
    page.locator('#Comments .post-btn').click(),
  ]);
  expect((await commented.json()).code).toBe(200);
  await expect(page.getByText('E2E comment', { exact: true })).toBeVisible();
  await logout(page);
});
