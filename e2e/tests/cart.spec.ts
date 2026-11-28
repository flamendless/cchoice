import { test, expect } from '@playwright/test';
import {
	addToCart,
	dismissSaleBanner,
	gotoShop,
	openCart,
	waitForHtmx,
} from '../fixtures/shop';

test.describe('cart', () => {
	test('adds, updates, and removes items', async ({ page }) => {
		await gotoShop(page, '/product/bosch-blowers-gbl-650w');
		await dismissSaleBanner(page);

		const productName =
			(await page.locator('#btn-add-to-cart').getAttribute('data-product-name')) ?? 'GBL 650';
		await addToCart(page);

		await expect(page.locator('#cart-count-desktop')).toHaveText('1');

		await openCart(page);
		await expect(page.locator('#cart-lines h2').first()).toContainText(productName);

		await Promise.all([
			waitForHtmx(page, '/carts/lines/', 'PATCH'),
			page.getByRole('button', { name: 'Increase quantity' }).first().click(),
		]);
		await expect(page.locator('#cart-lines p[name^="qty-"]').first()).toContainText('Qty: 2');

		await Promise.all([
			waitForHtmx(page, '/carts/lines/', 'DELETE'),
			page.getByRole('button', { name: /Remove .+ from cart/ }).first().click(),
		]);
		await expect(page.getByRole('heading', { name: 'Your cart is empty' })).toBeVisible();
	});

	test('persists line quantity after full page load', async ({ page }) => {
		await gotoShop(page, '/product/bosch-blowers-gbl-650w');
		await dismissSaleBanner(page);
		await addToCart(page);
		await openCart(page);

		await Promise.all([
			waitForHtmx(page, '/carts/lines/', 'PATCH'),
			page.getByRole('button', { name: 'Increase quantity' }).first().click(),
		]);
		await expect(page.locator('#cart-lines p[name^="qty-"]').first()).toContainText('Qty: 2');
		await expect(page.locator('#cart-lines [id^="line-total-"]').first()).toContainText('₱');

		await page.goto(page.url(), { waitUntil: 'networkidle' });

		await expect(page.locator('#cart-lines p[name^="qty-"]').first()).toContainText('Qty: 2');
		await expect(page.locator('#cart-lines [id^="line-total-"]').first()).not.toContainText('Qty: 1');
	});

	test('shipping form shows no postal validation error before interaction', async ({ page }) => {
		await gotoShop(page, '/product/bosch-blowers-gbl-650w');
		await dismissSaleBanner(page);
		await addToCart(page);
		await openCart(page);

		const postalError = page.getByText('Please enter a valid postal code (4 digits only)');
		await expect(postalError).toBeHidden();
	});
});
