import { Configuration, AuthApi, ChatApi } from './index'

// Centralized API configuration
const API_BASE_URL = 'http://localhost:8000'

// Create singleton configuration that can be updated
class ApiConfigManager {
    private configuration: Configuration
    private _authApi: AuthApi
    private _chatApi: ChatApi

    constructor() {
        this.configuration = new Configuration({
            basePath: API_BASE_URL,
        })

        // Create singleton API client instances
        this._authApi = new AuthApi(this.configuration)
        this._chatApi = new ChatApi(this.configuration)
    }

    // Update authentication for all clients
    setAuthToken(token: string | null) {
        this.configuration.apiKey = token ? `Bearer ${token}` : undefined
    }

    // Get singleton clients
    get authApi(): AuthApi {
        return this._authApi
    }

    get chatApi(): ChatApi {
        return this._chatApi
    }

    get config(): Configuration {
        return this.configuration
    }
}

// Create singleton instance
const apiManager = new ApiConfigManager()

// Export singleton API clients
export const authApi = apiManager.authApi
export const chatApi = apiManager.chatApi

// Export authentication management
export const setAuthToken = (token: string | null) => {
    apiManager.setAuthToken(token)
}

// Export configuration for streaming
export const getApiConfig = () => apiManager.config

// Export base URL for reference
export const API_URL = API_BASE_URL

// Generic streaming endpoint caller
import { ChatApiAxiosParamCreator } from './index'
import { createStreamingCall, type StreamingHandler } from './streaming'
import type { RequestArgs } from './streaming'

export const Endpoints = ChatApiAxiosParamCreator(apiManager.config)
// For other APIs, add: export const OtherEndpoints = OtherApiAxiosParamCreator(apiManager.config)

// Generic function to call any streaming endpoint
export async function callStreamingEndpoint<TParams extends any[]>(
    paramCreator: (...args: TParams) => Promise<RequestArgs>,
    handlers: StreamingHandler,
    ...params: TParams
): Promise<void> {
    const streamCall = createStreamingCall(paramCreator)
    return streamCall(...params, handlers)
}

