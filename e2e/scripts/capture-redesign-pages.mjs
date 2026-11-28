#!/usr/bin/env node
import { chromium } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import path from 'node:path';

const baseURL = (process.argv[2] ?? 'http://127.0.0.1:7332').replace(/\/$/, '');
const outDir = process.argv[3] ?? '/opt/cursor/artifacts';
const prefix = process.argv[4] ?? 'before';

const pages = [
	{ key: 'order_tracker', path: '/cchoice/orders/track' },
	{
		key: 'payment_cancel',
		path: '/cchoice/payments/cancel?payment_ref=E2E-DEMO-0001',
	},
	{ key: 'forgot_password', path: '/cchoice/auth/forgot-password?type=customer' },
	{ key: 'customer_login', path: '/cchoice/customer' },
	{ key: 'terms', path: '/cchoice/terms' },
];

const viewports = [
	{ tag: 'desktop', width: 1280, height: 800 },
	{ tag: 'mobile', width: 390, height: 844 },
];

await mkdir(outDir, { recursive: true });

const browser = await chromium.launch();
for (const pageDef of pages) {
	for (const vp of viewports) {
		const context = await browser.newContext({
			viewport: { width: vp.width, height: vp.height },
		});
		const page = await context.newPage();
		await page.goto(`${baseURL}${pageDef.path}`, { waitUntil: 'networkidle' });
		await page.waitForTimeout(500);
		const file = path.join(outDir, `${prefix}_${vp.tag}_${pageDef.key}.png`);
		await page.screenshot({ path: file, fullPage: true });
		await context.close();
		console.log('wrote', file);
	}
}
await browser.close();