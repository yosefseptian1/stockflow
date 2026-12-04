import type { Product, SalesOrderItemInput } from '../types/api';

export function validateStockAdjustment(qtyInput: string): string | null {
  const parsed = Number(qtyInput);
  if (!Number.isInteger(parsed) || parsed <= 0) {
    return 'Quantity must be an integer greater than 0.';
  }
  return null;
}

export function validateOrderPayload(
  customer: string,
  items: SalesOrderItemInput[]
): string | null {
  if (!customer.trim()) {
    return 'Customer name is required.';
  }
  if (items.length === 0) {
    return 'At least one order item is required.';
  }

  const seen = new Set<string>();
  for (const item of items) {
    const sku = item.sku.trim();
    if (!sku) {
      return 'Every item must select a valid SKU.';
    }
    if (!Number.isInteger(item.qty) || item.qty <= 0) {
      return `Quantity for ${sku} must be an integer greater than 0.`;
    }
    if (seen.has(sku)) {
      return `Duplicate SKU ${sku} in order items.`;
    }
    seen.add(sku);
  }

  return null;
}

export function computeInventorySummary(products: Product[]) {
  return {
    totalProducts: products.length,
    activeProducts: products.filter((p) => p.is_active).length,
    totalStockValue: products.reduce((sum, p) => sum + p.price * p.stock, 0),
    lowStockCount: products.filter((p) => p.stock <= 10).length,
  };
}