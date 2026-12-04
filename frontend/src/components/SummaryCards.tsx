import type { Product } from '../types/api';
import { formatRupiah } from '../utils/format';

interface SummaryCardsProps {
  products: Product[];
}

export function SummaryCards({ products }: SummaryCardsProps) {
  const totalProducts = products.length;
  const activeProducts = products.filter((p) => p.is_active).length;
  const totalStockValue = products.reduce((sum, p) => sum + p.price * p.stock, 0);
  const lowStockCount = products.filter((p) => p.stock <= 10).length;

  const cards = [
    { label: 'Total Products', value: String(totalProducts) },
    { label: 'Active Products', value: String(activeProducts) },
    { label: 'Total Stock Value', value: formatRupiah(totalStockValue) },
    { label: 'Low Stock (≤ 10)', value: String(lowStockCount), warn: lowStockCount > 0 },
  ];

  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(210px, 1fr))', gap: '1rem', marginBottom: '1.5rem' }}>
      {cards.map((card) => (
        <div
          key={card.label}
          style={{
            border: '1px solid #e2e8f0',
            borderRadius: '8px',
            padding: '1rem',
            background: '#fff',
          }}
        >
          <div style={{ fontSize: '0.85rem', color: '#64748b' }}>{card.label}</div>
          <div
            style={{
              fontSize: '1.35rem',
              fontWeight: 700,
              marginTop: '0.3rem',
              color: card.warn ? '#dc2626' : '#0f172a',
            }}
          >
            {card.value}
          </div>
        </div>
      ))}
    </div>
  );
}