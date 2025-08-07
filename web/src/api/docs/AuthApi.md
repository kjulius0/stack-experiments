# AuthApi

All URIs are relative to *http://localhost:8000*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**authMagicLinkPost**](#authmagiclinkpost) | **POST** /auth/magic-link | Generate Magic Link|
|[**authVerifyTokenPost**](#authverifytokenpost) | **POST** /auth/verify-token | Verify Magic Link Token|

# **authMagicLinkPost**
> MainMagicLinkResponse authMagicLinkPost(request)

Generate a magic link for email-based authentication

### Example

```typescript
import {
    AuthApi,
    Configuration,
    MainMagicLinkRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new AuthApi(configuration);

let request: MainMagicLinkRequest; //Magic link request

const { status, data } = await apiInstance.authMagicLinkPost(
    request
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **request** | **MainMagicLinkRequest**| Magic link request | |


### Return type

**MainMagicLinkResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**404** | Not Found |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **authVerifyTokenPost**
> MainVerifyTokenResponse authVerifyTokenPost(request)

Verify a magic link token and return access token with user information

### Example

```typescript
import {
    AuthApi,
    Configuration,
    MainVerifyTokenRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new AuthApi(configuration);

let request: MainVerifyTokenRequest; //Token verification request

const { status, data } = await apiInstance.authVerifyTokenPost(
    request
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **request** | **MainVerifyTokenRequest**| Token verification request | |


### Return type

**MainVerifyTokenResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

