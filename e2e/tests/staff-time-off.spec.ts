import { test, expect } from '@playwright/test';
import {
	fillTimeOffForm,
	expectLeaveRangeWorkingHoursPill,
	gotoStaffTimeOff,
	loginAdmin,
	postTimeOffRequest,
	resetStaffTimeOff,
	submitTimeOffRequest,
	submitTimeOffRequestExpectResponse,
	expectTimeOffTableRow,
	todayISO,
	tomorrowISO,
} from '../fixtures/admin';
import { waitForHtmx } from '../fixtures/shop';

test.describe('staff time off', () => {
	test.beforeEach(() => {
		resetStaffTimeOff();
	});

	test('shows working hours pill when dates change', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		await Promise.all([
			waitForHtmx(page, '/admin/staff/time-off/working-hours', 'GET'),
			page.locator('#leave-start-date').fill('2026-01-05'),
		]);
		await Promise.all([
			waitForHtmx(page, '/admin/staff/time-off/working-hours', 'GET'),
			page.locator('#leave-end-date').fill('2026-01-09'),
		]);
		await expectLeaveRangeWorkingHoursPill(page, /5 working days · 40h/);

		await Promise.all([
			waitForHtmx(page, '/admin/staff/time-off/working-hours', 'GET'),
			page.locator('#leave-start-date').fill('2026-01-09'),
		]);
		await Promise.all([
			waitForHtmx(page, '/admin/staff/time-off/working-hours', 'GET'),
			page.locator('#leave-end-date').fill('2026-01-12'),
		]);
		await expectLeaveRangeWorkingHoursPill(page, /2 working days · 16h/);

		await Promise.all([
			waitForHtmx(page, '/admin/staff/time-off/working-hours', 'GET'),
			page.locator('#leave-end-date').fill('2026-01-04'),
		]);
		await expectLeaveRangeWorkingHoursPill(page, /End date must be on or after start date/);
	});

	test('refreshes balance pills after submit without reload', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		const balance = page.locator('#staff-leave-balance');
		const leftBefore = await balance.getByText(/\d+h left/).innerText();
		const usedBefore = await balance.getByText(/\d+h used/).innerText();

		await fillTimeOffForm(page, {
			type: 'VL',
			startDate: todayISO(),
			endDate: todayISO(),
			hours: '8',
			description: 'Balance refresh check',
		});
		await submitTimeOffRequest(page);

		await expect(balance.getByText(/\d+h left/)).not.toHaveText(leftBefore);
		await expect(balance.getByText(/\d+h used/)).not.toHaveText(usedBefore);
		await expect(page.locator('#leave-hours')).toHaveAttribute('max', /.+/);
	});

	test('submits a vacation leave request', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		await expect(page.locator('#time-off-table')).toContainText('No time off requests yet');
		await expect(page.getByText(/\d+h left/)).toBeVisible();

		const today = todayISO();
		await fillTimeOffForm(page, {
			type: 'VL',
			startDate: today,
			endDate: today,
			hours: '8',
			description: 'E2E vacation leave',
		});
		await submitTimeOffRequest(page);

		await expect(page.locator('#success_banner_text')).toHaveText(
			'Time off request submitted',
		);
		await expectTimeOffTableRow(page, 'E2E vacation leave');
		await expect(page.locator('#time-off-table')).toContainText('Vacation Leave');
	});

	test('rejects end date before start date', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		const response = await postTimeOffRequest(page, {
			type: 'VL',
			startDate: tomorrowISO(),
			endDate: todayISO(),
			hours: '8',
			description: 'Invalid date range',
		});
		expect(response.status()).toBe(400);
		await expect(response.text()).resolves.toContain('end date must not be before start date');
	});

	test('rejects missing time off type', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		const response = await postTimeOffRequest(page, {
			type: '',
			startDate: todayISO(),
			endDate: todayISO(),
			hours: '8',
			description: 'Missing type',
		});
		expect(response.status()).toBe(400);
		await expect(response.text()).resolves.toMatch(/type/i);
	});

	test('rejects filing when hours exceed balance', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		await fillTimeOffForm(page, {
			type: 'VL',
			startDate: todayISO(),
			endDate: todayISO(),
			hours: '8',
			description: 'Over balance',
		});
		// Client max mirrors remaining balance; lift it so this test hits server-side enforcement.
		const hoursInput = page.locator('#leave-hours');
		await hoursInput.evaluate((el) => el.removeAttribute('max'));
		await hoursInput.fill('1000');
		const response = await submitTimeOffRequestExpectResponse(page);
		expect(response.status()).toBe(400);
		expect(await response.text()).toContain('insufficient leave credit hours');
	});

	test('lists prior requests after page reload', async ({ page }) => {
		await loginAdmin(page, 'staff');
		await gotoStaffTimeOff(page);

		const today = todayISO();
		await fillTimeOffForm(page, {
			type: 'SL',
			startDate: today,
			endDate: today,
			hours: '4',
			description: 'E2E sick leave',
		});
		await submitTimeOffRequest(page);
		await expectTimeOffTableRow(page, 'E2E sick leave');

		await page.reload();
		await expect(page.getByRole('heading', { level: 1, name: 'Request Leave' })).toBeVisible();
		await expectTimeOffTableRow(page, 'E2E sick leave');
		await expect(page.locator('#time-off-table')).toContainText('Sick Leave');
	});
});
