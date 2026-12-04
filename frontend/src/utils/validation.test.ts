import { describe, expect, it } from 'vitest';
import { formatRelativeTime, formatRupiah } from './format';
import {
  computeInventorySummary,
  validateOrderPayload,
  validateStockAdjustment,
} from './validation';

describe('formatRupiah', () => {
  it('formats numbers into Rp 1.234.567 format', () => {
    expect(formatRupiah(1234567)).toBe('Rp 1.234.567');
    expect(formatRupiah(0)).toBe('Rp 0');
  });
});

describe('formatRelativeTime', () => {
  it('returns Never when date is null or undefined', () => {
    expect(formatRelativeTime(null)).toBe('Never');
    expect(formatRelativeTime(undefined)).toBe('Never');
  });

  it('formats hours ago accurately', () => {
    const twoHoursAgo = new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString();
    expect(formatRelativeTime(twoHoursAgo)).toBe('2h ago');
  });
});

describe('validateStockAdjustment', () => {
  it('rejects 0, negative numbers, decimals, and non-numeric strings', () => {
    expect(validateStockAdjustment('0')).not.toBeNull();
    expect(validateStockAdjustment('-3')).not.toBeNull();
    expect(validateStockAdjustment('1.5')).not.toBeNull();
    expect(validateStockAdjustment('abc')).not.toBeNull();
  });

  it('accepts valid positive integers', () => {
    expect(validateStockAdjustment('1')).toBeNull();
    expect(validateStockAdjustment('50')).toBeNull();
  });
});

describe('validateOrderPayload', () => {
  it('rejects blank customer name', () => {
    expect(validateOrderPayload('   ', [{ sku: 'SKU-001', qty: 1 }])).toBe(
      'Customer name is required.'
    );
  });

  it('rejects empty items or duplicate SKUs', () => {
    expect(validateOrderPayload('PT Maju', [])).toBe(
      'At least one order item is required.'
    );
    expect(
      validateOrderPayload('PT Maju', [
        { sku: 'SKU-001', qty: 1 },
        { sku: 'SKU-001', qty: 3 },
      ])
    ).toContain('Duplicate SKU');
  });

  it('rejects qty <= 0 or decimal qty', () => {
    expect(
      validateOrderPayload('PT Maju', [{ sku: 'SKU-001', qty: 0 }])
    ).toContain('greater than 0');
    expect(
      validateOrderPayload('PT Maju', [{ sku: 'SKU-001', qty: 2.5 }])
    ).toContain('greater than 0');
  });

  it('passes valid order input', () => {
    expect(
      validateOrderPayload('PT Maju', [
        { sku: 'SKU-001', qty: 2 },
        { sku: 'SKU-002', qty: 1 },
      ])
    ).toBeNull();
  });
});

describe('computeInventorySummary', () => {
  it('computes total products, active count, stock value, and low stock count', () => {
    const result = computeInventorySummary([
      { id: 1, sku: 'SKU-1', name: 'Keyboard', price: 1000000, stock: 10, is_active: true },
      { id: 2, sku: 'SKU-2', name: 'Mouse', price: 500000, stock: 20, is_active: true },
      { id: 3, sku: 'SKU-3', name: 'Router', price: 2000000, stock: 0, is_active: false },
    ]);

    expect(result).toEqual({
      totalProducts: 3,
      activeProducts: 2,
      totalStockValue: 20000000,
      lowStockCount: 2,
    });
  });
});