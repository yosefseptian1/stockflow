import { useEffect, useState } from 'react';
import { stockflowApi } from '../services/endpoints';
import type { Product, StockMovement } from '../types/api';

interface MovementHistoryModalProps {
  product: Product;
  onClose: () => void;
}

export function MovementHistoryModal({ product, onClose }: MovementHistoryModalProps) {
  const [movements, setMovements] = useState<StockMovement[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    stockflowApi
      .listMovementProducts(product.id)
      .then((rows) => {
        if (active) setMovements(rows);
      })
      .catch((err) => {
        if (active) setError(err instanceof Error ? err.message : 'Failed to load movements.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [product.id]);

  return (
    <div style={backdropStyle}>
      <div style={modalStyle}>
        <h3>Stock Movements — {product.sku} ({product.name})</h3>

        {loading && <p>Loading movement history...</p>}
        {error && <div role="alert" style={{ color: '#b91c1c' }}>{error}</div>}

        {!loading && !error && movements.length === 0 && (
          <p style={{ color: '#64748b' }}>No stock movements recorded for this product.</p>
        )}

        {!loading && !error && movements.length > 0 && (
          <table style={{ width: '100%', borderCollapse: 'collapse', marginTop: '0.75rem' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid #cbd5e1', textAlign: 'left' }}>
                <th style={{ padding: '0.5rem' }}>Direction</th>
                <th style={{ padding: '0.5rem' }}>Qty</th>
                <th style={{ padding: '0.5rem' }}>Note</th>
                <th style={{ padding: '0.5rem' }}>Date</th>
              </tr>
            </thead>
            <tbody>
              {movements.map((m) => (
                <tr key={m.id} style={{ borderBottom: '1px solid #e2e8f0' }}>
                  <td style={{ padding: '0.5rem', fontWeight: 600, color: m.type === 'in' ? '#166534' : '#b91c1c' }}>
                    {m.type === 'in' ? '+ IN' : '- OUT'}
                  </td>
                  <td style={{ padding: '0.5rem' }}>{m.qty}</td>
                  <td style={{ padding: '0.5rem' }}>{m.note || '-'}</td>
                  <td style={{ padding: '0.5rem', fontSize: '0.85rem' }}>
                    {new Date(m.created_at).toLocaleString('id-ID')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}

        <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: '1rem' }}>
          <button type="button" onClick={onClose}>Close</button>
        </div>
      </div>
    </div>
  );
}

const backdropStyle: React.CSSProperties = {
  position: 'fixed', inset: 0, background: 'rgba(15,23,42,0.45)',
  display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50,
};
const modalStyle: React.CSSProperties = {
  background: '#fbfaf7', padding: '1.5rem', borderRadius: '10px', width: '100%', maxWidth: '560px', color: '#4a453f',
  maxHeight: '80vh', overflowY: 'auto',
};