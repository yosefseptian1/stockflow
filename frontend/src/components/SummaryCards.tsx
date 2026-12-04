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
            border: '1px solid #e4ddd3',
            borderRadius: '10px',
            padding: '1rem 1.1rem',
            background: '#fbfaf7',
          }}
        >
          <div style={{ fontSize: '0.85rem', color: '#6f675f' }}>{card.label}</div>
          <div
            style={{
              fontSize: '1.35rem',
              fontWeight: 600,
              marginTop: '0.3rem',
              color: card.warn ? '#9a4e48' : '#2f2b27',
            }}
          >
            {card.value}
          </div>
        </div>
      ))}
    </div>
  );
}