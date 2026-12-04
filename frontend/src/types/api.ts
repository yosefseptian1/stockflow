export type ProductFilter = 'all' | 'active' | 'inactive' | 'low_stock';
export type MovementType = 'in' | 'out';
export type OrderStatus = 'CREATED' | 'CANCELLED';

export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  last_movement_at?: string | null;
  created_at?: string;
}

export interface CreateProductRequest {
  sku: string;
  name: string;
  price: number;
  stock?: number;
  is_active?: boolean;
}

export interface UpdateProductRequest {
  sku?: string;
  name: string;
  price: number;
  is_active: boolean;
}

export interface AdjustStockRequest {
  type: MovementType;
  qty: number;
  note?: string;
}

export interface StockMovement {
  id: number;
  product_id: number;
  type: MovementType;
  qty: number;
  note?: string | null;
  created_at: string;
}

export interface SalesOrderItemInput {
  sku: string;
  qty: number;
}

export interface CreateOrderRequest {
  customer: string;
  items: SalesOrderItemInput[];
}

export interface SalesOrderItem {
  id: number;
  order_id: number;
  sku: string;
  qty: number;
  unit_price: number;
}

export interface SalesOrder {
  id: number;
  customer: string;
  status: OrderStatus;
  total: number;
  created_at: string;
  cancelled_at: string | null;
  items: SalesOrderItem[];
}

export interface ApiSuccessResponse<T> {
  message: string;
  data: T;
}

export interface ApiErrorDetail {
  code?: 'INSUFFICIENT_STOCK' | 'PRODUCT_NOT_FOUND' | string;
  sku?: string;
  available?: number;
}

export interface ApiErrorEnvelope {
  message?: string;
  error?: ApiErrorDetail;
}