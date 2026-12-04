import { useCallback, useEffect, useState } from 'react';
import { ApiClientError } from './services/client';
import { stockflowApi } from './services/endpoints';
import { AdjustStockModal } from '../src/components/AdjustStokModal';
import { CreateOrderModal } from './components/CreateOrderModal';
import { MovementHistoryModal } from './components/MovementHistoryModal';
import { OrderDetailModal } from './components/OrderDetailModal';
import { ProductFormModal } from './components/ProductFormModal';
import { SummaryCards } from './components/SummaryCards';
import { useDebounce } from './hooks/useDebounce';
import type { Product, ProductFilter, SalesOrder } from './types/api';
import { formatRelativeTime, formatRupiah } from './utils/format';

export function App() {
  const [allProducts, setAllProducts] = useState<Product[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [searchInput, setSearchInput] = useState('');
  const [filter, setFilter] = useState<ProductFilter>('all');
  const debouncedSearch = useDebounce(searchInput, 300);

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const [showCreateProduct, setShowCreateProduct] = useState(false);
  const [editTarget, setEditTarget] = useState<Product | null>(null);
  const [adjustTarget, setAdjustTarget] = useState<Product | null>(null);
  const [movementTarget, setMovementTarget] = useState<Product | null>(null);

  const [showCreateOrder, setShowCreateOrder] = useState(false);
  const [recentOrders, setRecentOrders] = useState<SalesOrder[]>([]);
  const [selectedOrderId, setSelectedOrderId] = useState<number | null>(null);
  const [lookupOrderId, setLookupOrderId] = useState('');

  const fetchDashboard = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [unfiltered, filtered] = await Promise.all([
        stockflowApi.listProducts({}),
        stockflowApi.listProducts({ search: debouncedSearch, filter }),
      ]);
      setAllProducts(unfiltered);
      setProducts(filtered);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load products.');
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, filter]);

  useEffect(() => {
    void fetchDashboard();
  }, [fetchDashboard]);

  const handleDeleteProduct = async (product: Product) => {
    const confirmed = window.confirm(`Delete product ${product.sku} (${product.name})?`);
    if (!confirmed) return;

    setActionError(null);
    try {
      await stockflowApi.deleteProduct(product.id);
      await fetchDashboard();
    } catch (err) {
      setActionError(err instanceof ApiClientError ? err.message : 'Failed to delete product.');
    }
  };

  const filterTabs: { key: ProductFilter; label: string }[] = [
    { key: 'all', label: 'All' },
    { key: 'active', label: 'Active' },
    { key: 'inactive', label: 'Inactive' },
    { key: 'low_stock', label: 'Low stock (≤ 10)' },
  ];

  return (
    <div style={{ maxWidth: '1160px', margin: '0 auto', padding: '1.75rem 1.5rem 3rem', color: '#4a453f' }}>
      <header style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem', flexWrap: 'wrap', gap: '1rem' }}>
        <h1 style={{ margin: 0 }}>StockFlow Inventory</h1>

        <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
          <input
            type="number"
            min={1}
            placeholder="Order ID..."
            value={lookupOrderId}
            onChange={(e) => setLookupOrderId(e.target.value)}
            style={{ width: '110px' }}
          />
          <button
            type="button"
            onClick={() => {
              const id = Number(lookupOrderId);
              if (id > 0) setSelectedOrderId(id);
            }}
          >
            Find Order
          </button>
          <button type="button" onClick={() => setShowCreateProduct(true)}>
            + Add Product
          </button>
          <button type="button" onClick={() => setShowCreateOrder(true)}>
            + Create Sales Order
          </button>
        </div>
      </header>

      <SummaryCards products={allProducts} />

      {actionError && (
        <div role="alert" style={{ background: '#fef2f2', border: '1px solid #ef4444', color: '#b91c1c', padding: '0.75rem', borderRadius: '6px', marginBottom: '1rem' }}>
          {actionError}
        </div>
      )}

      {recentOrders.length > 0 && (
        <div style={{ marginBottom: '1rem', display: 'flex', gap: '0.5rem', alignItems: 'center', flexWrap: 'wrap' }}>
          <span style={{ fontSize: '0.85rem', color: '#475569' }}>Session Orders:</span>
          {recentOrders.map((o) => (
            <button key={o.id} type="button" onClick={() => setSelectedOrderId(o.id)}>
              Order #{o.id} ({o.customer})
            </button>
          ))}
        </div>
      )}

      {/* Search & Filter */}
      <div style={{ display: 'flex', justifyContent: 'space-between', gap: '1rem', marginBottom: '1rem', flexWrap: 'wrap' }}>
        <input
          type="search"
          placeholder="Search by SKU or product name..."
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          style={{ minWidth: '280px' }}
        />

        <div style={{ display: 'flex', gap: '0.4rem' }}>
          {filterTabs.map((tab) => (
            <button
              key={tab.key}
              type="button"
              onClick={() => setFilter(tab.key)}
              style={{
                padding: '0.45rem 0.85rem',
                background: filter === tab.key ? '#e4efe2' : '#fbfaf7',
                color: filter === tab.key ? '#2f4a34' : '#4a453f',
                borderColor: filter === tab.key ? '#b7cbb4' : '#e4ddd3',
              }}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Loading, Error + Retry, Empty, and Data Table States */}
      {loading ? (
        <div role="status" style={{ padding: '3rem', textAlign: 'center', border: '1px solid #e4ddd3', borderRadius: '10px', background: '#fbfaf7' }}>
          Loading products...
        </div>
      ) : error ? (
        <div role="alert" style={{ padding: '2rem', textAlign: 'center', border: '1px solid #fecaca', background: '#fef2f2', borderRadius: '8px' }}>
          <p style={{ color: '#b91c1c', marginBottom: '0.75rem' }}>{error}</p>
          <button type="button" onClick={() => void fetchDashboard()}>
            Retry
          </button>
        </div>
      ) : products.length === 0 ? (
        <div style={{ padding: '3rem', textAlign: 'center', border: '1px solid #e4ddd3', borderRadius: '10px', color: '#6f675f', background: '#fbfaf7' }}>
          No products found.
        </div>
      ) : (
        <div style={{ overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', border: '1px solid #e4ddd3', borderRadius: '10px' }}>
            <thead>
              <tr style={{ background: '#f3efe8', textAlign: 'left', borderBottom: '1px solid #e4ddd3' }}>
                <th style={thStyle}>SKU</th>
                <th style={thStyle}>Name</th>
                <th style={thStyle}>Price</th>
                <th style={thStyle}>Stock</th>
                <th style={thStyle}>Status</th>
                <th style={thStyle}>Last Movement</th>
                <th style={thStyle}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {products.map((product) => (
                <tr key={product.id} style={{ borderBottom: '1px solid #eee8e0' }}>
                  <td style={tdStyle}><code>{product.sku}</code></td>
                  <td style={tdStyle}>{product.name}</td>
                  <td style={tdStyle}>{formatRupiah(product.price)}</td>
                  <td style={{ ...tdStyle, fontWeight: 700, color: product.stock <= 10 ? '#9a4e48' : '#2f2b27' }}>
                    {product.stock}
                  </td>
                  <td style={tdStyle}>
                    <span
                      style={{
                        padding: '0.2rem 0.55rem',
                        borderRadius: '999px',
                        fontSize: '0.8rem',
                        background: product.is_active ? '#e5f0e3' : '#efeae3',
                        color: product.is_active ? '#2f4a34' : '#6f675f',
                      }}
                    >
                      {product.is_active ? 'Active' : 'Inactive'}
                    </span>
                  </td>
                  <td style={tdStyle}>{formatRelativeTime(product.last_movement_at)}</td>
                  <td style={tdStyle}>
                    <div className="row-actions">
                    <button type="button" onClick={() => setAdjustTarget(product)}>
                      Adjust Stock
                    </button>
                    <button type="button" onClick={() => setMovementTarget(product)}>
                      Movements
                    </button>
                    <button type="button" onClick={() => setEditTarget(product)}>
                      Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleDeleteProduct(product)}
                      style={{ color: '#9a4e48', background: '#f8ecea' }}
                    >
                      Delete
                    </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Modals */}
      {showCreateProduct && (
        <ProductFormModal
          onClose={() => setShowCreateProduct(false)}
          onSuccess={fetchDashboard}
        />
      )}

      {editTarget && (
        <ProductFormModal
          existingProduct={editTarget}
          onClose={() => setEditTarget(null)}
          onSuccess={fetchDashboard}
        />
      )}

      {adjustTarget && (
        <AdjustStockModal
          product={adjustTarget}
          onClose={() => setAdjustTarget(null)}
          onSuccess={fetchDashboard}
        />
      )}

      {movementTarget && (
        <MovementHistoryModal
          product={movementTarget}
          onClose={() => setMovementTarget(null)}
        />
      )}

      {showCreateOrder && (
        <CreateOrderModal
          products={allProducts}
          onClose={() => setShowCreateOrder(false)}
          onOrderCreated={async (order) => {
            setRecentOrders((prev) => [order, ...prev.filter((o) => o.id !== order.id)]);
            await fetchDashboard();
          }}
        />
      )}

      {selectedOrderId !== null && (
        <OrderDetailModal
          orderId={selectedOrderId}
          onClose={() => setSelectedOrderId(null)}
          onOrderCancelled={fetchDashboard}
        />
      )}
    </div>
  );
}

const thStyle: React.CSSProperties = {
  padding: '0.7rem 0.75rem',
  whiteSpace: 'nowrap',
  fontWeight: 600,
  fontSize: '0.82rem',
  color: '#6f675f',
};
const tdStyle: React.CSSProperties = { padding: '0.7rem 0.75rem', verticalAlign: 'middle' };

export default App;