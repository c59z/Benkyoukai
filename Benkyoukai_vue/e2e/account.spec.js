import { test, expect, register, login, logout } from './fixtures.js';
import { randomBytes } from 'node:crypto';

test('register, sign in, update profile, change password and sign out', async ({ page, account }) => {
  await register(page, account);
  await login(page, account);
  const id = await page.evaluate(() => localStorage.getItem('userId'));
  await page.goto(`/user/${id}`);
  await page.locator('button[data-bs-target="#changeUserInfo"]').click();
  const profile = page.locator('#changeUserInfo');
  await expect(profile).toBeVisible();
  const nickname = `E2E-${account.username}`;
  await profile.locator('.baseInfoUpdateDiv input').nth(1).fill(nickname);
  await profile.locator('.baseInfoUpdateDiv input').nth(2).fill('qa@example.test');
  const [updated] = await Promise.all([
    page.waitForResponse(r => r.url().endsWith('/api/account/update') && r.request().method() === 'PUT'),
    profile.locator('.modal-footer .btn-primary').click(),
  ]);
  expect((await updated.json()).code).toBe(200);
  await page.reload({ waitUntil: 'domcontentloaded' });
  await expect(page.getByText(nickname, { exact: true })).toBeVisible();

  const oldToken = await page.evaluate(() => localStorage.getItem('token'));
  await page.locator('button[data-bs-target="#changePwd"]').click();
  const passwordDialog = page.locator('#changePwd');
  const newPassword = randomBytes(8).toString('hex');
  await passwordDialog.locator('#passwordOld').fill(account.password);
  await passwordDialog.locator('#passwordNew').fill(newPassword);
  await passwordDialog.locator('#passwordCheck').fill(newPassword);
  const [changed] = await Promise.all([
    page.waitForResponse(r => r.url().endsWith('/api/account/changePwd')),
    passwordDialog.locator('.modal-footer .btn-primary').click(),
  ]);
  expect((await changed.json()).code).toBe(200);
  await expect(page).toHaveURL(/\/login$/);
  const revoked = await page.request.get('/api/account/getUserInfo', { headers: { token: oldToken } });
  expect((await revoked.json()).code).toBe(401);
  await login(page, { ...account, password: newPassword });
  await logout(page);
});
