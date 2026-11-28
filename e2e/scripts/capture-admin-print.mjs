#!/usr/bin/env node
import { chromium } from '@playwright/test';
import { createHash } from 'node:crypto';
import { mkdir, readFile } from 'node:fs/promises';
import path from 'node:path';

const baseURL = (process.argv[2] ?? 'http://127.0.0.1:7332/cchoice').replace(/\/$/, '');
const routesFile = process.argv[3] ?? path.join(process.cwd(), 'fixtures/admin-print-routes.json');
const outDir = process.argv[4] ?? '/opt/cursor/artifacts';
const prefix = process.argv[5] ?? 'after';
const adminEmail = process.env.E2E_ADMIN_EMAIL ?? 'e2e-superuser@cchoice.test';
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? 'Password123';

const adminPrefix = baseURL.endsWith('/cchoice') ? '' : '/cchoice';
const routeMap = JSON.parse(await readFile(routesFile, 'utf8'));

const pages = [
	{ key: 'invoice', path: `${adminPrefix}${routeMap.invoice}` },
	{ key: 'delivery', path: `${adminPrefix}${routeMap.delivery}` },
	{ key: 'collection', path: `${adminPrefix}${routeMap.collection}` },
];

const viewports = [
	{ tag: 'desktop', width: 1280, height: 800, fullPage: true },
	{ tag: 'mobile', width: 390, height: 844, fullPage: false },
];

async function loginAdmin(context) {
	const resp = await context.request.post(`${baseURL}${adminPrefix}/admin/login`, {
		form: {
			email: adminEmail,
			password: adminPassword,
			location_lat: '14.5995',
			location_lng: '120.9842',
		},
	});
	if (!resp.ok()) {
		throw new Error(`admin login HTTP ${resp.status()}`);
	}
}

async function md5(file) {
	const buf = await readFile(file);
	return createHash('md5').update(buf).digest('hex');
}

await mkdir(outDir, { recursive: true });
const browser = await chromium.launch();

for (const vp of viewports) {
	const context = await browser.newContext({
		viewport: { width: vp.width, height: vp.height },
	});
	await loginAdmin(context);

	for (const pageDef of pages) {
		const page = await context.newPage();
		const url = `${baseURL}${pageDef.path}`;
		await page.goto(url, { waitUntil: 'networkidle', timeout: 60000 });
		await page.waitForTimeout(600);
		if (page.url().includes('error=')) {
			throw new Error(`error page for ${pageDef.path}: ${page.url()}`);
		}
		const lineCount = await page.locator('table tbody tr').count();
		if (lineCount < 1) {
			throw new Error(`no table lines on ${pageDef.key} (${lineCount}) url=${page.url()}`);
		}
		const file = path.join(outDir, `${prefix}_${vp.tag}_${pageDef.key}.png`);
		await page.screenshot({ path: file, fullPage: vp.fullPage });
		console.log('wrote', file, await md5(file), 'rows', lineCount);
		await page.close();
	}
	await context.close();
}

const printContext = await browser.newContext({ viewport: { width: 1280, height: 800 } });
await loginAdmin(printContext);

for (const pageDef of pages) {
	const page = await printContext.newPage();
	await page.emulateMedia({ media: 'print' });
	const url = `${baseURL}${pageDef.path}`;
	await page.goto(url, { waitUntil: 'networkidle', timeout: 60000 });
	await page.waitForTimeout(400);
	const file = path.join(outDir, `${prefix}_print_${pageDef.key}.png`);
	await page.screenshot({ path: file, fullPage: true });
	console.log('wrote', file, await md5(file), 'print');
	const pdfPath = path.join(outDir, `${prefix}_print_${pageDef.key}.pdf`);
	const pdfBuf = await page.pdf({ format: 'A4', printBackground: true });
	await import('node:fs/promises').then((fs) => fs.writeFile(pdfPath, pdfBuf));
	await page.close();
}
await printContext.close();

await browser.close();