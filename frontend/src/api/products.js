import apiClient from "./client";

export async function getProducts(filters = {}) {
  const response = await apiClient.get("/products", {
    params: {
      query: filters.query || undefined,
      sku: filters.sku || undefined,
      category: filters.category || undefined,
    },
  });

  return response.data;
}

export async function getProductById(id) {
  const response = await apiClient.get(`/products/${id}`);

  return response.data;
}

export async function createProduct(product) {
  const response = await apiClient.post("/products", product);

  return response.data;
}

export async function updateProduct(id, product) {
  const response = await apiClient.put(`/products/${id}`, product);

  return response.data;
}

export async function deleteProduct(id) {
  await apiClient.delete(`/products/${id}`);
}

export async function importProducts(file) {
  const formData = new FormData();
  formData.append("file", file);

  const response = await apiClient.post("/products/import", formData);

  return response.data;
}