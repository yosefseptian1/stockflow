import { useState, type FormEvent } from 'react';
import { ApiClientError } from '../services/client';
import { stockflowApi } from '../services/endpoints';
import type { MovementType, Product } from '../types/api';

interface AdjustStockModalProps {
  product: Product;
  onClose: () => void;
  onSuccess: () => Promise<void>;
}

export function AdjustStockModal({ product, onClose, onSuccess }: AdjustStockModalProps) {
  const [direction, setDirection] = useState<MovementType>('in');
  const [qtyInput, setQtyInput] = useState<string>('1');
  const [note, setNote] = useState<string>('');
  const [saving, setSaving] = useState<boolean>(false);
  const [errorBanner, setErrorBanner] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setErrorBanner(null);

    const parsedQty = Number(qtyInput);
    if (!Number.isInteger(parsedQty) || parsedQty <= 0) {
      setErrorBanner('Quantity must be an integer greater than 0.');
      return;
    }

    setSaving(true);
    try {
      await stockflowApi.insertStockProduct(product.id, {
        type: direction,
        qty: parsedQty,
        note: note.trim() || undefined,
      });
      await onSuccess();
      onClose();
    } catch (err) {
      if (err instanceof ApiClientError) {
        if (err.status === 409 && err.detail?.code === 'INSUFFICIENT_STOCK') {
          const available = err.detail.available ?? product.stock;
          setErrorBanner(
            `Insufficient stock for ${product.sku}. Available quantity: ${available}.`
          );
        } else {
          setErrorBanner(err.message);
        }
      } else {
        setErrorBanner('Network error while adjusting stock.');
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={backdropStyle}>
      <div style={modalStyle}>
        <h3>Adjust Stock — {product.sku} ({product.name})</h3>
        <p style={{ color: '#475569', fontSize: '0.9rem' }}>
          Current Stock: <strong>{product.stock}</strong>
        </p>

        {errorBanner && (
          <div role="alert" style={errorBoxStyle}>
            {errorBanner}
          </div>
        )}

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
          <label>
            Direction
            <select
              value={direction}
              onChange={(e) => setDirection(e.target.value as MovementType)}
              disabled={saving}
              style={inputStyle}
            >
              <option value="in">Stock In (+)</option>
              <option value="out">Stock Out (-)</option>
            </select>
          </label>

          <label>
            Quantity
            <input
              type="number"
              min={1}
              step={1}
              value={qtyInput}
              onChange={(e) => setQtyInput(e.target.value)}
              disabled={saving}
              style={inputStyle}
              required
            />
          </label>

          <label>
            Note (optional)
            <input
              type="text"
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="e.g., Restock batch #2"
              disabled={saving}
              style={inputStyle}
            />
          </label>

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.5rem', marginTop: '0.5rem' }}>
            <button type="button" onClick={onClose} disabled={saving}>Cancel</button>
            <button type="submit" disabled={saving}>
              {saving ? 'Saving...' : 'Save Adjustment'}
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
  background: '#fbfaf7', padding: '1.5rem', borderRadius: '10px', width: '100%', maxWidth: '420px', color: '#4a453f',
};
const inputStyle: React.CSSProperties = {
  display: 'block', width: '100%', padding: '0.5rem', marginTop: '0.25rem',
  border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box',
};
const errorBoxStyle: React.CSSProperties = {
  background: '#fef2f2', border: '1px solid #ef4444', color: '#b91c1c',
  padding: '0.75rem', borderRadius: '6px', marginBottom: '0.75rem', fontSize: '0.9rem',
};