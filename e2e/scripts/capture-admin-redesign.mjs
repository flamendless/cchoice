#!/usr/bin/env node
import { chromium } from '@playwright/test';
import { createHash } from 'node:crypto';
import { mkdir, readFile } from 'node:fs/promises';
import path from 'node:path';

const baseURL = (process.argv[2] ?? 'http://127.0.0.1:7332/cchoice').replace(/\/$/, '');
const outDir = process.argv[3] ?? '/opt/cursor/artifacts';
const prefix = process.argv[4] ?? 'after';
const adminEmail = process.env.E2E_ADMIN_EMAIL ?? 'e2e-superuser@cchoice.test';
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? 'Password123';

const adminPrefix = baseURL.endsWith('/cchoice') ? '' : '/cchoice';
const pages = [
	{ key: 'admin_dashboard', path: `${adminPrefix}/admin/superuser` },
	{ key: 'admin_profile', path: `${adminPrefix}/admin/profile` },
	{ key: 'admin_attendance', path: `${adminPrefix}/admin/staff/attendance` },
	{ key: 'admin_orders', path: `${adminPrefix}/admin/orders` },
	{ key: 'admin_products', path: `${adminPrefix}/admin/superuser/products` },
	{ key: 'admin_customers', path: `${adminPrefix}/admin/superuser/customers` },
	{ key: 'admin_brands', path: `${adminPrefix}/admin/brands` },
	{ key: 'admin_categories', path: `${adminPrefix}/admin/categories` },
	{ key: 'admin_holidays', path: `${adminPrefix}/admin/holidays` },
	{ key: 'admin_invoices', path: `${adminPrefix}/admin/invoices` },
	{ key: 'admin_staffs', path: `${adminPrefix}/admin/superuser/staffs` },
	{ key: 'admin_logs', path: `${adminPrefix}/admin/superuser/logs` },
	{ key: 'admin_attendance_super', path: `${adminPrefix}/admin/superuser/attendance` },
	{ key: 'admin_time_off', path: `${adminPrefix}/admin/time-off` },
	{ key: 'admin_quotations', path: `${adminPrefix}/admin/quotations` },
	{ key: 'admin_promos', path: `${adminPrefix}/admin/promos` },
	{ key: 'admin_imports', path: `${adminPrefix}/admin/imports` },
	{ key: 'admin_exports', path: `${adminPrefix}/admin/exports` },
];

const viewports = [
	{ tag: 'desktop', width: 1280, height: 800 },
	{ tag: 'mobile', width: 390, height: 844 },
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
		geolocation: { latitude: 14.5995, longitude: 120.9842 },
		permissions: ['geolocation'],
	});
	await loginAdmin(context);

	for (const pageDef of pages) {
		const page = await context.newPage();
		const url = `${baseURL}${pageDef.path}`;
		await page.goto(url, { waitUntil: 'networkidle', timeout: 60000 });
		await page.waitForTimeout(800);
		if (page.url().includes('/admin?') && page.url().includes('error=')) {
			throw new Error(`error page for ${pageDef.path}: ${page.url()}`);
		}
		const file = path.join(outDir, `${prefix}_${vp.tag}_${pageDef.key}.png`);
		await page.screenshot({ path: file, fullPage: true });
		const hash = await md5(file);
		console.log('wrote', file, hash);
		await page.close();
	}
	await context.close();
}

await browser.close();