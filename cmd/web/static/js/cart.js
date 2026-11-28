document.addEventListener("DOMContentLoaded", () => {
	const proceedBtn = document.getElementById("btn-proceed");
	const proceedBtnMobile = document.getElementById("btn-proceed-mobile");

	async function checkShippingQuotationStatus() {
		try {
			const response = await fetch(_G.URL_PREFIX + "/shipping/quotation/status");
			return response.status === 200;
		} catch (error) {
			if (error.name !== "TypeError") {
				console.error("Error checking shipping quotation status:", error);
			}
			return false;
		}
	}

	function areAddressFieldsComplete() {
		const shippingForm = document.getElementById("shipping-form");
		if (!shippingForm) {
			return false;
		}

		const requiredFields = shippingForm.querySelectorAll("[required]");
		let allValid = true;

		requiredFields.forEach((field) => {
			const fieldValue = field.value;
			const isValid = fieldValue && fieldValue.trim() !== "";
			if (!isValid) {
				allValid = false;
			}
		});

		return allValid;
	}

	function hasCheckedItems() {
		const checkedItems = document.querySelectorAll("input[name='checked_item']:checked");
		return checkedItems.length > 0;
	}

	function syncMobileTotal() {
		const totalSource = document.getElementById("checkout-summary-total");
		const mobileTotal = document.getElementById("mobile-checkout-total");
		if (!mobileTotal) {
			return;
		}
		if (totalSource && totalSource.textContent.trim() !== "") {
			mobileTotal.textContent = totalSource.textContent.trim();
			return;
		}
		const summary = document.getElementById("cart-summary-content");
		if (!summary) {
			return;
		}
		const rows = summary.querySelectorAll("div");
		for (const row of rows) {
			const spans = row.querySelectorAll("span");
			if (spans.length >= 2 && spans[0].textContent.trim() === "Total") {
				mobileTotal.textContent = spans[1].textContent.trim();
				return;
			}
		}
	}

	function setProceedDisabled(disabled) {
		if (proceedBtn) {
			proceedBtn.disabled = disabled;
		}
		if (proceedBtnMobile) {
			proceedBtnMobile.disabled = disabled;
		}
	}

	function updateProceedHint(shouldEnable, reasons) {
		const hints = [
			document.getElementById("checkout-proceed-hint"),
			document.getElementById("checkout-proceed-hint-mobile"),
		].filter(Boolean);

		if (shouldEnable) {
			hints.forEach((hint) => {
				hint.classList.add("hidden");
				hint.textContent = "";
			});
			return;
		}

		const message = reasons.length
			? "Complete before checkout: " + reasons.join(", ") + "."
			: "Complete shipping, payment, and item selection to continue.";

		hints.forEach((hint) => {
			hint.textContent = message;
			hint.classList.remove("hidden");
		});
	}

	async function checkForm() {
		const requiredInputs = document.querySelectorAll("#cart-shipping [required]");
		const allValid = Array.from(requiredInputs).every((input) => input.checkValidity());
		const paymentSelected = !!document.querySelector(
			"#cart-payments input[name='checked_payment_method']:checked"
		);

		const addressComplete = areAddressFieldsComplete();
		const shippingQuotationExists = addressComplete ? await checkShippingQuotationStatus() : false;
		const itemsChecked = hasCheckedItems();

		const shouldEnable = allValid && paymentSelected && shippingQuotationExists && itemsChecked;

		const reasons = [];
		if (!itemsChecked) {
			reasons.push("select at least one cart item");
		}
		if (!allValid || !addressComplete) {
			reasons.push("fill in shipping details");
		} else if (!shippingQuotationExists) {
			reasons.push("confirm delivery address for shipping quote");
		}
		if (!paymentSelected) {
			reasons.push("choose a payment method");
		}
		updateProceedHint(shouldEnable, reasons);
		setProceedDisabled(!shouldEnable);
	}

	const cartShipping = document.getElementById("cart-shipping");
	if (cartShipping) {
		cartShipping.addEventListener("input", checkForm);
		cartShipping.addEventListener("change", checkForm);
	}

	const cartPayments = document.getElementById("cart-payments");
	if (cartPayments) {
		cartPayments.addEventListener("change", checkForm);
	}

	document.body.addEventListener("htmx:afterRequest", (event) => {
		if (event.detail.elt && event.detail.elt.id === "shipping-form") {
			checkForm();
			document.body.dispatchEvent(new CustomEvent("cartUpdated"));
		}
	});

	document.addEventListener("change", (event) => {
		if (event.target.name === "checked_item") {
			checkForm();
			document.body.dispatchEvent(new CustomEvent("cartUpdated"));
		}
	});

	document.body.addEventListener("htmx:afterRequest", (event) => {
		if (
			event.detail.elt &&
			(event.detail.elt.id === "cart-lines" || event.detail.elt.closest("#cart-lines"))
		) {
			checkForm();
			document.body.dispatchEvent(new CustomEvent("cartUpdated"));
		}
	});

	document.body.addEventListener("cartUpdated", syncMobileTotal);
	document.body.addEventListener("htmx:afterSwap", (event) => {
		if (event.detail.target && event.detail.target.id === "cart-summary-content") {
			syncMobileTotal();
		}
	});

	checkForm();
	syncMobileTotal();
});