#!/usr/bin/env node
import { chromium } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import path from 'node:path';

const baseURL = (process.argv[2] ?? 'http://127.0.0.1:7332').replace(/\/$/, '');
const outDir = process.argv[3] ?? '/opt/cursor/artifacts';
const prefix = process.argv[4] ?? 'after';

const viewports = [
	{ tag: 'desktop', width: 1280, height: 800 },
	{ tag: 'mobile', width: 390, height: 844 },
];

const staticPages = [
	{ key: 'category', path: '/cchoice/categories/blowers' },
	{ key: 'product', path: '/cchoice/product/bosch-blowers-gbl-650w' },
	{ key: 'search', path: '/cchoice/search?q=GBL' },
	{ key: 'home_top', path: '/cchoice/' },
];

await mkdir(outDir, { recursive: true });

const browser = await chromium.launch();

async function shot(pageDef, vp, extra) {
	const context = await browser.newContext({
		viewport: { width: vp.width, height: vp.height },
	});
	const page = await context.newPage();
	await page.goto(`${baseURL}${pageDef.path}`, { waitUntil: 'networkidle' });
	await page.waitForTimeout(800);
	await page.addStyleTag({
		content: '[class*="bg-red-600"] { display: none !important; }',
	});
	if (extra) {
		await extra(page);
	}
	const suffix = extra ? '_drawer' : '';
	const file = path.join(outDir, `${prefix}_${vp.tag}_${pageDef.key}${suffix}.png`);
	if (pageDef.key === 'home_top' && !extra) {
		await page.evaluate(() => window.scrollTo(0, 0));
		await page.screenshot({ path: file, fullPage: false });
		const footFile = path.join(
			outDir,
			`${prefix}_${vp.tag}_home_footer.png`,
		);
		await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
		await page.waitForTimeout(300);
		await page.screenshot({ path: footFile, fullPage: false });
		console.log('wrote', footFile);
	} else {
		await page.screenshot({ path: file, fullPage: true });
	}
	await context.close();
	console.log('wrote', file);
}

for (const vp of viewports) {
	for (const pageDef of staticPages) {
		await shot(pageDef, vp);
	}
	if (vp.tag === 'mobile') {
		await shot(
			{ key: 'header', path: '/cchoice/' },
			vp,
			async (page) => {
				const banner = page.locator('#sale-banner');
				if (await banner.isVisible().catch(() => false)) {
					await page.getByRole('button', { name: 'Close banner' }).click();
				}
				await page.locator('#btn-hamburger').click();
				await page.locator('#mobile-sidebar').waitFor({ state: 'visible' });
			},
		);
	} else {
		const context = await browser.newContext({
			viewport: { width: vp.width, height: vp.height },
		});
		const page = await context.newPage();
		await page.goto(`${baseURL}/cchoice/`, { waitUntil: 'networkidle' });
		await page.waitForTimeout(500);
		await page.addStyleTag({
			content: '[class*="bg-red-600"] { display: none !important; }',
		});
		await page.evaluate(() => window.scrollTo(0, 0));
		const file = path.join(outDir, `${prefix}_desktop_header.png`);
		await page.screenshot({ path: file, fullPage: false });
		await context.close();
		console.log('wrote', file);
	}
}

await browser.close();