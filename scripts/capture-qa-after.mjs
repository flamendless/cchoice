import { chromium } from '@playwright/test';
import fs from 'fs';
import path from 'path';

const BASE = process.env.QA_BASE_URL ?? 'http://localhost:7332/cchoice';
const OUT = process.env.QA_ARTIFACTS_DIR ?? '/opt/cursor/artifacts';
const PRODUCT = `${BASE}/product/bosch-blowers-gbl-650w`;

async function dismissSaleBanner(page) {
	const banner = page.locator('#sale-banner');
	if (await banner.isVisible().catch(() => false)) {
		await page.getByRole('button', { name: 'Close banner' }).click();
	}
}

async function addGBL650ToCart(page) {
	await page.goto(PRODUCT);
	await page.waitForLoadState('networkidle');
	await dismissSaleBanner(page);
	await page.locator('#btn-add-to-cart').click();
	await page.waitForTimeout(800);
}

async function bumpFirstLineQtyToTwo(page) {
	await page.getByRole('button', { name: 'Increase quantity' }).first().click();
	await page.waitForResponse((r) => r.url().includes('/carts/lines/') && r.request().method() === 'PATCH');
	await page.waitForTimeout(400);
}

async function assertCartQtyTwo(page) {
	const qty = page.locator('#cart-lines p[name^="qty-"]').first();
	await qty.waitFor({ state: 'visible' });
	const text = await qty.textContent();
	if (!text?.includes('Qty: 2')) {
		throw new Error(`expected Qty: 2 after load, got: ${text}`);
	}
	const lineTotal = page.locator('#cart-lines [id^="line-total-"]').first();
	const totalText = await lineTotal.textContent();
	if (!totalText || !totalText.includes('₱')) {
		throw new Error(`expected line total with currency, got: ${totalText}`);
	}
}

async function screenshot(page, name, opts = {}) {
	const file = path.join(OUT, name);
	await fs.promises.mkdir(OUT, { recursive: true });
	await page.screenshot({ path: file, fullPage: true, ...opts });
	console.log('saved', file);
}

async function assertDesktopCheckoutGrid(page) {
	const layout = await page.evaluate(() => {
		const grid = document.querySelector('#checkout-form .grid');
		if (!grid) {
			return { columns: '', width: 0 };
		}
		const style = window.getComputedStyle(grid);
		return {
			columns: style.gridTemplateColumns || '',
			width: grid.getBoundingClientRect().width,
		};
	});
	if (layout.width < 1000) {
		throw new Error(`checkout grid too narrow at 1280 (${layout.width}px)`);
	}
	if (!layout.columns.includes(' ')) {
		throw new Error(`expected multi-column grid at 1280, got: ${layout.columns}`);
	}
}

async function captureCartPersistence(page, qtyShot, persistShot) {
	await addGBL650ToCart(page);
	await page.goto(`${BASE}/carts`);
	await page.waitForSelector('#cart-lines p[name^="qty-"]');
	await dismissSaleBanner(page);
	await bumpFirstLineQtyToTwo(page);
	await assertCartQtyTwo(page);
	const qtyClip = page.locator('.cart-line').first();
	await qtyClip.scrollIntoViewIfNeeded();
	await fs.promises.mkdir(OUT, { recursive: true });
	await qtyClip.screenshot({ path: path.join(OUT, qtyShot) });
	console.log('saved', path.join(OUT, qtyShot));

	// Leave cart (new document) then full navigation back — proves server/session state, not DOM leftovers.
	await page.goto(`${BASE}/categories/blowers`, { waitUntil: 'networkidle' });
	await page.goto(`${BASE}/carts`, { waitUntil: 'networkidle' });
	await page.waitForSelector('#cart-lines p[name^="qty-"]');
	await dismissSaleBanner(page);
	await assertCartQtyTwo(page);
	await page.locator('#cart-summary').scrollIntoViewIfNeeded();
	await page.waitForTimeout(300);
	await screenshot(page, persistShot);
}

async function main() {
	const browser = await chromium.launch();
	const desktop = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const mobile = await browser.newContext({
		viewport: { width: 390, height: 844 },
		isMobile: true,
		hasTouch: true,
	});

	const dPage = await desktop.newPage();
	const mPage = await mobile.newPage();

	await captureCartPersistence(dPage, 'after_desktop_cart_qty2_line_total.png', 'after_desktop_cart_qty_persist_reload.png');

	// Desktop product + logo
	await dPage.goto(PRODUCT);
	await dPage.waitForLoadState('networkidle');
	await dismissSaleBanner(dPage);
	await screenshot(dPage, 'after_desktop_product_image_logo.png');

	// Desktop category grid
	await dPage.goto(`${BASE}/categories/blowers`);
	await dPage.waitForLoadState('networkidle');
	await dismissSaleBanner(dPage);
	await screenshot(dPage, 'after_desktop_category_grid.png');

	// Desktop checkout (1280×800 viewport, full-page)
	const checkoutCtx = await browser.newContext({
		viewport: { width: 1280, height: 800 },
		deviceScaleFactor: 1,
	});
	const checkoutPage = await checkoutCtx.newPage();
	await checkoutPage.setViewportSize({ width: 1280, height: 800 });
	await addGBL650ToCart(checkoutPage);
	await checkoutPage.goto(`${BASE}/carts`);
	await checkoutPage.waitForSelector('#shipping-form');
	await checkoutPage.waitForTimeout(800);
	const postalErr = checkoutPage.getByText('Please enter a valid postal code (4 digits only)');
	if (await postalErr.isVisible().catch(() => false)) {
		throw new Error('postal validation visible on first load (desktop)');
	}
	await assertDesktopCheckoutGrid(checkoutPage);
	await screenshot(checkoutPage, 'after_desktop_checkout_first_load.png');
	await screenshot(checkoutPage, 'after_desktop_checkout_design.png');

	// Mobile cart persistence
	await captureCartPersistence(mPage, 'after_mobile_cart_qty2.png', 'after_mobile_cart_qty_persist_reload.png');

	// Mobile hamburger
	await mPage.goto(PRODUCT);
	await mPage.waitForLoadState('networkidle');
	await dismissSaleBanner(mPage);
	await mPage.evaluate(() => {
		document.getElementById('mobile-sidebar')?.classList.remove('hidden');
		document.getElementById('mobile-sidebar-overlay')?.classList.remove('hidden');
	});
	await mPage.waitForTimeout(500);
	await screenshot(mPage, 'after_mobile_hamburger_drawer.png');

	// Mobile product
	await mPage.goto(PRODUCT);
	await mPage.waitForLoadState('networkidle');
	await dismissSaleBanner(mPage);
	await screenshot(mPage, 'after_mobile_product_page.png');

	// Mobile checkout
	const mCheckout = await browser.newContext({
		viewport: { width: 390, height: 844 },
		isMobile: true,
		hasTouch: true,
	});
	const mCheckoutPage = await mCheckout.newPage();
	await addGBL650ToCart(mCheckoutPage);
	await mCheckoutPage.setViewportSize({ width: 390, height: 844 });
	await mCheckoutPage.goto(`${BASE}/carts`);
	await mCheckoutPage.waitForSelector('#shipping-form');
	await mCheckoutPage.waitForTimeout(800);
	if (await mCheckoutPage.getByText('Please enter a valid postal code (4 digits only)').isVisible().catch(() => false)) {
		throw new Error('postal validation visible on first load (mobile)');
	}
	const barAtBottom = await mCheckoutPage.evaluate(() => {
		const bar = document.getElementById('mobile-checkout-bar');
		if (!bar) {
			return false;
		}
		const rect = bar.getBoundingClientRect();
		return Math.abs(rect.bottom - window.innerHeight) < 4;
	});
	if (!barAtBottom) {
		throw new Error('mobile checkout bar not pinned to viewport bottom');
	}
	await mCheckoutPage.evaluate(() => window.scrollTo(0, 0));
	await screenshot(mCheckoutPage, 'after_mobile_checkout_first_load.png', { fullPage: false });
	await screenshot(mCheckoutPage, 'after_mobile_checkout_viewport_top.png', { fullPage: false });
	await mCheckoutPage.locator('#cart-shipping').scrollIntoViewIfNeeded();
	await mCheckoutPage.waitForTimeout(400);
	await screenshot(mCheckoutPage, 'after_mobile_checkout_viewport_scrolled.png', { fullPage: false });
	await screenshot(mCheckoutPage, 'after_mobile_checkout_design.png', { fullPage: false });

	await browser.close();
}

main().catch((err) => {
	console.error(err);
	process.exit(1);
});