import axios from "axios";

const apiClient = axios.create({
  baseURL:
    import.meta.env.VITE_API_BASE_URL ||
    "http://localhost:8080/api/v1",
  timeout: 15000,
});

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    const apiError = error.response?.data?.error;

    return Promise.reject({
      status: error.response?.status,
      code: apiError?.code || "REQUEST_FAILED",
      message:
        apiError?.message ||
        error.message ||
        "An unexpected error occurred",
    });
  },
);

export default apiClient;