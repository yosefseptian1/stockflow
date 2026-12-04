import { useState, type FormEvent } from 'react';
import { ApiClientError } from '../services/client';
import { stockflowApi } from '../services/endpoints';
import type { Product, SalesOrder, SalesOrderItemInput } from '../types/api';
import { formatRupiah } from '../utils/format';

interface CreateOrderModalProps {
  products: Product[];
  onClose: () => void;
  onOrderCreated: (order: SalesOrder) => Promise<void>;
}

export function CreateOrderModal({ products, onClose, onOrderCreated }: CreateOrderModalProps) {
  const activeProducts = products.filter((p) => p.is_active);
  const [customer, setCustomer] = useState('');
  const [items, setItems] = useState<SalesOrderItemInput[]>([
    { sku: activeProducts[0]?.sku ?? '', qty: 1 },
  ]);
  const [submitting, setSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [conflictSku, setConflictSku] = useState<{ sku: string; available?: number } | null>(null);
  const [createdOrder, setCreatedOrder] = useState<SalesOrder | null>(null);

  const updateRow = (index: number, patch: Partial<SalesOrderItemInput>) => {
    setItems((prev) => prev.map((row, i) => (i === index ? { ...row, ...patch } : row)));
  };

  const addRow = () => {
    setItems((prev) => [...prev, { sku: activeProducts[0]?.sku ?? '', qty: 1 }]);
  };

  const removeRow = (index: number) => {
    setItems((prev) => prev.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);
    setConflictSku(null);

    if (!customer.trim()) {
      setErrorMessage('Customer name is required.');
      return;
    }

    setSubmitting(true);
    try {
      const order = await stockflowApi.insertSalesOrder({
        customer: customer.trim(),
        items,
      });
      setCreatedOrder(order);
      await onOrderCreated(order);
    } catch (err) {
      if (err instanceof ApiClientError) {
        if (err.status === 409 && err.detail?.sku) {
          setConflictSku({
            sku: err.detail.sku,
            available: err.detail.available,
          });
          setErrorMessage(
            `Insufficient stock for SKU ${err.detail.sku} (Available: ${err.detail.available ?? 0}).`
          );
        } else {
          setErrorMessage(err.message);
        }
      } else {
        setErrorMessage('Network error while creating sales order.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div style={backdropStyle}>
      <div style={modalStyle}>
        <h3>Create Sales Order</h3>

        {createdOrder ? (
          <div>
            <div style={{ background: '#ecfdf5', border: '1px solid #10b981', padding: '1rem', borderRadius: '6px' }}>
              <strong>Order #{createdOrder.id} Created Successfully</strong>
              <p>Customer: {createdOrder.customer}</p>
              <p>Status: {createdOrder.status}</p>
              <p>Server Total: <strong>{formatRupiah(createdOrder.total)}</strong></p>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: '1rem' }}>
              <button type="button" onClick={onClose}>Close</button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit}>
            {errorMessage && (
              <div role="alert" style={errorBoxStyle}>
                {errorMessage}
              </div>
            )}

            <label style={{ display: 'block', marginBottom: '0.75rem' }}>
              Customer Name
              <input
                type="text"
                value={customer}
                onChange={(e) => setCustomer(e.target.value)}
                disabled={submitting}
                placeholder="e.g., Budi Santoso"
                style={inputStyle}
              />
            </label>

            <div style={{ marginBottom: '0.5rem', fontWeight: 600 }}>Items</div>
            {items.map((row, idx) => {
              const isFailedSku = conflictSku?.sku === row.sku;
              return (
                <div
                  key={idx}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '2fr 1fr auto',
                    gap: '0.5rem',
                    marginBottom: '0.5rem',
                    padding: isFailedSku ? '0.5rem' : '0',
                    border: isFailedSku ? '2px solid #dc2626' : 'none',
                    borderRadius: '6px',
                    background: isFailedSku ? '#fef2f2' : 'transparent',
                  }}
                >
                  <select
                    value={row.sku}
                    onChange={(e) => updateRow(idx, { sku: e.target.value })}
                    disabled={submitting}
                  >
                    <option value="">-- Select SKU --</option>
                    {activeProducts.map((p) => (
                      <option key={p.id} value={p.sku}>
                        {p.sku} — {p.name} (Stock: {p.stock})
                      </option>
                    ))}
                  </select>

                  <input
                    type="number"
                    min={1}
                    step={1}
                    value={row.qty}
                    onChange={(e) => updateRow(idx, { qty: Number(e.target.value) })}
                    disabled={submitting}
                  />

                  <button
                    type="button"
                    onClick={() => removeRow(idx)}
                    disabled={submitting || items.length === 1}
                  >
                    Remove
                  </button>

                  {isFailedSku && (
                    <div style={{ gridColumn: '1 / -1', color: '#b91c1c', fontSize: '0.82rem', fontWeight: 600 }}>
                      Failed SKU {row.sku}: Only {conflictSku.available ?? 0} available in stock.
                    </div>
                  )}
                </div>
              );
            })}

            <button type="button" onClick={addRow} disabled={submitting} style={{ marginBottom: '1rem' }}>
              + Add Item
            </button>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.5rem' }}>
              <button type="button" onClick={onClose} disabled={submitting}>Cancel</button>
              <button type="submit" disabled={submitting}>
                {submitting ? 'Creating...' : 'Create Order'}
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}

const backdropStyle: React.CSSProperties = {
  position: 'fixed', inset: 0, background: 'rgba(15,23,42,0.45)',
  display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50,
};
const modalStyle: React.CSSProperties = {
  background: '#fbfaf7', padding: '1.5rem', borderRadius: '10px', width: '100%', maxWidth: '540px', color: '#4a453f',
};
const inputStyle: React.CSSProperties = {
  display: 'block', width: '100%', padding: '0.5rem', marginTop: '0.25rem',
  border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box',
};
const errorBoxStyle: React.CSSProperties = {
  background: '#fef2f2', border: '1px solid #ef4444', color: '#b91c1c',
  padding: '0.75rem', borderRadius: '6px', marginBottom: '0.75rem', fontSize: '0.9rem',
};