import { chromium } from '@playwright/test';

const base = process.env.E2E_BASE_URL ?? 'http://localhost:7344/cchoice';
const out = '/opt/cursor/artifacts/leave-grant-form-date-only-desktop.png';

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
await page.goto(`${base}/admin`);
await page.locator('#email').fill('e2e-superuser@cchoice.test');
await page.locator('#password').fill('Password123');
await Promise.all([
	page.waitForURL(/\/admin\//),
	page.getByRole('button', { name: 'Log In' }).click(),
]);
await page.goto(`${base}/admin/time-off`);
await page.getByRole('heading', { name: 'Grant Leave Credits (hours)' }).waitFor();
await page.locator('#grant-staff_id').selectOption({ label: 'Test E2E Staff' });
await page.locator('#grant-valid-from-date').waitFor();
if (await page.locator('#grant-valid-from-time').count()) {
	throw new Error('grant form still has time inputs');
}
await page.screenshot({ path: out, fullPage: false });
await browser.close();
console.log(out);