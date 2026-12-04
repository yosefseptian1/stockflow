import { useEffect, useState } from 'react';
import { ApiClientError } from '../services/client';
import { stockflowApi } from '../services/endpoints';
import type { SalesOrder } from '../types/api';
import { formatRupiah } from '../utils/format';

interface OrderDetailModalProps {
  orderId: number;
  onClose: () => void;
  onOrderCancelled: () => Promise<void>;
}

export function OrderDetailModal({ orderId, onClose, onOrderCancelled }: OrderDetailModalProps) {
  const [order, setOrder] = useState<SalesOrder | null>(null);
  const [loading, setLoading] = useState(true);
  const [cancelling, setCancelling] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);

    stockflowApi
      .detailSalesOrder(orderId)
      .then((data) => {
        if (active) setOrder(data);
      })
      .catch((err) => {
        if (active) setError(err instanceof Error ? err.message : 'Failed to load order details.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [orderId]);

  const handleCancelOrder = async () => {
    if (!order) return;
    const confirmed = window.confirm(
      `Cancel Order #${order.id}? All item quantities will be restored to product stock.`
    );
    if (!confirmed) return;

    setCancelling(true);
    setError(null);
    try {
      const updated = await stockflowApi.cancelOrderSales(order.id);
      setOrder((prev) => (prev ? { ...prev, ...updated, items: prev.items } : updated));
      await onOrderCancelled();
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Failed to cancel order.');
    } finally {
      setCancelling(false);
    }
  };

  return (
    <div style={backdropStyle}>
      <div style={modalStyle}>
        <h3>Sales Order Detail #{orderId}</h3>

        {loading && <p>Loading order details...</p>}
        {error && <div role="alert" style={{ color: '#b91c1c', marginBottom: '0.75rem' }}>{error}</div>}

        {order && !loading && (
          <div>
            <p>Customer: <strong>{order.customer}</strong></p>
            <p>
              Status:{' '}
              <span
                style={{
                  padding: '0.2rem 0.55rem',
                  borderRadius: '4px',
                  fontWeight: 600,
                  background: order.status === 'CANCELLED' ? '#fee2e2' : '#dcfce7',
                  color: order.status === 'CANCELLED' ? '#991b1b' : '#166534',
                }}
              >
                {order.status}
              </span>
            </p>

            <table style={{ width: '100%', borderCollapse: 'collapse', margin: '1rem 0' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid #cbd5e1', textAlign: 'left' }}>
                  <th style={{ padding: '0.4rem' }}>SKU</th>
                  <th style={{ padding: '0.4rem' }}>Qty</th>
                  <th style={{ padding: '0.4rem' }}>Unit Price</th>
                  <th style={{ padding: '0.4rem' }}>Subtotal</th>
                </tr>
              </thead>
              <tbody>
                {order.items.map((item) => (
                  <tr key={item.id} style={{ borderBottom: '1px solid #e2e8f0' }}>
                    <td style={{ padding: '0.4rem' }}>{item.sku}</td>
                    <td style={{ padding: '0.4rem' }}>{item.qty}</td>
                    <td style={{ padding: '0.4rem' }}>{formatRupiah(item.unit_price)}</td>
                    <td style={{ padding: '0.4rem' }}>{formatRupiah(item.unit_price * item.qty)}</td>
                  </tr>
                ))}
              </tbody>
            </table>

            <p style={{ textAlign: 'right', fontSize: '1.1rem' }}>
              Total: <strong>{formatRupiah(order.total)}</strong>
            </p>

            <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '1rem' }}>
              {order.status !== 'CANCELLED' ? (
                <button
                  type="button"
                  onClick={handleCancelOrder}
                  disabled={cancelling}
                  style={{ background: '#dc2626', color: '#fff', border: 'none', padding: '0.5rem 0.9rem', borderRadius: '4px' }}
                >
                  {cancelling ? 'Cancelling...' : 'Cancel Order'}
                </button>
              ) : (
                <span />
              )}
              <button type="button" onClick={onClose} disabled={cancelling}>Close</button>
            </div>
          </div>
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
  background: '#fbfaf7', padding: '1.5rem', borderRadius: '10px', width: '100%', maxWidth: '520px', color: '#4a453f',
};