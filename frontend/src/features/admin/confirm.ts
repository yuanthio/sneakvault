export type ConfirmCopy = {
  title: string;
  description: string;
  confirmLabel: string;
};

export function deleteCategoryConfirm(name: string): ConfirmCopy {
  return {
    title: `Delete ${name}?`,
    description: "Categories that still have products cannot be deleted.",
    confirmLabel: "Delete category",
  };
}

export function deleteShippingRateConfirm(city: string): ConfirmCopy {
  return {
    title: `Delete the ${city} rate?`,
    description: "Checkouts to this city will use the default shipping fee after deletion.",
    confirmLabel: "Delete rate",
  };
}

export function deactivateCouponConfirm(code: string): ConfirmCopy {
  return {
    title: `Deactivate ${code}?`,
    description: "New checkouts will reject this code. Existing orders keep their recorded discount.",
    confirmLabel: "Deactivate coupon",
  };
}

export function deactivateProductConfirm(name: string): ConfirmCopy {
  return {
    title: `Deactivate ${name}?`,
    description: "The product leaves the public catalog. You can reactivate it later.",
    confirmLabel: "Deactivate product",
  };
}

export function deleteProductImageConfirm(): ConfirmCopy {
  return {
    title: "Delete this photo?",
    description: "The image is removed from the product gallery. This cannot be undone.",
    confirmLabel: "Delete photo",
  };
}

export function hideReviewConfirm(productName: string): ConfirmCopy {
  return {
    title: "Hide this review?",
    description: `${productName} will no longer show this review or count it in the public average.`,
    confirmLabel: "Hide review",
  };
}

export function shipOrderConfirm(orderNumber: string, trackingNumber: string): ConfirmCopy {
  return {
    title: `Ship ${orderNumber}?`,
    description: `The order will be marked as shipped with tracking number ${trackingNumber}.`,
    confirmLabel: "Ship order",
  };
}
