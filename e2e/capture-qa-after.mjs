import { chromium } from '@playwright/test';
import fs from 'fs';
import path from 'path';

const BASE = process.env.QA_BASE_URL ?? 'http://localhost:7332/cchoice';
const OUT = process.env.QA_ARTIFACTS_DIR ?? '/opt/cursor/artifacts';

async function dismissSaleBanner(page) {
	const banner = page.locator('#sale-banner');
	if (await banner.isVisible().catch(() => false)) {
		await page.getByRole('button', { name: 'Close banner' }).click();
	}
}

async function addGBL650ToCart(page) {
	await page.goto(`${BASE}/product/bosch-blowers-gbl-650w`);
	await page.waitForLoadState('networkidle');
	await dismissSaleBanner(page);
	await page.locator('#btn-add-to-cart').click();
	await page.waitForTimeout(800);
}

async function screenshot(page, name) {
	const file = path.join(OUT, name);
	await fs.promises.mkdir(OUT, { recursive: true });
	await page.screenshot({ path: file, fullPage: true });
	console.log('saved', file);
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

	await addGBL650ToCart(dPage);
	await addGBL650ToCart(mPage);

	// Desktop cart: qty + line total
	await dPage.goto(`${BASE}/carts`);
	await dPage.waitForSelector('#cart-lines p[name^="qty-"]');
	await dismissSaleBanner(dPage);
	await dPage.getByRole('button', { name: 'Increase quantity' }).first().click();
	await dPage.waitForResponse((r) => r.url().includes('/carts/lines/') && r.request().method() === 'PATCH');
	await dPage.waitForTimeout(500);
	await screenshot(dPage, 'after_desktop_cart_qty2_line_total.png');

	await dPage.reload();
	await dPage.waitForSelector('#cart-lines p[name^="qty-"]');
	await dPage.waitForTimeout(1000);
	await screenshot(dPage, 'after_desktop_cart_qty_persist_reload.png');

	// Desktop product + logo
	await dPage.goto(`${BASE}/product/bosch-blowers-gbl-650w`);
	await dPage.waitForLoadState('networkidle');
	await dismissSaleBanner(dPage);
	await screenshot(dPage, 'after_desktop_product_image_logo.png');

	// Desktop category grid
	await dPage.goto(`${BASE}/categories/blowers`);
	await dPage.waitForLoadState('networkidle');
	await dismissSaleBanner(dPage);
	await screenshot(dPage, 'after_desktop_category_grid.png');

	// Desktop checkout first load (fresh session)
	const checkoutCtx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
	const checkoutPage = await checkoutCtx.newPage();
	await addGBL650ToCart(checkoutPage);
	await checkoutPage.goto(`${BASE}/carts`);
	await checkoutPage.waitForSelector('#shipping-form');
	await checkoutPage.waitForTimeout(1500);
	await screenshot(checkoutPage, 'after_desktop_checkout_first_load.png');

	// Mobile hamburger
	await mPage.goto(`${BASE}/product/bosch-blowers-gbl-650w`);
	await mPage.waitForLoadState('networkidle');
	await dismissSaleBanner(mPage);
	await mPage.evaluate(() => {
		document.getElementById('mobile-sidebar')?.classList.remove('hidden');
		document.getElementById('mobile-sidebar-overlay')?.classList.remove('hidden');
	});
	await mPage.waitForTimeout(500);
	await screenshot(mPage, 'after_mobile_hamburger_drawer.png');

	// Mobile product
	await mPage.goto(`${BASE}/product/bosch-blowers-gbl-650w`);
	await mPage.waitForLoadState('networkidle');
	await dismissSaleBanner(mPage);
	await screenshot(mPage, 'after_mobile_product_page.png');

	// Mobile cart
	await mPage.goto(`${BASE}/carts`);
	await mPage.waitForSelector('#cart-lines');
	await dismissSaleBanner(mPage);
	await mPage.getByRole('button', { name: 'Increase quantity' }).first().click();
	await mPage.waitForTimeout(800);
	await screenshot(mPage, 'after_mobile_cart_qty2.png');

	// Mobile checkout
	const mCheckout = await browser.newContext({
		viewport: { width: 390, height: 844 },
		isMobile: true,
		hasTouch: true,
	});
	const mCheckoutPage = await mCheckout.newPage();
	await addGBL650ToCart(mCheckoutPage);
	await mCheckoutPage.goto(`${BASE}/carts`);
	await mCheckoutPage.waitForSelector('#shipping-form');
	await mCheckoutPage.waitForTimeout(1200);
	await screenshot(mCheckoutPage, 'after_mobile_checkout_first_load.png');

	await browser.close();
}

main().catch((err) => {
	console.error(err);
	process.exit(1);
});