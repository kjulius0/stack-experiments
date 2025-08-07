import { Configuration, AuthApi, ChatApi } from './index'

// Centralized API configuration
const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8000'

// Shared configuration instance
export const apiConfig = new Configuration({
  basePath: API_BASE_URL,
})

// Pre-configured API clients
export const authApi = new AuthApi(apiConfig)
export const chatApi = new ChatApi(apiConfig)

// Export base URL for cases where raw fetch might still be needed
export const API_URL = API_BASE_URL

// Helper to create authenticated configuration with token
export const createAuthenticatedConfig = (token: string): Configuration => {
  return new Configuration({
    basePath: API_BASE_URL,
    apiKey: `Bearer ${token}`,
  })
}

// Helper to create authenticated ChatApi instance
export const createAuthenticatedChatApi = (token: string): ChatApi => {
  return new ChatApi(createAuthenticatedConfig(token))
}