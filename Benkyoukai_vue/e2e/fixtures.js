import { test as base, expect } from '@playwright/test';
import { randomBytes } from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../../', import.meta.url));

export const test = base.extend({
  account: async ({}, use) => {
    const username = 'e2e' + randomBytes(8).toString('hex');
    const password = randomBytes(8).toString('hex');
    try {
      await use({ username, password });
    } finally {
      // Only remove rows belonging to this test's unique generated username.
      // The application has no account deletion endpoint.
      const sql = [
        `SET @uid=(SELECT id FROM sys_user WHERE username='${username}');`,
        'SELECT @uid;',
        'DELETE FROM notificationarticle WHERE user_id=@uid OR target_user_id=@uid;',
        'DELETE FROM commentlike WHERE user_id=@uid;',
        'DELETE FROM articlelike WHERE user_id=@uid;',
        'DELETE FROM userfavorite WHERE user_id=@uid;',
        'DELETE FROM comment WHERE user_id=@uid;',
        'DELETE FROM article WHERE create_by=@uid;',
        'DELETE FROM sys_user_role WHERE user_id=@uid;',
        'DELETE FROM sys_user WHERE id=@uid;',
      ].join('\n');
      const id = execFileSync('docker', ['compose', 'exec', '-T', 'mysql', 'sh', '-c',
        'export MYSQL_PWD="$MYSQL_PASSWORD"; exec mysql -N -B -u "$MYSQL_USER" "$MYSQL_DATABASE"'],
      { cwd: root, input: sql, timeout: 15_000, encoding: 'utf8' }).trim();
      if (/^\d+$/.test(id)) {
        execFileSync('docker', ['compose', 'exec', '-T', 'redis', 'redis-cli', 'DEL', `userid:${id}`],
          { cwd: root, timeout: 10_000 });
      }
    }
  },
});

export { expect };

export async function register(page, account) {
  await page.goto('/register');
  await page.locator('#username').fill(account.username);
  const passwords = page.locator('.register-card input[type=password]');
  await passwords.nth(0).fill(account.password);
  await passwords.nth(1).fill(account.password);
  await page.getByRole('button', { name: 'Register', exact: true }).click();
  await expect(page).toHaveURL(/\/login$/);
}

export async function login(page, account) {
  await page.goto('/login');
  await page.locator('#username').fill(account.username);
  await page.locator('#password').fill(account.password);
  await page.getByRole('button', { name: 'Log In', exact: true }).click();
  await expect(page).toHaveURL(/\/$/);
  await expect.poll(() => page.evaluate(() => Number(localStorage.getItem('userId')) || 0)).toBeGreaterThan(0);
}

export async function logout(page) {
  const id = await page.evaluate(() => localStorage.getItem('userId'));
  await page.goto(`/user/${id}`);
  await page.locator('.btn-logout button').click();
  await expect(page).toHaveURL(/\/$/);
  await expect.poll(() => page.evaluate(() => localStorage.getItem('token'))).toBeNull();
}
