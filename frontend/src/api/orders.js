import apiClient from "./client";

export async function createOrder(productId, quantity) {
  const response = await apiClient.post("/orders", {
    productId,
    quantity,
  });

  return response.data;
}

export async function getOrderById(id) {
  const response = await apiClient.get(`/orders/${id}`);

  return response.data;
}