import { useState, type FormEvent } from 'react';
import { ApiClientError } from '../services/client';
import { stockflowApi } from '../services/endpoints';
import type { Product } from '../types/api';

interface ProductFormModalProps {
  existingProduct?: Product | null;
  onClose: () => void;
  onSuccess: () => Promise<void>;
}

export function ProductFormModal({ existingProduct, onClose, onSuccess }: ProductFormModalProps) {
  const isEdit = Boolean(existingProduct);

  const [sku, setSku] = useState(existingProduct?.sku ?? '');
  const [name, setName] = useState(existingProduct?.name ?? '');
  const [price, setPrice] = useState(String(existingProduct?.price ?? 0));
  const [initialStock, setInitialStock] = useState('0');
  const [isActive, setIsActive] = useState(existingProduct?.is_active ?? true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);

    const parsedPrice = Number(price);
    const parsedStock = Number(initialStock);

    if (!sku.trim() || !name.trim()) {
      setError('SKU and Product Name are required.');
      return;
    }
    if (!Number.isFinite(parsedPrice) || parsedPrice < 0) {
      setError('Price must be 0 or greater.');
      return;
    }
    if (!isEdit && (!Number.isInteger(parsedStock) || parsedStock < 0)) {
      setError('Initial stock must be an integer >= 0.');
      return;
    }

    setSaving(true);
    try {
      if (isEdit && existingProduct) {
        await stockflowApi.updateProduct(existingProduct.id, {
          sku: sku.trim(),
          name: name.trim(),
          price: parsedPrice,
          is_active: isActive,
        });
      } else {
        await stockflowApi.createProduct({
          sku: sku.trim(),
          name: name.trim(),
          price: parsedPrice,
          stock: parsedStock,
          is_active: isActive,
        });
      }
      await onSuccess();
      onClose();
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Failed to save product.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={backdropStyle}>
      <div style={modalStyle}>
        <h3>{isEdit ? `Edit Product — ${existingProduct?.sku}` : 'Add New Product'}</h3>

        {error && <div role="alert" style={errorBoxStyle}>{error}</div>}

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
          <label>
            SKU
            <input
              type="text"
              value={sku}
              onChange={(e) => setSku(e.target.value)}
              disabled={saving}
              placeholder="e.g., SKU-101"
              style={inputStyle}
              required
            />
          </label>

          <label>
            Product Name
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              disabled={saving}
              placeholder="e.g., Mechanical Keyboard"
              style={inputStyle}
              required
            />
          </label>

          <label>
            Price (Rp)
            <input
              type="number"
              min={0}
              step={1}
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              disabled={saving}
              style={inputStyle}
              required
            />
          </label>

          {!isEdit && (
            <label>
              Initial Stock
              <input
                type="number"
                min={0}
                step={1}
                value={initialStock}
                onChange={(e) => setInitialStock(e.target.value)}
                disabled={saving}
                style={inputStyle}
              />
            </label>
          )}

          <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
            <input
              type="checkbox"
              checked={isActive}
              onChange={(e) => setIsActive(e.target.checked)}
              disabled={saving}
            />
            Active Product
          </label>

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.5rem', marginTop: '0.5rem' }}>
            <button type="button" onClick={onClose} disabled={saving}>Cancel</button>
            <button type="submit" disabled={saving}>
              {saving ? 'Saving...' : isEdit ? 'Update Product' : 'Create Product'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

const backdropStyle: React.CSSProperties = {
  position: 'fixed', inset: 0, background: 'rgba(15,23,42,0.45)',
  display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50,
};
const modalStyle: React.CSSProperties = {
  background: '#fbfaf7', padding: '1.5rem', borderRadius: '10px', width: '100%', maxWidth: '430px', color: '#4a453f',
};
const inputStyle: React.CSSProperties = {
  display: 'block', width: '100%', padding: '0.5rem', marginTop: '0.25rem',
  border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box',
};
const errorBoxStyle: React.CSSProperties = {
  background: '#fef2f2', border: '1px solid #ef4444', color: '#b91c1c',
  padding: '0.75rem', borderRadius: '6px', marginBottom: '0.75rem', fontSize: '0.9rem',
};