import { apiRequest } from './client';
import type {
  AdjustStockRequest,
  ApiSuccessResponse,
  CreateOrderRequest,
  CreateProductRequest,
  Product,
  ProductFilter,
  SalesOrder,
  StockMovement,
  UpdateProductRequest,
} from '../types/api';

function unwrapData<T>(res: ApiSuccessResponse<T> | T): T {
  if (res && typeof res === 'object' && 'data' in res) {
    return (res as ApiSuccessResponse<T>).data;
  }
  return res as T;
}

export const stockflowApi = {
  listProducts(params?: { search?: string; filter?: ProductFilter }): Promise<Product[]> {
    const query = new URLSearchParams();
    if (params?.search?.trim()) query.set('search', params.search.trim());
    if (params?.filter && params.filter !== 'all') query.set('filter', params.filter);

    const qs = query.toString();
    const url = qs ? `/api/products?${qs}` : '/api/products';

    return apiRequest<
      ApiSuccessResponse<Product[] | { data?: Product[] | null }> | Product[] | { data?: Product[] | null }
    >(url).then((res) => {
      const payload = unwrapData(res);
      if (Array.isArray(payload)) return payload;
      if (payload && Array.isArray(payload.data)) return payload.data;
      return [];
    });
  },

  createProduct(payload: CreateProductRequest): Promise<Product> {
    return apiRequest<ApiSuccessResponse<Product> | Product>('/api/products', {
      method: 'POST',
      body: JSON.stringify(payload),
    }).then(unwrapData);
  },

  insertStockProduct(productId: number, payload: AdjustStockRequest): Promise<Product> {
    return apiRequest<ApiSuccessResponse<Product> | Product>(
      `/api/products/${productId}/stock`,
      {
        method: 'POST',
        body: JSON.stringify(payload),
      }
    ).then(unwrapData);
  },

  updateProduct(productId: number, payload: UpdateProductRequest): Promise<Product> {
    return apiRequest<ApiSuccessResponse<Product> | Product>(`/api/products/${productId}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }).then(unwrapData);
  },

  deleteProduct(productId: number): Promise<void> {
    return apiRequest<unknown>(`/api/products/${productId}`, {
      method: 'DELETE',
    }).then(() => undefined);
  },

  listMovementProducts(productId: number): Promise<StockMovement[]> {
    return apiRequest<ApiSuccessResponse<StockMovement[]> | StockMovement[]>(
      `/api/products/${productId}/movements`
    ).then((res) => unwrapData(res) ?? []);
  },

  insertSalesOrder(payload: CreateOrderRequest): Promise<SalesOrder> {
    return apiRequest<ApiSuccessResponse<SalesOrder> | SalesOrder>('/api/orders', {
      method: 'POST',
      body: JSON.stringify(payload),
    }).then(unwrapData);
  },

  cancelOrderSales(orderId: number): Promise<SalesOrder> {
    return apiRequest<ApiSuccessResponse<SalesOrder> | SalesOrder>(
      `/api/orders/${orderId}/cancel`,
      {
        method: 'POST',
      }
    ).then(unwrapData);
  },

  detailSalesOrder(orderId: number): Promise<SalesOrder> {
    return apiRequest<ApiSuccessResponse<SalesOrder> | SalesOrder>(
      `/api/orders/${orderId}`
    ).then(unwrapData);
  },
};