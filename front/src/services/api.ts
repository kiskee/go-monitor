const API_BASE_URL = "http://localhost:8080";

class ApiService {
  private getAuthHeaders(): HeadersInit {
    const token = localStorage.getItem("token");
    return {
      "Content-Type": "application/json",
      ...(token && { Authorization: `Bearer ${token}` }),
    };
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers: {
        ...this.getAuthHeaders(),
        ...options.headers,
      },
    });

    const data = await response.json();

    if (!data.success) {
      throw new Error(data.error || "API Error");
    }

    return data.data;
  }

  // Auth methods
  async login(username: string, password: string) {
    const data = await this.request<{ token: string; user: any }>(
      "/auth/login",
      {
        method: "POST",
        body: JSON.stringify({ username, password }),
      }
    );

    localStorage.setItem("token", data.token);
    localStorage.setItem("user", JSON.stringify(data.user));

    return data;
  }

  async register(username: string, email: string, password: string) {
    await this.request<any>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ username, email, password }),
    });

    // After registration, login automatically
    return this.login(username, password);
  }

  logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  }

  // Health monitoring methods
  async getHealthStatus() {
    return this.request("/health");
  }

  async getEndpoints() {
    return this.request("/endpoints");
  }

  async addEndpoint(endpoint: any) {
    return this.request("/endpoints", {
      method: "POST",
      body: JSON.stringify(endpoint),
    });
  }

  async deleteEndpoint(id: string) {
    return this.request(`/endpoints/${id}`, {
      method: "DELETE",
    });
  }

  // Public methods (no auth required)
  async getPublicHealth() {
    return this.request("/public/health");
  }

  async getPublicEndpoints() {
    return this.request("/public/endpoints");
  }

  // User management
  getStoredUser() {
    const user = localStorage.getItem("user");
    return user ? JSON.parse(user) : null;
  }

  getStoredToken() {
    return localStorage.getItem("token");
  }

  isAuthenticated() {
    return !!this.getStoredToken();
  }
}

export const apiService = new ApiService();
