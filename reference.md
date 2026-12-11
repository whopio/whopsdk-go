# Reference
## AccessTokens
<details><summary><code>client.AccessTokens.Create(request) -> *whopsdk.AccessToken</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a short-lived access token for Whop's web and mobile embedded components. With API key authentication, pass `account_id` or `user_id`; with OAuth, the token is issued for the OAuth user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAccessTokensRequest{}
client.AccessTokens.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company to generate the token for, starting with 'biz_'. The API key must have permission to access this company.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — The expiration timestamp for the access token. Defaults to 1 hour from now, with a maximum of 3 hours.
    
</dd>
</dl>

<dl>
<dd>

**scopedActions:** `[]string` — An array of permission scopes to grant to the access token. If empty or omitted, all permissions from the authenticating credential are inherited. Must be a subset of the credential's permissions.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The unique identifier of the user to generate the token for, starting with 'user_'. The API key must have permission to access this user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AccessTokens.Identity(request) -> *whopsdk.IdentityAccessTokensResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a short-lived OIDC identity token for the app, account, or user that owns your API key, or for the user of your OAuth token. Send it to a service outside Whop to prove who is calling, with no shared secret. The `runtime` claim says where your code runs. It is `whop` when your app's server on Whop hosting created the token, and `external` for any other credential. A `whop` token also has `env`, which is `production` for the live build and `preview` for any other build, and `app_build_id`, the build that runs. The `sub` claim joins these as `key:value` segments, from the runtime to the environment. An app on Whop hosting gets `runtime:whop:account:biz_xxxxxxxxxxxxx:app:app_xxxxxxxxxxxxx:env:production`. The same app's API key used anywhere else gets `runtime:external:account:biz_xxxxxxxxxxxxx:app:app_xxxxxxxxxxxxx`. An account API key gets `runtime:external:account:biz_xxxxxxxxxxxxx`, and a user API key gets `runtime:external:user:user_xxxxxxxxxxxxx`. A service that matches a subject by prefix must end the prefix on a full segment and its `:`. An OAuth token gets `runtime:external:client:app_xxxxxxxxxxxxx:client_type:public:user:user_xxxxxxxxxxxxx`, and the token needs the `identity_token:create` scope. Its `client_id` claim is the app that the user approved. Its `client_type` claim is `confidential` when that app has a client secret, and `public` when it has none. A `public` app cannot prove that it made the request, so its `client_id` shows only which app the user approved. A service must accept a token with a `client_id` only from an app that it trusts. The `account_id`, `app_id`, `user_id`, `client_id` and `client_type` claims carry the same values one by one. The `typ` claim is always `identity`, which no other Whop token carries. The `api_key_id` claim is the API key that created the token, and a token from an OAuth token has none. To prove what your credential can reach, send `resource_id` and `permissions`. Whop checks that your credential holds each permission on that resource, as `GET /permissions` reports. The token then has the `resource_id` and `permissions` claims. An OAuth token proves only the permissions that its own scopes cover. These two claims do not change the `sub` claim, and a token without them proves no access. The `iss` claim is `https://api.whop.com`, and the service finds the signing keys through `https://api.whop.com/.well-known/openid-configuration`. Your app's server on Whop hosting can call this endpoint with no key of its own. A session or a token created from an API key cannot create an identity token.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.IdentityAccessTokensRequest{
    Audience: "https://database.example.com",
}
client.AccessTokens.Identity(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**audience:** `string` — The service that verifies the token, as that service names itself. It becomes the `aud` claim. The service must reject a token with another audience. It must be a URL or a hostname, such as `https://database.example.com` or `sts.amazonaws.com`.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `[]string` — The permissions that the token lists in its `permissions` claim, such as `stats:read`. Your credential must hold each one on `resource_id`. Send it together with `resource_id`.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `*string` — The resource that the token names in its `resource_id` claim: an account (`biz_`), product (`prod_`), experience (`exp_`), or app (`app_`). Send it together with `permissions`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AccountLinks
<details><summary><code>client.AccountLinks.Create(request) -> *whopsdk.AccountLink</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates a URL that sends a sub-merchant to a hosted Whop page, such as the payouts dashboard or the KYC onboarding flow. Requires an API key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAccountLinksRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    RefreshURL: "refresh_url",
    ReturnURL: "return_url",
    UseCase: whopsdk.AccountLinkUseCasesAccountOnboarding,
}
client.AccountLinks.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to generate the link for, starting with 'biz_'. Must be a sub-merchant of the API key's company.
    
</dd>
</dl>

<dl>
<dd>

**refreshURL:** `string` — The URL to redirect the user to if the session expires and needs to be re-authenticated, such as 'https://example.com/refresh'.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `string` — The URL to redirect the user to when they want to return to your site, such as 'https://example.com/return'.
    
</dd>
</dl>

<dl>
<dd>

**useCase:** `whopsdk.AccountLinkUseCases` — The purpose of the account link, such as hosted payouts portal or hosted KYC onboarding.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts
<details><summary><code>client.Accounts.List() -> *whopsdk.ListAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists accounts visible to the credential. User tokens return the user's business accounts; Account API keys return the requesting account and its subaccounts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAccountsRequest{}
client.Accounts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAccountsRequestOrder` — The field to sort accounts by. `volume` and `dispute_rate` require `stats:read` on the parent account, and `dispute_rate` requires `parent_account_id`.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAccountsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAccountsRequestStatus` — Return only accounts with this status: `active` (includes accounts that have not entered payments review) or `suspended`.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Free-text filter on account title or ID. `%` and `_` match literally.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Return only accounts created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Return only accounts created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Return only the subaccount with this `external_id`, matched exactly and case-sensitively. End it with `%` to return every subaccount whose `external_id` starts with the text before it, such as `shopline:%`. `%` is accepted only at the end, because anywhere else it would scan all your subaccounts. `_` always matches literally.
    
</dd>
</dl>

<dl>
<dd>

**volumeMin:** `*float64` — Return only accounts whose lifetime USD volume is at least this value. Requires `stats:read` on the parent account.
    
</dd>
</dl>

<dl>
<dd>

**volumeMax:** `*float64` — Return only accounts whose lifetime USD volume is at most this value. Requires `stats:read` on the parent account.
    
</dd>
</dl>

<dl>
<dd>

**parentAccountID:** `*string` — For platforms: the parent account ID whose direct subaccounts to return. Requires `payout:account:read` on the parent account.
    
</dd>
</dl>

<dl>
<dd>

**ownerID:** `*string` — Return only accounts owned by this user (`user_...`), the account's `owner`. Cannot be combined with `parent_account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Create(request) -> *whopsdk.Account</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an account. User tokens create business accounts; Account API keys create subaccounts. Tax fields (`tax_remitted_by`, `tax_type`, `product_tax_code_id`, `business_address`, `tax_identifiers`) are configured with Update Account, not at creation.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAccountsRequest{}
client.Accounts.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**affiliateCode:** `*string` — A saved partner referral link code for this new business account. An existing primary user referral takes priority. Used with user tokens creating top-level accounts.
    
</dd>
</dl>

<dl>
<dd>

**blueprintID:** `*string` — The blueprint App ID, prefixed `app_`. Creates a hosted website for the account and queues its deployment asynchronously; the Account response does not report deployment completion.
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — The ISO 3166-1 alpha-2 country code where the account's business is located (e.g. `US`). Defaults to the parent account's country for subaccounts.
    
</dd>
</dl>

<dl>
<dd>

**disputeFighterEnabled:** `*bool` — Whether Whop assembles and files dispute evidence for this account. Enabling it opts into the success fee charged on disputes it wins. Requires payment:dispute. Omit to preserve the existing setting or creation default.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — The email address of the account owner. Required when creating a subaccount.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your platform's own identifier for this subaccount, such as your user or store ID. Unique among your subaccounts: creating a second account with the same `external_id` and a different `email` returns a 409, unless `reassign_external_id` is `true`. Retrying with the same `email` and `external_id` returns the existing account. Subaccounts only.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Arbitrary key/value metadata to store on the account. When `external_id` is not sent, an `external_id` key here sets `external_id` and follows its rules. It must be unique among your subaccounts unless `reassign_external_id` is `true`. It stays in `metadata` as sent. Changing it later does not change `external_id`.
    
</dd>
</dl>

<dl>
<dd>

**orchestrationEnabled:** `*bool` — Whether payment orchestration is enabled for this account. Requires payout:account:update. Omit to preserve the existing setting or creation default.
    
</dd>
</dl>

<dl>
<dd>

**reassignExternalID:** `*bool` — Pass `true` to move `external_id` to the new subaccount when another of your subaccounts already has it. Without it, that request returns a 409. The subaccount that had it is not deleted. It stays active with `external_id` set to `null`, and its `metadata` is unchanged. Requires `external_id`. Also requires the `company:update` permission on your platform account, in addition to `company:create_child`. Ignored when the same `email` already has the `external_id`, which returns that account.
    
</dd>
</dl>

<dl>
<dd>

**sendCustomerEmails:** `*bool` — Whether Whop sends transactional emails to customers on behalf of the subaccount.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the account. Defaults to `external_id` or the owner's email when omitted.
    
</dd>
</dl>

<dl>
<dd>

**verificationIDs:** `[]string` — IDs of `approved` verifications to reuse on the new account, each prefixed `idpf_`. Send at most one `individual` verification and one `business` verification. Each one becomes the account's current verification for its kind, and its payout account carries across. A user token can reuse the verifications that user started. Requires the `identity:write` permission. It cannot be set when creating a subaccount.
    
</dd>
</dl>

<dl>
<dd>

**website:** `*string` — The account's business website, as an `http` or `https` URL of at most 255 characters. Also added to the account's `social_links` as a `website` entry.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Me() -> *whopsdk.Account</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the account associated with the current Account API key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MeAccountsRequest{}
client.Accounts.Me(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeTrading:** `*bool` — Also return the trading account under `trading`: its address, a snapshot of its margin and open positions, and its Hyperliquid WebSocket subscriptions. Requires crypto_wallet:trade:read, crypto_wallet:trade, or crypto_wallet:manage permission and an Ethereum wallet. Otherwise `trading` is `null`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Search() -> *whopsdk.SearchAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Finds accounts by name among the accounts the credential can list. Support searches cover every account and return only the 50 best matches.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SearchAccountsRequest{
    Query: "query",
}
client.Accounts.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**query:** `string` — The account name to search for.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.SearchAccountsRequestOrder` — Sort field. Without it, support searches return the best match first and other searches return the newest account first.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.SearchAccountsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Retrieve(ID) -> *whopsdk.Account</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an account visible to the credential by ID or public route, including its crypto wallet.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAccountsRequest{
    ID: "id",
}
client.Accounts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Account ID, prefixed `biz_`, its public route, or `me` for the account associated with the current Account API key. User tokens have no single account, so they cannot use `me`.
    
</dd>
</dl>

<dl>
<dd>

**includeTrading:** `*bool` — Also return the trading account under `trading`: its address, a snapshot of its margin and open positions, and its Hyperliquid WebSocket subscriptions. Requires crypto_wallet:trade:read, crypto_wallet:trade, or crypto_wallet:manage permission and an Ethereum wallet. Otherwise `trading` is `null`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Delete(ID) -> *whopsdk.DeleteAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a subaccount directly owned by the authenticated platform account. The account must have no settled, pending, or reserved balance in any currency and no active, trialing, or past-due memberships. The account stops resolving immediately, and its products, plans, and team access are removed in the background; payment history is retained. Deletion cannot be undone through the API. This cannot delete the platform account itself or an account owned by another platform.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAccountsRequest{
    ID: "id",
}
client.Accounts.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Subaccount ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Update(ID, request) -> *whopsdk.Account</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an account. User tokens can update business accounts; Account API keys can update subaccounts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAccountsRequest{
    ID: "id",
}
client.Accounts.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Account ID, prefixed `biz_`. The reserved id `me` resolves to the requesting account, which an Account API key cannot edit.
    
</dd>
</dl>

<dl>
<dd>

**affiliateApplicationRequired:** `*bool` — Whether prospective affiliates must submit an application before promoting this account.
    
</dd>
</dl>

<dl>
<dd>

**affiliateInstructions:** `*string` — Guidelines shown to affiliates promoting this account.
    
</dd>
</dl>

<dl>
<dd>

**bannerImage:** `*whopsdk.UpdateAccountsRequestBannerImage` — Account banner image, used as the cover photo when creating a Whop-managed Facebook page. Image files up to 10 MB, except `image/gif`. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file).
    
</dd>
</dl>

<dl>
<dd>

**businessAddress:** `*whopsdk.UpdateAccountsRequestBusinessAddress` — Account business address used to calculate tax. A complete address in a supported country is required when `tax_remitted_by` is `self`.
    
</dd>
</dl>

<dl>
<dd>

**businessName:** `*string` — The legal business name used with the account's tax address.
    
</dd>
</dl>

<dl>
<dd>

**cancellationPolicy:** `*whopsdk.UpdateAccountsRequestCancellationPolicy` — The account's cancellation policy document. Attached to new disputes as the cancellation policy evidence, with the terms of service as the fallback. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**collectVatID:** `*bool` — The account's saved preference for offering optional buyer VAT/tax ID entry. Checkouts where Whop collects and remits tax offer entry automatically, regardless of this preference. Does not require a VAT ID to purchase.
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — Country where the account is located.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Account promotional description. When creating a Whop-managed Facebook page, it is truncated to 155 characters and used as the About text.
    
</dd>
</dl>

<dl>
<dd>

**disputeFighterEnabled:** `*bool` — Whether Whop assembles and files dispute evidence for this account. Enabling it opts into the success fee charged on disputes it wins. Requires payment:dispute. Omit to preserve the existing setting or creation default.
    
</dd>
</dl>

<dl>
<dd>

**eula:** `*whopsdk.UpdateAccountsRequestEula` — The account's end-user license agreement document. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your platform's own identifier for this subaccount. It must be unique among your subaccounts, and a duplicate returns a 409. Only the parent account can set it. Pass `null` to clear.
    
</dd>
</dl>

<dl>
<dd>

**featuredAffiliateProductID:** `*string` — The ID of the product to feature for affiliates. Pass `null` to clear.
    
</dd>
</dl>

<dl>
<dd>

**homePreferences:** `[]whopsdk.UpdateAccountsRequestHomePreferencesItem` — Public account home page preferences.
    
</dd>
</dl>

<dl>
<dd>

**invoicePrefix:** `*string` — Prefix used for account invoices.
    
</dd>
</dl>

<dl>
<dd>

**logo:** `*whopsdk.UpdateAccountsRequestLogo` — Account logo, used as the profile picture when creating a Whop-managed Facebook page. Image files up to 5 MB. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file).
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Arbitrary key/value metadata to store on the account.
    
</dd>
</dl>

<dl>
<dd>

**onboardingType:** `*whopsdk.UpdateAccountsRequestOnboardingType` — The type of onboarding the account has completed.
    
</dd>
</dl>

<dl>
<dd>

**opengraphImage:** `*whopsdk.UpdateAccountsRequestOpengraphImage` — Open Graph preview media used when the account is shared. Image and video files up to 5 MB. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file).
    
</dd>
</dl>

<dl>
<dd>

**opengraphImageVariant:** `*whopsdk.UpdateAccountsRequestOpengraphImageVariant` — The account Open Graph image variant.
    
</dd>
</dl>

<dl>
<dd>

**orchestrationEnabled:** `*bool` — Whether payment orchestration is enabled for this account. Requires payout:account:update. Omit to preserve the existing setting or creation default.
    
</dd>
</dl>

<dl>
<dd>

**otherBusinessDescription:** `*string` — The description of the business type when business_type is other.
    
</dd>
</dl>

<dl>
<dd>

**otherIndustryDescription:** `*string` — The description of the industry type when industry_type is other.
    
</dd>
</dl>

<dl>
<dd>

**paymentControls:** `*whopsdk.UpdateAccountsRequestPaymentControls` — Payment controls to change. Only `resolution_center_auto_refund` can change. Whop ignores the other fields, so you can send back the object from `GET`. Requires the `payment:resolution_center` and `company:balance:read` scopes.
    
</dd>
</dl>

<dl>
<dd>

**privacyPolicy:** `*whopsdk.UpdateAccountsRequestPrivacyPolicy` — The account's privacy policy document. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**productTaxCodeID:** `*string` — Tax code ID, prefixed `ptc_`, or a tax code such as `SOFTWARE_B2B`. Whop uses it only on direct sales when the account's `tax_remitted_by` is `self`. Send `null` to remove the code. See [Product Tax Codes](/api-reference/products/tax-codes).
    
</dd>
</dl>

<dl>
<dd>

**require2Fa:** `*bool` — Whether the account requires authorized users to have two-factor authentication enabled.
    
</dd>
</dl>

<dl>
<dd>

**returnPolicy:** `*whopsdk.UpdateAccountsRequestReturnPolicy` — The account's return and refund policy document. Attached to new disputes as the refund policy evidence, with the terms of service as the fallback. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**route:** `*string` — The unique URL slug for the account.
    
</dd>
</dl>

<dl>
<dd>

**sendCustomerEmails:** `*bool` — Whether Whop sends transactional emails to customers on behalf of this account.
    
</dd>
</dl>

<dl>
<dd>

**shippingPolicy:** `*whopsdk.UpdateAccountsRequestShippingPolicy` — The account's shipping policy document. Sent with physical-goods dispute evidence. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**showJoinedWhops:** `*bool` — Whether the account appears in joined whops on other accounts.
    
</dd>
</dl>

<dl>
<dd>

**showReviewsDtc:** `*bool` — Whether reviews are displayed on direct-to-consumer product pages.
    
</dd>
</dl>

<dl>
<dd>

**showUserDirectory:** `*bool` — Whether the account shows users in the user directory.
    
</dd>
</dl>

<dl>
<dd>

**socialLinks:** `[]map[string]any` — The full list of social links to display for the account.
    
</dd>
</dl>

<dl>
<dd>

**statementDescriptor:** `*string` — The text on buyers' card statements for this account's payments. It must be 5 to 22 characters with at least one letter, using only A-Z and 0-9 after any `WHOP*` prefix. It must start with `WHOP*` while Whop is the merchant of record. Once the account has switched to being its own merchant of record (`merchant_of_record` in account preferences), it can be set without the prefix. `null` clears it. Requires the `payout:account:update` scope.
    
</dd>
</dl>

<dl>
<dd>

**storePageConfig:** `*whopsdk.UpdateAccountsRequestStorePageConfig` — Account store page display configuration.
    
</dd>
</dl>

<dl>
<dd>

**targetAudience:** `*string` — The target audience for this account.
    
</dd>
</dl>

<dl>
<dd>

**taxCollectionEnabledStates:** `[]whopsdk.UpdateAccountsRequestTaxCollectionEnabledStatesItem` — US state codes (50 states plus `DC`) where the account collects tax. Replaces the full set on update. Only settable when `tax_remitted_by` is `self`.
    
</dd>
</dl>

<dl>
<dd>

**taxIdentifiers:** `[]*whopsdk.UpdateAccountsRequestTaxIdentifiersItem` — Tax IDs to add to the account, or to replace when the account already has one of that type. When `tax_remitted_by` is `self`, tax outside the US is calculated and collected only in the countries where the account has a tax ID. US collection follows `tax_collection_enabled_states`.
    
</dd>
</dl>

<dl>
<dd>

**taxRemittedBy:** `*whopsdk.UpdateAccountsRequestTaxRemittedBy` — Determines whether Whop or the account calculates and remits tax. The account must provide a supported-country business address when it self-remits.
    
</dd>
</dl>

<dl>
<dd>

**taxType:** `*whopsdk.UpdateAccountsRequestTaxType` — Determines whether tax is included in the listed price or added at checkout.
    
</dd>
</dl>

<dl>
<dd>

**termsOfService:** `*whopsdk.UpdateAccountsRequestTermsOfService` — The account's terms of service document. Attached to new disputes as the cancellation policy evidence when no cancellation policy is set. PDF only. Pass a JSON object containing an `id` from [Create File](/api-reference/files/create-file), or `null` to remove it.
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.UpdateAccountsRequestThreeDsLevel` — 3D Secure behavior for supported on-session card payments. `mandate_challenge` requires a 3DS challenge before payment processing; `mandate_if_required` mandates a challenge only when the payment processor requires it; `frictionless_if_required` uses the regular frictionless 3DS flow. Payments of $1,000 or more use `mandate_if_required` unless `mandate_challenge` is selected. Risk and authentication recovery requirements can override the preference. `null` uses the standard checkout flow.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the account.
    
</dd>
</dl>

<dl>
<dd>

**useLogoAsOpengraphImageFallback:** `*bool` — Whether the account uses its logo as the fallback Open Graph image.
    
</dd>
</dl>

<dl>
<dd>

**website:** `*string` — The account's business website, as an `http` or `https` URL of at most 255 characters. Also added to the account's `social_links` as a `website` entry. Pass `null` to clear the website; existing social links are left unchanged.
    
</dd>
</dl>

<dl>
<dd>

**whopPartnerEnabled:** `*bool` — Set to `true` to turn on Whop Partner mode for the account, so its team can refer businesses and the account is paid partner commission on their sales. Recorded once; `false` is rejected. Only a verified Whop Partner can turn it on.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.FormCompany(ID, request) -> *whopsdk.FormCompanyAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts an LLC or C-Corp formation for a business account. The application is validated and the response returns a hosted checkout URL; once paid, the filing is submitted. Track progress through the account's [`company_formation`](/api-reference/accounts/retrieve-account) field on Retrieve Account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.FormCompanyAccountsRequest{
    ID: "id",
    BusinessAddress: &whopsdk.FormCompanyAccountsRequestBusinessAddress{
        City: "Austin",
        Country: "US",
        Line1: "4180 Burnet Rd",
        Line2: whopsdk.String(
            "Suite 2",
        ),
        PostalCode: "78756",
        State: "TX",
    },
    BusinessName: "Shine Time Auto Detailing",
    BusinessPhone: whopsdk.String(
        "+15125550142",
    ),
    BusinessWebsite: whopsdk.String(
        "https://shinetime.example",
    ),
    EntitySuffix: whopsdk.FormCompanyAccountsRequestEntitySuffixLlc.Ptr(),
    EntityType: whopsdk.FormCompanyAccountsRequestEntityTypeLlc.Ptr(),
    ExpediteEin: whopsdk.Bool(
        true,
    ),
    FormationState: whopsdk.FormCompanyAccountsRequestFormationStateWy,
    Founders: []*whopsdk.FormCompanyAccountsRequestFoundersItem{
        &whopsdk.FormCompanyAccountsRequestFoundersItem{
            Address: &whopsdk.FormCompanyAccountsRequestFoundersItemAddress{
                City: "Austin",
                Country: "US",
                Line1: "907 Ridgemont Dr",
                Line2: whopsdk.String(
                    "Apt 4",
                ),
                PostalCode: "78704",
                State: "TX",
            },
            DateOfBirth: whopsdk.String(
                "1988-03-14",
            ),
            Email: "marcus@shinetime.example",
            FirstName: "Marcus",
            IsPrimary: true,
            LastName: "Webb",
            OwnershipPercentage: whopsdk.Float64(
                100,
            ),
            Phone: "+15125550142",
            Roles: []whopsdk.FormCompanyAccountsRequestFoundersItemRolesItem{
                whopsdk.FormCompanyAccountsRequestFoundersItemRolesItemPresident,
            },
            Ssn: whopsdk.String(
                "123-45-6789",
            ),
        },
    },
    ShareStructure: &whopsdk.FormCompanyAccountsRequestShareStructure{
        NumberOfShares: 123,
        Value: 123,
    },
    UseRegisteredAgent: whopsdk.Bool(
        true,
    ),
}
client.Accounts.FormCompany(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**businessAddress:** `*whopsdk.FormCompanyAccountsRequestBusinessAddress` — Company mailing address. Required unless `use_registered_agent` is `true`.
    
</dd>
</dl>

<dl>
<dd>

**businessName:** `string` — Legal name for the new company.
    
</dd>
</dl>

<dl>
<dd>

**businessPhone:** `*string` — Business phone number in E.164 format, for example `+12125550100`. Required unless `use_registered_agent` is `true`.
    
</dd>
</dl>

<dl>
<dd>

**businessWebsite:** `*string` — Company website URL.
    
</dd>
</dl>

<dl>
<dd>

**entitySuffix:** `*whopsdk.FormCompanyAccountsRequestEntitySuffix` — Legal entity ending appended to `business_name`. LLC formations accept `LLC`, `L.L.C`, `L.L.C.` or `Limited Liability Company` and default to `LLC`; C-Corp formations accept `Inc`, `Inc.`, `Incorporated`, `Corp.`, `Corporation`, `C Corp`, `C Corporation`, `CCorp` or `Company` and default to `Inc.`. Unrecognized values fall back to the default for the entity type.
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `*whopsdk.FormCompanyAccountsRequestEntityType` — Legal entity type to form. Defaults to `llc`.
    
</dd>
</dl>

<dl>
<dd>

**expediteEin:** `*bool` — Request expedited EIN processing for an additional fee. Available only when no founder supplies an SSN.
    
</dd>
</dl>

<dl>
<dd>

**formationState:** `whopsdk.FormCompanyAccountsRequestFormationState` — Two-letter code of the US state (or `DC`) to form the company in. We recommend `WY` because Wyoming formations are completed the same day.
    
</dd>
</dl>

<dl>
<dd>

**founders:** `[]*whopsdk.FormCompanyAccountsRequestFoundersItem` — The company's founders. Exactly one must be marked `is_primary` — the responsible party for the filing.
    
</dd>
</dl>

<dl>
<dd>

**shareStructure:** `*whopsdk.FormCompanyAccountsRequestShareStructure` — Authorized share structure. Required when `entity_type` is `c_corp`; ignored for LLCs.
    
</dd>
</dl>

<dl>
<dd>

**useRegisteredAgent:** `*bool` — Use the registered agent's address as the company address instead of `business_address`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.RetryAdsPayment(ID) -> *whopsdk.RetryAdsPaymentAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues one background retry of the account's failed ads payments across its campaigns, using the account's configured ads payment methods. A queued response does not mean payment succeeded; read each campaign's `delivery_status` and `issues` for the outcome. Successful settlement clears the payment block without changing a configured `active` or `paused` status; a legacy `payment_failed` status becomes `paused`. Returns an error when the account has no failed ads payments, or while a previous retry for the account is queued or running.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetryAdsPaymentAccountsRequest{
    ID: "id",
}
client.Accounts.RetryAdsPayment(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Suspend(ID) -> *whopsdk.Account</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Suspends a subaccount directly owned by the authenticated platform account. This cannot suspend the platform account itself or an account owned by another platform.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SuspendAccountsRequest{
    ID: "id",
}
client.Accounts.Suspend(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Subaccount ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.TransferOwnership(ID, request) -> *whopsdk.TransferOwnershipAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Transfers ownership of the account to another user, identified by user ID or email address. If the recipient already holds the owner role, ownership moves immediately; otherwise they get an invite and ownership moves when they accept. The Whop CLI and MCP can hand off a business their user owns as a partner (`as_partner: true`) with the `partner:handoff` scope; other OAuth apps cannot transfer ownership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.TransferOwnershipAccountsRequest{
    ID: "id",
    Identifier: "marcus@shinetime.example",
}
client.Accounts.TransferOwnership(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**asPartner:** `*bool` — If true, the current owner is credited as the account's Whop partner, earning partner commission on its sales. Requires the current owner to already be an enrolled Whop partner. Skipped if the account already has an active partner.
    
</dd>
</dl>

<dl>
<dd>

**authorizedUserID:** `*string` — Your team membership on the business this referral is made for, prefixed `ausr_`. The referral then credits that team instead of you personally. Requires `as_partner`.
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — The user to transfer ownership to: a user ID (`user_*`) or an email address. An email address with no Whop account yet is sent an invite to create one.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — Your member record on the business this referral is made for, prefixed `mber_`, when your role there is held on your member record. Send this or `authorized_user_id`, not both. Requires `as_partner`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` — A note from the partner, shown as a quote in the invite email and signed with their name. Requires `as_partner`; sending it on an ordinary transfer is a 400. Omit it and the email sends without a note.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Ad Campaigns
<details><summary><code>client.AdCampaigns.List() -> *whopsdk.ListAdCampaignsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the ad campaigns for an account, with stats over the requested window. Each caller can list campaigns 90 times in a minute. A caller past that limit gets 429 until the next minute.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAdCampaignsRequest{}
client.AdCampaigns.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account the campaigns belong to. Defaults to the account-scoped key's own account.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAdCampaignsRequestStatus` — Only return campaigns with this status.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Filter campaigns by a title or ID substring.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAdCampaignsRequestOrder` — The field to sort by. Defaults to created_at. Stat columns (spend, impressions, …) rank over the stats_from/stats_to window across the whole list, not just the current page. results, cost_per_result and return_on_ad_spend rank by the same Whop pixel-attributed values the response reports, and link_clicks by the same Whop pixel page views.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAdCampaignsRequestDirection` — The sort direction. Defaults to desc.
    
</dd>
</dl>

<dl>
<dd>

**campaignType:** `*whopsdk.ListAdCampaignsRequestCampaignType` — Only return campaigns of this type.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return campaigns created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return campaigns created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window. Defaults to all-time.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window. Defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone (e.g. America/New_York) the stats window is interpreted in. Bare stats_from/stats_to dates resolve to day boundaries on this clock. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.ListAdCampaignsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Create(request) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an ad campaign in `draft` status for an account. Nothing runs until you launch it by setting `status` to `active` with `PATCH /ad_campaigns/:id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAdCampaignsRequest{
    Objective: whopsdk.CreateAdCampaignsRequestObjectiveAwareness,
    Title: "Now hiring mobile detailers — Austin",
}
client.AdCampaigns.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to create the campaign under. Defaults to the account-scoped key's own account.
    
</dd>
</dl>

<dl>
<dd>

**allowsOptimizations:** `*bool` — Deprecated: has no effect. An ad that another user adds to this campaign waits for your approval.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmount:** `*float64` — The campaign's budget in USD, which is what it is stored and billed in. Required when budget_optimization is `ad_campaign` (or send budget_amount_local instead); omit when each ad group sets its own budget.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmountLocal:** `*float64` — The campaign's budget stated in the account's ads reporting currency (`budget_currency` on the response) instead of USD. Converted to USD at the current exchange rate and stored as budget_amount. Provide this or budget_amount, not both.
    
</dd>
</dl>

<dl>
<dd>

**budgetOptimization:** `*whopsdk.CreateAdCampaignsRequestBudgetOptimization` — Which level owns the budget: the whole campaign (`ad_campaign`) or each ad group individually (`ad_group`). Defaults to `ad_group`.
    
</dd>
</dl>

<dl>
<dd>

**budgetType:** `*whopsdk.CreateAdCampaignsRequestBudgetType` — Deprecated: lifetime budgets have ended. Every new campaign has a daily budget. `lifetime` returns a `400`.
    
</dd>
</dl>

<dl>
<dd>

**campaignType:** `*whopsdk.CreateAdCampaignsRequestCampaignType` — The type of campaign. Defaults to `standard`. It can't change after the campaign is created.
    
</dd>
</dl>

<dl>
<dd>

**deliverySchedule:** `*whopsdk.CreateAdCampaignsRequestDeliverySchedule` — Hours the campaign runs in each week, keyed by day, in the account's scheduling time zone. Each window runs from `start` to `end` on the hour, with `24:00` for midnight. A day's windows can't overlap or touch. A day that's empty or left out doesn't run. The schedule is replaced as a whole. `null` runs at every hour. Only for campaigns that own the budget. Setting one removes the schedules its ad groups set for themselves.
    
</dd>
</dl>

<dl>
<dd>

**desiredCostPerResult:** `*float64` — The cost per result, in USD, you want this campaign to achieve. A target only: it is not a bid, cost cap, or bid cap, and doesn't change how the campaign's ads bid. An ad group's own `desired_cost_per_result` overrides it. For an `awareness` campaign, it's the cost per 1,000 impressions. Omit or send `null` for no target.
    
</dd>
</dl>

<dl>
<dd>

**endsAt:** `*string` — When the campaign stops delivering, as an ISO 8601 timestamp. Only for campaigns that own the budget.
    
</dd>
</dl>

<dl>
<dd>

**objective:** `whopsdk.CreateAdCampaignsRequestObjective` — The goal the campaign optimizes toward.
    
</dd>
</dl>

<dl>
<dd>

**specialAdCategories:** `[]whopsdk.CreateAdCampaignsRequestSpecialAdCategoriesItem` — Regulated categories the campaign falls under. Ads in these categories are subject to extra targeting restrictions.
    
</dd>
</dl>

<dl>
<dd>

**startsAt:** `*string` — When the campaign starts delivering, as an ISO 8601 timestamp. Only for campaigns that own the budget.
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — The title of the campaign.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Retrieve(ID) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single ad campaign with stats over the requested window.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone the stats window is interpreted in. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.RetrieveAdCampaignsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Delete(ID) -> *whopsdk.DeleteAdCampaignsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an ad campaign with its ad groups and ads, and stops their delivery.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Update(ID, request) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an ad campaign's settings, or launches a draft campaign by setting `status` to `active`. The objective is fixed at creation and cannot be changed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>

<dl>
<dd>

**allowsOptimizations:** `*bool` — Deprecated: has no effect. An ad that another user adds to this campaign waits for your approval.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmount:** `*float64` — The campaign budget in USD, which is what it is stored and billed in. Spent per day, or over the campaign's full run when its `budget_type` is `lifetime`.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmountLocal:** `*float64` — The campaign budget stated in the account's ads reporting currency (`budget_currency` on the response) instead of USD. Converted to USD at the current exchange rate and stored as budget_amount; an amount equal to the current budget_amount_local keeps the stored USD budget as is. Provide this or budget_amount, not both.
    
</dd>
</dl>

<dl>
<dd>

**budgetOptimization:** `*whopsdk.UpdateAdCampaignsRequestBudgetOptimization` — Which level owns the budget: the whole campaign (`ad_campaign`) or each ad group individually (`ad_group`). Only changeable before the campaign launches; switching to `ad_campaign` requires budget_amount in the same request, and switching to `ad_group` clears the campaign budget.
    
</dd>
</dl>

<dl>
<dd>

**budgetType:** `*whopsdk.UpdateAdCampaignsRequestBudgetType` — Deprecated: lifetime budgets have ended. A draft campaign with a lifetime budget can switch to `daily`. Send `budget_amount` in the same request. A switch to `lifetime` returns a `400`.
    
</dd>
</dl>

<dl>
<dd>

**campaignType:** `*whopsdk.UpdateAdCampaignsRequestCampaignType` — Accepted only when it matches the campaign's current type, so a read can be sent back unchanged. The type is fixed at creation.
    
</dd>
</dl>

<dl>
<dd>

**deliverySchedule:** `*whopsdk.UpdateAdCampaignsRequestDeliverySchedule` — Hours the campaign runs in each week, keyed by day, in the account's scheduling time zone. Each window runs from `start` to `end` on the hour, with `24:00` for midnight. A day's windows can't overlap or touch. A day that's empty or left out doesn't run. The schedule is replaced as a whole. `null` runs at every hour. Only for campaigns that own the budget. Setting one removes the schedules its ad groups set for themselves.
    
</dd>
</dl>

<dl>
<dd>

**desiredCostPerResult:** `*float64` — The cost per result, in USD, you want this campaign to achieve. A target only: it is not a bid, cost cap, or bid cap, and doesn't change how the campaign's ads bid. An ad group's own `desired_cost_per_result` overrides it. For an `awareness` campaign, it's the cost per 1,000 impressions. `null` clears it.
    
</dd>
</dl>

<dl>
<dd>

**endsAt:** `*string` — When the campaign stops delivering, as an ISO 8601 timestamp. Only for campaigns that own the budget.
    
</dd>
</dl>

<dl>
<dd>

**specialAdCategories:** `[]whopsdk.UpdateAdCampaignsRequestSpecialAdCategoriesItem` — Regulated categories the campaign falls under. Editable on any campaign, draft or launched; pass an empty array to clear.
    
</dd>
</dl>

<dl>
<dd>

**startsAt:** `*string` — When the campaign starts delivering, as an ISO 8601 timestamp. Only for campaigns that own the budget. Once the campaign has started, it can only move earlier.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.UpdateAdCampaignsRequestStatus` — Set to active to launch a draft campaign (moderates and pushes it live). Live-campaign pause and resume use the pause and unpause actions.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The name of the campaign.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Claim(ID) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Claims an ad campaign or the next available budget share of a split campaign for the calling user. Multiple users can hold shares of a split campaign at the same time. Returns the campaign with the caller's held daily budget as `budget_amount`. Requires a user API key with `ad_campaign:update` and active access to the open advertising supply protocol. Returns 404 when the caller lacks access or the campaign is not open to claim. Returns 403 until the caller verifies their identity and adds a phone number and a social account. Returns 409 when no share is available to claim. Calling again while holding a campaign claims another open share when one is available, or returns the current claim unchanged. Returns 429 when the caller claimed the campaign in the last hour, except during a holder priority window.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ClaimAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Claim(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Duplicate(ID, request) -> *whopsdk.DuplicateAdCampaignsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates copies of the campaign in `duplicating` status and returns them. Each copy moves to `draft` when duplication completes. Poll each returned campaign until it leaves `duplicating`. A copy that could not be completed is deleted and returns 404. A campaign with a lifetime budget, or with an ad group on one, can't be duplicated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DuplicateAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Duplicate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>

<dl>
<dd>

**count:** `*int` — Number of copies to create (1-10). Defaults to 1.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Pause(ID) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pauses an active ad campaign.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PauseAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Pause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdCampaigns.Unpause(ID) -> *whopsdk.AdCampaign</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resumes a paused ad campaign. At least one ad group in the campaign must be active. Requires an ads payment method on the account. A new account that pays by card can get a temporary hold of up to one day of budget when it resumes. A declined hold refuses the request.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpauseAdCampaignsRequest{
    ID: "id",
}
client.AdCampaigns.Unpause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad campaign ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Ad Groups
<details><summary><code>client.AdGroups.List() -> *whopsdk.ListAdGroupsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists ad groups for the account, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAdGroupsRequest{
    AdCampaignIDs: []*string{
        whopsdk.String(
            "adcamp_xxxxxxxxxxxxxx",
        ),
    },
}
client.AdGroups.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account whose ad groups to list. Defaults to the authenticated account.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignID:** `*string` — Filter to ad groups in this campaign.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignIDs:** `*string` — Filter to ad groups in these campaigns (max 100). Repeat the parameter for each id (ad_campaign_ids=a&ad_campaign_ids=b).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAdGroupsRequestStatus` — Filter to ad groups with this status.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Filter ad groups by a title or ID substring.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAdGroupsRequestOrder` — The field to sort by. Defaults to created_at. Stat columns (spend, impressions, …) rank over the stats_from/stats_to window across the whole list, not just the current page. results, cost_per_result and return_on_ad_spend rank by the same Whop pixel-attributed values the response reports, and link_clicks by the same Whop pixel page views.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAdGroupsRequestDirection` — The sort direction. Defaults to desc.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return ad groups created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return ad groups created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window. Defaults to all-time.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window. Defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone (e.g. America/New_York) the stats window is interpreted in. Bare stats_from/stats_to dates resolve to day boundaries on this clock. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.ListAdGroupsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Create(request) -> *whopsdk.AdGroup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an ad group (ad set) in a campaign.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAdGroupsRequest{
    AdCampaignID: "adcamp_xxxxxxxxxxxxxx",
}
client.AdGroups.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**adCampaignID:** `string` — The ad campaign to create the ad group in, prefixed `adcamp_`.
    
</dd>
</dl>

<dl>
<dd>

**audiences:** `*whopsdk.AdGroupAudiencesBody` — Saved audiences to deliver to or exclude. Can't be combined with demographics.automatic.
    
</dd>
</dl>

<dl>
<dd>

**bidType:** `*whopsdk.CreateAdGroupsRequestBidType` — How delivery bids are set in the ad auction. Target-based strategies use `desired_cost_per_result`.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmount:** `*float64` — This ad group's budget in USD, which is what it is stored and billed in. Omit when the budget is set on the campaign instead.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmountLocal:** `*float64` — This ad group's budget stated in the account's ads reporting currency (`budget_currency` on the response) instead of USD. Converted to USD at the current exchange rate and stored as budget_amount; on an update, an amount equal to the current budget_amount_local keeps the stored USD budget as is. Provide this or budget_amount, not both.
    
</dd>
</dl>

<dl>
<dd>

**budgetType:** `*whopsdk.CreateAdGroupsRequestBudgetType` — Deprecated: lifetime budgets have ended. Leave this out, or send `daily`. `lifetime` returns a `400` unless the ad group already has a lifetime budget.
    
</dd>
</dl>

<dl>
<dd>

**conversionEvent:** `*whopsdk.ConversionEvent` 
    
</dd>
</dl>

<dl>
<dd>

**deliverySchedule:** `*whopsdk.CreateAdGroupsRequestDeliverySchedule` — Hours the ad group runs in each week, keyed by day, in the account's scheduling time zone. Each window runs from `start` to `end` on the hour, with `24:00` for midnight. A day's windows can't overlap or touch. A day that's empty or left out doesn't run. The schedule is replaced as a whole. `null` runs at every hour. Can't be set while the ad group's campaign runs on its own schedule.
    
</dd>
</dl>

<dl>
<dd>

**demographics:** `*whopsdk.AdGroupDemographicsBody` — Age, gender, and automatic-audience targeting.
    
</dd>
</dl>

<dl>
<dd>

**desiredCostPerResult:** `*float64` — The cost per result you want for this ad group, in USD. For an `awareness` campaign, it's the cost per 1,000 impressions. `null` uses the campaign's `desired_cost_per_result`.
    
</dd>
</dl>

<dl>
<dd>

**devices:** `*whopsdk.AdGroupDevicesBody` — Device platforms and operating systems to target.
    
</dd>
</dl>

<dl>
<dd>

**endsAt:** `*string` — When the ad group stops delivering, as an ISO 8601 timestamp. Omit to run until paused.
    
</dd>
</dl>

<dl>
<dd>

**keywords:** `[]*whopsdk.CreateAdGroupsRequestKeywordsItem` — Search terms the ad group's ads can show for, and terms they never show for. Only search campaigns take keywords, and each of their ad groups needs at least one before launch. Replaces the stored list; omit to keep it.
    
</dd>
</dl>

<dl>
<dd>

**languages:** `[]string` — Languages to target, as ISO 639 codes such as `en` or `es`. Empty or omitted targets all languages.
    
</dd>
</dl>

<dl>
<dd>

**medium:** `*whopsdk.CreateAdGroupsRequestMedium` — The object that shows the ad group's ads. Required in a `physical` campaign.
    
</dd>
</dl>

<dl>
<dd>

**regions:** `*whopsdk.AdGroupRegionsBody` — Locations to target and exclude.
    
</dd>
</dl>

<dl>
<dd>

**startsAt:** `*string` — When the ad group starts delivering, as an ISO 8601 timestamp. Omit to start as soon as it's active.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.CreateAdGroupsRequestStatus` — Initial status (default: `active`).
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the ad group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Retrieve(ID) -> *whopsdk.AdGroup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an ad group, with performance stats for the window set by `stats_from` and `stats_to`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone the stats window is interpreted in. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.RetrieveAdGroupsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Delete(ID) -> *whopsdk.DeleteAdGroupsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an ad group and stops its delivery.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Update(ID, request) -> *whopsdk.AdGroup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an ad group's editable fields. Only the keys you send are changed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>

<dl>
<dd>

**audiences:** `*whopsdk.AdGroupAudiencesBody` — Saved audiences to deliver to or exclude. Can't be combined with demographics.automatic.
    
</dd>
</dl>

<dl>
<dd>

**bidType:** `*whopsdk.UpdateAdGroupsRequestBidType` — How delivery bids are set in the ad auction. Target-based strategies use `desired_cost_per_result`.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmount:** `*float64` — This ad group's budget in USD, which is what it is stored and billed in. Omit when the budget is set on the campaign instead.
    
</dd>
</dl>

<dl>
<dd>

**budgetAmountLocal:** `*float64` — This ad group's budget stated in the account's ads reporting currency (`budget_currency` on the response) instead of USD. Converted to USD at the current exchange rate and stored as budget_amount; on an update, an amount equal to the current budget_amount_local keeps the stored USD budget as is. Provide this or budget_amount, not both.
    
</dd>
</dl>

<dl>
<dd>

**budgetType:** `*whopsdk.UpdateAdGroupsRequestBudgetType` — Deprecated: lifetime budgets have ended. Leave this out, or send `daily`. `lifetime` returns a `400` unless the ad group already has a lifetime budget.
    
</dd>
</dl>

<dl>
<dd>

**conversionEvent:** `*whopsdk.ConversionEvent` 
    
</dd>
</dl>

<dl>
<dd>

**deliverySchedule:** `*whopsdk.UpdateAdGroupsRequestDeliverySchedule` — Hours the ad group runs in each week, keyed by day, in the account's scheduling time zone. Each window runs from `start` to `end` on the hour, with `24:00` for midnight. A day's windows can't overlap or touch. A day that's empty or left out doesn't run. The schedule is replaced as a whole. `null` runs at every hour. Can't be set while the ad group's campaign runs on its own schedule.
    
</dd>
</dl>

<dl>
<dd>

**demographics:** `*whopsdk.AdGroupDemographicsBody` — Age, gender, and automatic-audience targeting.
    
</dd>
</dl>

<dl>
<dd>

**desiredCostPerResult:** `*float64` — The cost per result you want for this ad group, in USD. For an `awareness` campaign, it's the cost per 1,000 impressions. `null` uses the campaign's `desired_cost_per_result`.
    
</dd>
</dl>

<dl>
<dd>

**devices:** `*whopsdk.AdGroupDevicesBody` — Device platforms and operating systems to target.
    
</dd>
</dl>

<dl>
<dd>

**endsAt:** `*string` — When the ad group stops delivering, as an ISO 8601 timestamp. Omit to run until paused.
    
</dd>
</dl>

<dl>
<dd>

**keywords:** `[]*whopsdk.UpdateAdGroupsRequestKeywordsItem` — Search terms the ad group's ads can show for, and terms they never show for. Only search campaigns take keywords, and each of their ad groups needs at least one before launch. Replaces the stored list; omit to keep it.
    
</dd>
</dl>

<dl>
<dd>

**languages:** `[]string` — Languages to target, as ISO 639 codes such as `en` or `es`. Empty or omitted targets all languages.
    
</dd>
</dl>

<dl>
<dd>

**medium:** `*whopsdk.UpdateAdGroupsRequestMedium` — The object that shows the ad group's ads. Required in a `physical` campaign.
    
</dd>
</dl>

<dl>
<dd>

**regions:** `*whopsdk.AdGroupRegionsBody` — Locations to target and exclude.
    
</dd>
</dl>

<dl>
<dd>

**startsAt:** `*string` — When the ad group starts delivering, as an ISO 8601 timestamp. Once the ad group and its campaign have started, it can only move earlier.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.UpdateAdGroupsRequestStatus` — Initial status (default: `active`).
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the ad group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Duplicate(ID, request) -> *whopsdk.DuplicateAdGroupsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts copying an ad group and returns the copies in `duplicating` status. Poll each returned ad group until it leaves `duplicating`. A copy then takes the source's `active` or `paused` status. A copy that could not be completed is deleted and returns 404. An ad group with a lifetime budget can't be duplicated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DuplicateAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Duplicate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>

<dl>
<dd>

**count:** `*int` — Number of copies to create (1-10). Defaults to 1.
    
</dd>
</dl>

<dl>
<dd>

**targetAdCampaignID:** `*string` — Campaign to duplicate into. Must belong to the same account and be compatible with the ad group's targeting and goals. Defaults to the ad group's own campaign.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Pause(ID) -> *whopsdk.AdGroup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pauses delivery of an ad group. Also pauses its ad campaign when every other ad group in the campaign is paused.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PauseAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Pause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdGroups.Unpause(ID) -> *whopsdk.AdGroup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resumes delivery of a paused ad group and every paused ad in it. If its ad campaign is paused, resumes the campaign too.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpauseAdGroupsRequest{
    ID: "id",
}
client.AdGroups.Unpause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad group ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Ads
<details><summary><code>client.Ads.ReportIssues(request) -> *whopsdk.ReportIssuesAdsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Reports why a claimed ad or ad group cannot deliver yet, and replaces what the caller reported for it before. The account running the campaign sees each issue, with what to change when it can fix it. An empty `issues` list clears the caller's issues on that object. Issues also clear when the caller's claim ends. Requires a user API key or a user OAuth token with `ad_campaign:update`. A token without that scope gets a 403. Anyone not holding the campaign or a share of it gets a 404.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReportIssuesAdsRequest{
    Issues: []*whopsdk.ReportIssuesAdsRequestIssuesItem{
        &whopsdk.ReportIssuesAdsRequestIssuesItem{
            Reason: whopsdk.ReportIssuesAdsRequestIssuesItemReasonContentRejected,
        },
    },
}
client.Ads.ReportIssues(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**adGroupID:** `*string` — The ID of the ad group the issues are on, prefixed `adgrp_`.
    
</dd>
</dl>

<dl>
<dd>

**adID:** `*string` — The ID of the ad the issues are on, prefixed `ad_`. Send exactly one of `ad_id` or `ad_group_id`.
    
</dd>
</dl>

<dl>
<dd>

**issues:** `[]*whopsdk.ReportIssuesAdsRequestIssuesItem` — Every issue the object has now, each reason once. Send an empty list when it has none.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.ReportStats(request) -> *whopsdk.AdStat</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Records hourly stats for a claimed ad and credits the caller for the reported spend. Send the ad's totals so far for an hour that has started. They replace what the ad held for that hour. Its ad group's and campaign's hours are rebuilt from their ads. The spend can go up but never down. Hours before the caller's first report on the campaign can be reported too. `breakdowns` can split the hour by audience or placement. They show how the hour spent and are never credited on their own. The spend is recorded and credited as sent, with no markup added. Send it with any markup already applied. A day's spend can reach its budget plus 25%. That budget is the ad group's daily budget, or the campaign's when the campaign sets it. On a split campaign, it is the caller's held daily share. A report that would go past it is refused, and the error names the most the ad's hour can hold. Requires a user API key or a user OAuth token with `ad_campaign:update`. A token without that scope gets a 403. Anyone not holding the ad's campaign gets a 404.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReportStatsAdsRequest{
    AdID: "ad_xxxxxxxxxxxxxx",
    HourStartedAt: whopsdk.MustParseDateTime(
        "2026-01-01T12:00:00Z",
    ),
    Spend: &whopsdk.ReportStatsAdsRequestSpend{
        Double: 1.1,
    },
}
client.Ads.ReportStats(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**adID:** `string` — The ad's ID, prefixed `ad_`: the campaign's ad or the runner's copy of it.
    
</dd>
</dl>

<dl>
<dd>

**breakdowns:** `[]*whopsdk.ReportStatsAdsRequestBreakdownsItem` — The ad's hour split by audience or placement, such as by gender or age. Each entry is one value of one dimension, with its spend and impressions so far. A dimension sent replaces what the hour held for it, and a value left out of it drops to zero. A dimension not sent keeps what it held. A dimension's values can add up to less than the hour's totals, but not more.
    
</dd>
</dl>

<dl>
<dd>

**hourStartedAt:** `time.Time` — Start of the hour, on the hour, for an hour that has already started.
    
</dd>
</dl>

<dl>
<dd>

**impressions:** `*whopsdk.ReportStatsAdsRequestImpressions` — The ad's impressions in the hour so far. Zero when left out.
    
</dd>
</dl>

<dl>
<dd>

**spend:** `*whopsdk.ReportStatsAdsRequestSpend` — The USD to be paid for the ad's hour so far, to the cent: what the ad spent plus any markup, such as 105.00 for 100.00 spent with a 5% markup.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.List() -> *whopsdk.ListAdsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the ads for an account, with stats over the requested window.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAdsRequest{
    AdCampaignIDs: []*string{
        whopsdk.String(
            "adcamp_xxxxxxxxxxxxxx",
        ),
    },
    AdGroupIDs: []*string{
        whopsdk.String(
            "adgrp_xxxxxxxxxxxxxx",
        ),
    },
}
client.Ads.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account the ads belong to. Defaults to the account-scoped key's own account.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignID:** `*string` — Only return ads in this ad campaign.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignIDs:** `*string` — Only return ads in these ad campaigns (max 100). Repeat the parameter for each id (ad_campaign_ids=a&ad_campaign_ids=b).
    
</dd>
</dl>

<dl>
<dd>

**adGroupID:** `*string` — Only return ads in this ad group.
    
</dd>
</dl>

<dl>
<dd>

**adGroupIDs:** `*string` — Only return ads in these ad groups (max 100). Repeat the parameter for each id (ad_group_ids=a&ad_group_ids=b).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAdsRequestStatus` — Only return ads with this status.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Filter ads by a title or ID substring.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAdsRequestOrder` — The field to sort by. Defaults to created_at. Stat columns (spend, impressions, …) rank over the stats_from/stats_to window across the whole list, not just the current page. results, cost_per_result and return_on_ad_spend rank by the same Whop pixel-attributed values the response reports, and link_clicks by the same Whop pixel page views.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAdsRequestDirection` — The sort direction. Defaults to desc.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return ads created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return ads created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window. Defaults to all-time.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window. Defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone (e.g. America/New_York) the stats window is interpreted in. Bare stats_from/stats_to dates resolve to day boundaries on this clock. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.ListAdsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Create(request) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an ad in an ad group. Any campaign status other than `draft` launches the campaign, which requires an ads payment method on the account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAdsRequest{}
client.Ads.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to create an inline `ad_group.ad_campaign` under. Defaults to the account-scoped key's own account.
    
</dd>
</dl>

<dl>
<dd>

**adGroup:** `map[string]any` — An inline ad group to create (same shape as POST /ad_groups, including ad_campaign_id). Creates the ad group and the ad together. Provide this OR ad_group_id.
    
</dd>
</dl>

<dl>
<dd>

**adGroupID:** `*string` — The existing ad group to create the ad in. Provide this OR ad_group, not both.
    
</dd>
</dl>

<dl>
<dd>

**callToAction:** `*whopsdk.CreateAdsRequestCallToAction` — The call-to-action button shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**creatives:** `[]*whopsdk.CreateAdsRequestCreativesItem` — The ad's creative assets. Each entry is an uploaded file id with an optional format; omit format for the original asset. Entries with no format become a carousel's ordered cards, sharing the ad's copy.
    
</dd>
</dl>

<dl>
<dd>

**descriptions:** `[]*whopsdk.CreateAdsRequestDescriptionsItem` — The description shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**headlines:** `[]*whopsdk.CreateAdsRequestHeadlinesItem` — The headline shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**primaryTexts:** `[]*whopsdk.CreateAdsRequestPrimaryTextsItem` — The primary text shown in the ad body. Several entries make text variations.
    
</dd>
</dl>

<dl>
<dd>

**referenceFiles:** `[]*whopsdk.CreateAdsRequestReferenceFilesItem` — Files that give context for the ad, such as a brief, product photos, or brand guidelines. Each file is at most 10 MB. Send PNG, JPEG, WebP, or GIF images, MP4 or MOV videos, PDFs, or plain text or markdown files. They are never shown in the ad.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the ad.
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — The URL the ad links to. Query parameters are merged into url_parameters, so the stored URL is always bare.
    
</dd>
</dl>

<dl>
<dd>

**urlParameters:** `map[string]any` — Query parameters to append to the destination URL, keyed by parameter name. Merged with any query string on `url`. Whop adds its own click-attribution parameters; those are reserved, and setting one returns an error that names it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Retrieve(ID) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single ad with stats over the requested window.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAdsRequest{
    ID: "id",
}
client.Ads.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>

<dl>
<dd>

**statsFrom:** `*string` — Start of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**statsTo:** `*string` — End of the stats window.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA timezone the stats window is interpreted in. Defaults to UTC.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.RetrieveAdsRequestAttributionModel` — Attribution model the conversion stats count under (defaults to last_touch). Under both models a journey with any whop ad touch attributes to whop; the model picks which whop touch credits the entity and which non-whop source wins otherwise.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Delete(ID) -> *whopsdk.DeleteAdsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an ad.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAdsRequest{
    ID: "id",
}
client.Ads.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Update(ID, request) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an ad's editable fields.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAdsRequest{
    ID: "id",
}
client.Ads.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>

<dl>
<dd>

**callToAction:** `*whopsdk.UpdateAdsRequestCallToAction` — The call-to-action button shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**creatives:** `[]*whopsdk.UpdateAdsRequestCreativesItem` — The ad's creative assets. Each entry is an uploaded file id with an optional format. Omit format for the original asset. Replaces a live ad's creative. Entries with no format replace it with a carousel's ordered cards. Send an empty list to remove the creative.
    
</dd>
</dl>

<dl>
<dd>

**descriptions:** `[]*whopsdk.UpdateAdsRequestDescriptionsItem` — The description shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**headlines:** `[]*whopsdk.UpdateAdsRequestHeadlinesItem` — The headline shown on the ad.
    
</dd>
</dl>

<dl>
<dd>

**primaryTexts:** `[]*whopsdk.UpdateAdsRequestPrimaryTextsItem` — The primary text shown in the ad body. Several entries make text variations.
    
</dd>
</dl>

<dl>
<dd>

**referenceFiles:** `[]*whopsdk.UpdateAdsRequestReferenceFilesItem` — Files that give context for the ad, such as a brief, product photos, or brand guidelines. Each file is at most 10 MB. Send PNG, JPEG, WebP, or GIF images, MP4 or MOV videos, PDFs, or plain text or markdown files. Replaces the ad's reference files. Send an empty list to remove them.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the ad.
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — The URL the ad links to. Query parameters are merged into url_parameters, so the stored URL is always bare.
    
</dd>
</dl>

<dl>
<dd>

**urlParameters:** `map[string]any` — Query parameters to append to the destination URL, keyed by parameter name. Merged with any query string on `url`. Whop adds its own click-attribution parameters; those are reserved, and setting one returns an error that names it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Appeal(ID, request) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Asks Whop to review the ad again. A `website` appeal reviews the ad against its website as it is now. It only applies to an ad held back for something found on its website. An ad can be appealed once an hour.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AppealAdsRequest{
    ID: "id",
    Type: whopsdk.AppealAdsRequestTypeWebsite,
}
client.Ads.Appeal(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `whopsdk.AppealAdsRequestType` — How to review the ad again. `website` reviews it against its website as it is now.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Approve(ID) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Approves an ad that another user added to your campaign. The ad becomes `active` and starts to run. Only an ad with the `status` `pending_approval` can be approved.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ApproveAdsRequest{
    ID: "id",
}
client.Ads.Approve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Decline(ID, request) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Declines an ad that another user added to your campaign. The ad becomes `declined` and never runs. Only an ad with the `status` `pending_approval` can be declined.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeclineAdsRequest{
    ID: "id",
    Note: "This promotes last year's cohort.",
    Reason: whopsdk.DeclineAdsRequestReasonOffBrand,
}
client.Ads.Decline(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>

<dl>
<dd>

**note:** `string` — What to change in the ad. The user who added the ad sees this note.
    
</dd>
</dl>

<dl>
<dd>

**reason:** `whopsdk.DeclineAdsRequestReason` — Why you decline the ad.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Duplicate(ID, request) -> *whopsdk.DuplicateAdsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Copies an ad into its own ad group or into another one. Copies keep the source ad's active or paused state.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DuplicateAdsRequest{
    ID: "id",
}
client.Ads.Duplicate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>

<dl>
<dd>

**count:** `*int` — Number of copies to create (1-10). Defaults to 1.
    
</dd>
</dl>

<dl>
<dd>

**targetAdGroupID:** `*string` — Ad group to duplicate into, which must belong to the same account and be compatible with the ad. Defaults to the ad's own ad group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Pause(ID) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pauses an active ad. Also pauses its ad group when every other ad in the ad group is paused.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PauseAdsRequest{
    ID: "id",
}
client.Ads.Pause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Ads.Unpause(ID) -> *whopsdk.Ad</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resumes a paused ad. If its ad group is paused, resumes the ad group and pauses every other ad in it. If its ad campaign is paused, resumes the campaign too.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpauseAdsRequest{
    ID: "id",
}
client.Ads.Unpause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ad ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Ad Pixels
<details><summary><code>client.AdPixels.List() -> *whopsdk.ListAdPixelsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List the pixels you added for businesses whose campaigns you claimed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAdPixelsRequest{}
client.AdPixels.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return the pixels for this business, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAdPixelsRequestOrder` 
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAdPixelsRequestDirection` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdPixels.Create(request) -> *whopsdk.AdPixel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add your pixel for a business whose campaigns you claimed. Whop checks the access token with the ad platform, then sends the pixel the conversions credited to your claimed campaigns for that business. Each business takes one pixel per ad platform, and each pixel can serve one business. On Google, the pixel is your Google Ads account, which can serve several businesses, and Whop creates its conversion actions there with your service account key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAdPixelsRequest{
    AccessToken: "new-token",
    AccountID: "biz_xxxxxxxxxxxxxx",
    ExternalID: "998877665544",
    Platform: whopsdk.CreateAdPixelsRequestPlatformMeta,
}
client.AdPixels.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accessToken:** `string` — A credential that can send events to the pixel on the ad platform. For `meta`, a Conversions API access token. For `tiktok`, an Events API access token. For `thrad`, an API key with `events:write` for the tag. For `applovin`, a Conversion API key. For `taboola`, paste the account ID again to confirm. For `newsbreak`, an Access-Token for the ad account. For `google`, the JSON key of a Google Cloud service account. Give the service account Standard access to the Google Ads account. In its project, turn on the Google Ads API and the Data Manager API. The project also needs Explorer access or higher to the Google Ads API. Use a service account made only for Whop, with no roles in its project. Whop never returns it.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The business whose claimed campaigns send conversions to this pixel, prefixed `biz_`. You must have claimed at least one of its campaigns.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `string` — The pixel's ID on Meta, TikTok, Google, Thrad, AppLovin, Taboola, or NewsBreak.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.CreateAdPixelsRequestPlatform` — The ad platform the pixel belongs to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdPixels.Retrieve(ID) -> *whopsdk.AdPixel</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAdPixelsRequest{
    ID: "id",
}
client.AdPixels.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Ad pixel ID, prefixed `adpx_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdPixels.Delete(ID) -> *whopsdk.DeleteAdPixelsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove the pixel and its access token. Whop stops sending it conversions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAdPixelsRequest{
    ID: "id",
}
client.AdPixels.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Ad pixel ID, prefixed `adpx_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AdPixels.Update(ID, request) -> *whopsdk.AdPixel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replace the pixel's access token. Whop checks the new token with the ad platform and resumes deliveries to an `errored` pixel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAdPixelsRequest{
    ID: "id",
    AccessToken: "new-token",
}
client.AdPixels.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Ad pixel ID, prefixed `adpx_`.
    
</dd>
</dl>

<dl>
<dd>

**accessToken:** `string` — A credential that can send events to the pixel on the ad platform. For `meta`, a Conversions API access token. For `tiktok`, an Events API access token. For `thrad`, an API key with `events:write` for the tag. For `applovin`, a Conversion API key. For `taboola`, paste the account ID again to confirm. For `newsbreak`, an Access-Token for the ad account. For `google`, the JSON key of a Google Cloud service account. Give the service account Standard access to the Google Ads account. In its project, turn on the Google Ads API and the Data Manager API. The project also needs Explorer access or higher to the Google Ads API. Use a service account made only for Whop, with no roles in its project. Whop never returns it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Affiliates
<details><summary><code>client.Affiliates.List() -> *whopsdk.ListAffiliatesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the affiliates of an account.

Required permissions:
 - `affiliate:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAffiliatesRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.Affiliates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.Direction` 
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.AffiliatesSortableColumns` 
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search affiliates by username.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.Status` 
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list affiliates for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Create(request) -> *whopsdk.Affiliate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an affiliate for a user on an account. If the user is already an affiliate of the account, returns that affiliate, reactivating it if it was archived.

Required permissions:
 - `affiliate:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAffiliatesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    UserIdentifier: "user_identifier",
}
client.Affiliates.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The ID of the company to create the affiliate for.
    
</dd>
</dl>

<dl>
<dd>

**userIdentifier:** `string` — The user identifier (username, email, user ID, or Discord ID).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Retrieve(ID) -> *whopsdk.Affiliate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing affiliate.

Required permissions:
 - `affiliate:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAffiliatesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
}
client.Affiliates.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the affiliate.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Archive(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Archives an affiliate. The affiliate that handles Whop marketplace referrals cannot be archived.

Required permissions:
 - `affiliate:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ArchiveAffiliatesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
}
client.Affiliates.Archive(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The internal ID of the affiliate to archive.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Unarchive(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unarchives an archived affiliate.

Required permissions:
 - `affiliate:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnarchiveAffiliatesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
}
client.Affiliates.Unarchive(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The internal ID of the affiliate to archive.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AiChats
<details><summary><code>client.AiChats.List() -> *whopsdk.ListAiChatsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of AI chat threads for the current authenticated user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAiChatsRequest{}
client.AiChats.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**agentIdentifier:** `*whopsdk.AiChatAgentIdentifiers` — Only return chats handled by this agent.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only return chats associated with this business account.
    
</dd>
</dl>

<dl>
<dd>

**onlyActiveCrons:** `*bool` — When true, returns only chats with an active cron schedule
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AiChats.Create(request) -> *whopsdk.AiChat</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new AI chat thread and send the first message to the AI agent.

Required permissions:
 - `ai_chat:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAiChatsRequest{
    MessageText: "message_text",
}
client.AiChats.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**agentIdentifier:** `*whopsdk.AiChatAgentIdentifiers` — The AI agent that handles the chat. Defaults to `support`.
    
</dd>
</dl>

<dl>
<dd>

**currentAccountID:** `*string` — The unique identifier of the account to set as context for the AI chat (e.g., "biz_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**messageAttachments:** `[]*whopsdk.CreateAiChatsRequestMessageAttachmentsItem` — A list of previously uploaded file attachments to include with the first message.
    
</dd>
</dl>

<dl>
<dd>

**messageSource:** `*whopsdk.AiChatMessageSourceTypes` — The source of the message.
    
</dd>
</dl>

<dl>
<dd>

**messageText:** `string` — The text content of the first message to send to the AI agent.
    
</dd>
</dl>

<dl>
<dd>

**suggestionType:** `*string` — The type of suggestion prompt that was clicked, when message_source is 'suggestion'.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — An optional display title for the AI chat thread (e.g., "Help with billing").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AiChats.Retrieve(ID) -> *whopsdk.AiChat</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing AI chat.

Required permissions:
 - `ai_chat:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAiChatsRequest{
    ID: "aich_xxxxxxxxxxxxx",
}
client.AiChats.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the AI chat to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AiChats.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete an AI chat thread so it no longer appears in the user's chat list.

Required permissions:
 - `ai_chat:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAiChatsRequest{
    ID: "aich_xxxxxxxxxxxxx",
}
client.AiChats.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the AI chat to delete (e.g., "ai_chat_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AiChats.Update(ID, request) -> *whopsdk.AiChat</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an AI chat's title, notification preferences, or associated account context.

Required permissions:
 - `ai_chat:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAiChatsRequest{
    ID: "aich_xxxxxxxxxxxxx",
}
client.AiChats.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the AI chat to update (e.g., "ai_chat_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**currentAccountID:** `*string` — The unique identifier of the account to set as context for the AI chat (e.g., "biz_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**notificationPreference:** `*whopsdk.AiChatNotificationPreferences` — The notification preference for the AI chat.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The new display title for the AI chat thread (e.g., "Help with billing").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## API Keys
<details><summary><code>client.APIKeys.List() -> *whopsdk.ListAPIKeysResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the API keys of an account, app, or your own user, newest first. Responses never include the full secret — only its obfuscated form.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAPIKeysRequest{
    ResourceID: "resource_id",
    ResourceType: whopsdk.ListAPIKeysRequestResourceTypeAccount,
}
client.APIKeys.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resourceID:** `string` — The account (`biz_`), app (`app_`), or your own user (`user_`) tag to list API keys for.
    
</dd>
</dl>

<dl>
<dd>

**resourceType:** `whopsdk.ListAPIKeysRequestResourceType` — The type of resource that owns the API keys.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*whopsdk.ListAPIKeysRequestCreatedBefore` — Only return API keys created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*whopsdk.ListAPIKeysRequestCreatedAfter` — Only return API keys created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAPIKeysRequestOrder` — The field to sort API keys by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAPIKeysRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.Create(request) -> *whopsdk.APIKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an API key for an account, an app, or your own user. A user API key acts as you, with only the permissions you give it. The response is the only place the full `secret_key` is returned, so store it immediately. This endpoint requires a user session. API keys cannot manage API keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAPIKeysRequest{
    Name: "Shine Time Booking (production)",
    Permissions: &whopsdk.CreateAPIKeysRequestPermissions{},
    ResourceID: "biz_xxxxxxxxxxxxxx",
    ResourceType: whopsdk.CreateAPIKeysRequestResourceTypeAccount,
}
client.APIKeys.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**apiVersionDate:** `*whopsdk.CreateAPIKeysRequestAPIVersionDate` — Dated API version used when requests authenticated with this key omit the `Api-Version-Date` header. New keys default to the latest version.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*string` — When the API key should stop working, as an ISO 8601 timestamp. Omit (or pass `null` on update) for a key that never expires.
    
</dd>
</dl>

<dl>
<dd>

**ipAllowlist:** `[]string` — IPv4/IPv6 CIDR ranges allowed to use this key, for example `["203.0.113.0/24"]`. Empty or `null` allows any IP.
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — A human-readable name for the API key, such as 'Production API Key'.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `*whopsdk.CreateAPIKeysRequestPermissions` — The permissions policy for the API key: explicit permission statements, or a system role to inherit from. Statements without a `resources` array default to the owning account (Account API keys) or every key-addressable resource (App API keys).
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `string` — The account (`biz_`), app (`app_`), or your own user (`user_`) tag to create the API key for.
    
</dd>
</dl>

<dl>
<dd>

**resourceType:** `whopsdk.CreateAPIKeysRequestResourceType` — The type of resource that will own this API key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.ListPermissions() -> *whopsdk.ListPermissionsAPIKeysResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the catalog of permission actions that can be granted to users, apps, and API keys. Use it to choose the `permissions` for an API key or to build a permission picker. Small and returned in full on one page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.APIKeys.ListPermissions(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.Retrieve(ID) -> *whopsdk.APIKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an API key with its effective permission grants. The full secret is never returned — rotate the key if it was lost.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAPIKeysRequest{
    ID: "id",
}
client.APIKeys.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — API key ID, prefixed `apik_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.Delete(ID) -> *whopsdk.DeleteAPIKeysResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently revokes an API key; requests using its secret stop authenticating immediately. Default and agent-backend keys cannot be deleted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAPIKeysRequest{
    ID: "id",
}
client.APIKeys.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — API key ID, prefixed `apik_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.Update(ID, request) -> *whopsdk.APIKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an API key's name, permissions, API version, expiration, or IP allowlist. Fields that are omitted keep their current value; default keys cannot be modified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAPIKeysRequest{
    ID: "id",
}
client.APIKeys.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — API key ID, prefixed `apik_`.
    
</dd>
</dl>

<dl>
<dd>

**apiVersionDate:** `*whopsdk.UpdateAPIKeysRequestAPIVersionDate` — Dated API version used when requests authenticated with this key omit the `Api-Version-Date` header. New keys default to the latest version.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*string` — When the API key should stop working, as an ISO 8601 timestamp. Omit (or pass `null` on update) for a key that never expires.
    
</dd>
</dl>

<dl>
<dd>

**ipAllowlist:** `[]string` — IPv4/IPv6 CIDR ranges allowed to use this key, for example `["203.0.113.0/24"]`. Empty or `null` allows any IP.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A new human-readable name for the API key.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `*whopsdk.UpdateAPIKeysRequestPermissions` — The permissions policy for the API key: explicit permission statements, or a system role to inherit from. Statements without a `resources` array default to the owning account (Account API keys) or every key-addressable resource (App API keys).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.APIKeys.Rotate(ID) -> *whopsdk.APIKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Rotates the API key's secret, invalidating the previous secret immediately. The response is the only place the new `secret_key` is returned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RotateAPIKeysRequest{
    ID: "id",
}
client.APIKeys.Rotate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — API key ID, prefixed `apik_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Api Logs
<details><summary><code>client.APILogs.List() -> *whopsdk.ListAPILogsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the requests served by Whop's API with the account's API keys, newest first — every surface (GraphQL, REST, and native /api/v1), reads and failed requests included.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAPILogsRequest{}
client.APILogs.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account (biz_*) whose API logs to list. Defaults to the authenticated account.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return requests served at or after this ISO 8601 timestamp. Defaults to 7 days before created_before, or 7 days ago.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return requests served before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**operationName:** `*string` — Only return requests for this operation, matched exactly against the operation_name shown on each log row (for example api/v1/products#create).
    
</dd>
</dl>

<dl>
<dd>

**httpMethod:** `*whopsdk.ListAPILogsRequestHTTPMethod` — Only return requests made with this HTTP method.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAPILogsRequestStatus` — Only return requests that finished with this status.
    
</dd>
</dl>

<dl>
<dd>

**apiKeyID:** `*string` — Only return requests made with this API key (apik_…).
    
</dd>
</dl>

<dl>
<dd>

**minDurationMs:** `*int` — Only return requests that took at least this many milliseconds.
    
</dd>
</dl>

<dl>
<dd>

**maxDurationMs:** `*int` — Only return requests that took at most this many milliseconds.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## App Builds
<details><summary><code>client.AppBuilds.List() -> *whopsdk.ListAppBuildsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of build artifacts for an app, newest first, with optional platform, status, and creation-date filters.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAppBuildsRequest{
    AppID: "app_id",
}
client.AppBuilds.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**appID:** `string` — The app to list builds for, prefixed `app_`.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*whopsdk.ListAppBuildsRequestPlatform` — Filter builds by target platform.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAppBuildsRequestStatus` — Filter builds by review status.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*whopsdk.ListAppBuildsRequestCreatedBefore` — Only return builds created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*whopsdk.ListAppBuildsRequestCreatedAfter` — Only return builds created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AppBuilds.Create(request) -> *whopsdk.AppBuild</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Uploads a new build artifact for an app. Upload the file first with `POST /files` or a direct upload, then reference it in `attachment`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAppBuildsRequest{
    Attachment: &whopsdk.CreateAppBuildsRequestAttachment{},
    Checksum: "xxxxxxxxxxxxxxx",
    Platform: whopsdk.CreateAppBuildsRequestPlatformIos,
}
client.AppBuilds.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**appID:** `*string` — The app to create the build for, prefixed `app_`. Defaults to the app behind the presented credential.
    
</dd>
</dl>

<dl>
<dd>

**attachment:** `*whopsdk.CreateAppBuildsRequestAttachment` — The uploaded build file: pass `id` for an existing file or `direct_upload_id` for a completed direct upload. iOS and Android builds take a .zip bundle; web builds take a JavaScript file or a .zip archive of the hosted site.
    
</dd>
</dl>

<dl>
<dd>

**checksum:** `string` — A client-generated checksum of the build file, used to verify file integrity when unpacked.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.CreateAppBuildsRequestPlatform` — The target platform for the build.
    
</dd>
</dl>

<dl>
<dd>

**sourceAttachment:** `*whopsdk.CreateAppBuildsRequestSourceAttachment` — An optional compressed archive (.zip or .gz) of the source code that produced this build, stored alongside the build so it can be downloaded later. Referenced like `attachment`, and must be a different file.
    
</dd>
</dl>

<dl>
<dd>

**supportedAppViewTypes:** `[]whopsdk.CreateAppBuildsRequestSupportedAppViewTypesItem` — The view types this build supports. Only list the ones its code implements.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AppBuilds.Retrieve(ID) -> *whopsdk.AppBuild</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing app build.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAppBuildsRequest{
    ID: "id",
}
client.AppBuilds.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App build ID, prefixed `abld_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AppBuilds.Promote(ID) -> *whopsdk.AppBuild</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Promotes a draft or approved app build to production so it becomes the active version served to users. Draft builds enter review first. The response is 200 when the build is in production. The response is 202 when the files of a hosted build are still being stored. The build then goes to production by itself, even when another build was promoted in the meantime. To control the order, wait for `is_production` before you promote another build. Read `GET /app_builds/{id}` to follow it: `is_production` is true when the build is live. The status is `rejected`, with a `review_message`, when the build cannot be served.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PromoteAppBuildsRequest{
    ID: "id",
}
client.AppBuilds.Promote(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App build ID, prefixed `abld_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## App Installations
<details><summary><code>client.AppInstallations.List() -> *whopsdk.ListAppInstallationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists app installations, newest first. An app's API key lists the accounts that installed it. An account lists the apps installed on it; a user passes that account's `account_id`. The developer of an app lists every installation of it by passing `app_id`. Uninstalled apps, deleted apps and deleted accounts are left out.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAppInstallationsRequest{}
client.AppInstallations.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return installations on this account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**appID:** `*string` — Only return installations of this app, prefixed `app_`. Pass your own app's ID to list the accounts that installed it.
    
</dd>
</dl>

<dl>
<dd>

**viewType:** `*whopsdk.ListAppInstallationsRequestViewType` — Only return installations of apps that have this view, such as `dashboard` for apps shown in a business's dashboard.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Only return the installation with this `external_id`, the installed app's own identifier for it. Only the app and its developer can filter by it.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return installations created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return installations created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**requestingReauthorization:** `*bool` — When `true`, only return installations whose app asks for permissions the account hasn't approved yet. When `false`, only return the others.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAppInstallationsRequestOrder` — Field to sort installations by. `name` sorts by app name, and only when listing the apps installed on one account.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAppInstallationsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AppInstallations.Retrieve(ID) -> *whopsdk.AppInstallation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an app installation, with the metadata the app stores on it. The app, its developer and the account it's installed on can retrieve it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAppInstallationsRequest{
    ID: "id",
}
client.AppInstallations.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App installation ID, prefixed `aag_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AppInstallations.Update(ID, request) -> *whopsdk.AppInstallation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the `metadata` and `external_id` your app keeps on an installation. Only the metadata keys you send change, so separate jobs can each keep their own keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAppInstallationsRequest{
    ID: "id",
}
client.AppInstallations.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App installation ID, prefixed `aag_`.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your app's own identifier for this installation, such as the ID of the linked account in another system, or `null` when none is set. At most 255 characters and unique across your app's installations, so you can find an installation with `GET /app_installations?external_id=`; setting one another installation already has returns a `409`. Only the app and its developer see it; for the account the app is installed on it is always `null`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Metadata keys to set, as string values. A key set to `null` is removed and keys you leave out don't change; an empty object clears every key. At most 50 keys; keys are at most 100 characters and values at most 500.
    
</dd>
</dl>

<dl>
<dd>

**websiteScript:** `*whopsdk.UpdateAppInstallationsRequestWebsiteScript` — The account's choice of websites the app adds its script to. Only a signed-in team member of the account can change it, not the app.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Apps
<details><summary><code>client.Apps.List() -> *whopsdk.ListAppsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists published apps approved for the app store without authentication. With `account_id` and developer access, also includes unpublished apps that the account owns. Public website discovery includes built official blueprints and built, live community blueprints that Whop recommends.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAppsRequest{}
client.Apps.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return apps created by this account (`biz_` tag). With developer access to the account this includes its unlisted and hidden apps.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*whopsdk.ListAppsRequestAppType` — Filter apps by the type of end-user they are built for. Apps of type `website` are left out unless you ask for them by name.
    
</dd>
</dl>

<dl>
<dd>

**viewType:** `*whopsdk.ListAppsRequestViewType` — Only return apps supporting this view type, such as `dashboard` or `hub`.
    
</dd>
</dl>

<dl>
<dd>

**verified:** `*bool` — Only return apps whose Whop verification status matches this value. Omit this filter to include every verification status the caller can see.
    
</dd>
</dl>

<dl>
<dd>

**verifiedAppsOnly:** `*bool` — Legacy compatibility filter. Use `verified` for field equality. `true` returns verified apps; clients pinned before `2026-08-25-2` retain the earlier public website discovery behavior.
    
</dd>
</dl>

<dl>
<dd>

**recommended:** `*bool` — Only return apps Whop recommends (or, with `false`, only those it does not), independently of verification status.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — A search string matched against app names.
    
</dd>
</dl>

<dl>
<dd>

**productCategory:** `*string` — Only return apps whose `product_category` is this product category, such as `pressure_washing`. An unknown product category is rejected.
    
</dd>
</dl>

<dl>
<dd>

**businessType:** `*string` — Only return apps whose `product_category` sits under this business type in Whop's business taxonomy, such as `services`. A blueprint whose `product_category` sits under several is returned under its account's `business_type` when that is one of them. An unknown business type is rejected.
    
</dd>
</dl>

<dl>
<dd>

**industryType:** `*string` — Only return apps whose `product_category` sits under this industry type of `business_type`, such as `exterior_cleaning`. Requires `business_type`. An industry type outside it is rejected.
    
</dd>
</dl>

<dl>
<dd>

**marketplaceCategoryRoute:** `*string` — Only return apps in this app store category. Use a `route` from `GET /apps/categories`, such as `business-productivity`. An unknown route is rejected.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAppsRequestOrder` — The field to sort apps by. Defaults to discoverable_at, showing the most recently published apps first. `template_usage` ranks Whop-verified apps first, then by how many businesses created apps from each app as a template. `template_recent_sales` ranks them by how many of those businesses processed a payment in the last 24 hours, recounted hourly, breaking ties by `template_usage`.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAppsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Create(request) -> *whopsdk.App</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Registers a new app on the Whop developer platform. Apps provide custom experiences that can be added to products.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAppsRequest{
    Name: "Shine Time Booking",
}
client.Apps.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to create the app for (`biz_` tag). Defaults to the account behind the presented credential.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*whopsdk.CreateAppsRequestAppType` — The type of app to create. Defaults to `b2c_app`.
    
</dd>
</dl>

<dl>
<dd>

**baseURL:** `*string` — The base production URL where the app is hosted, such as `https://myapp.example.com`.
    
</dd>
</dl>

<dl>
<dd>

**domainID:** `*string` — A domain on the account (`dom_` tag) to serve the app at, such as a whop.site address claimed with `POST /domains`. Required with `template_id`.
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*whopsdk.CreateAppsRequestIcon` — The icon image for the app in PNG, JPEG, or GIF format, referencing an uploaded file: `{ id }` for an existing attachment or `{ direct_upload_id }` for a new direct upload.
    
</dd>
</dl>

<dl>
<dd>

**importedFromURL:** `*string` — The address of the existing website this app is imported from, such as `https://shop.example.com`. Must be an `http` or `https` URL.
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — The display name for the app, shown to users on the app store and product pages.
    
</dd>
</dl>

<dl>
<dd>

**redirectURIs:** `[]string` — The whitelisted OAuth callback URLs that users are redirected to after authorizing the app.
    
</dd>
</dl>

<dl>
<dd>

**route:** `*string` — Deprecated: claim an address with `POST /domains` and pass `domain_id`. The subdomain route where the app's hosted web builds are served, such as `myapp` for myapp.whop.site.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Retrieve(ID) -> *whopsdk.App</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an app by ID, claimed route, active verified custom hostname, or proxy domain id. Authentication is optional; credential fields stay `null` unless you have the matching developer permission on the owning account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAppsRequest{
    ID: "id",
}
client.Apps.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App ID (prefixed `app_`). Retrieval also accepts the app's claimed route, an active verified custom hostname, or its proxy domain id. A custom hostname returns `404` when its assignment is inactive or the app or its owning account is deleted.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Delete(ID) -> *whopsdk.DeleteAppsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an app. The app stops resolving within seconds — a website's site stops serving, and any claimed subdomain is reserved for a month before it can be claimed again.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAppsRequest{
    ID: "id",
}
client.Apps.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App ID (prefixed `app_`). Retrieval also accepts the app's claimed route, an active verified custom hostname, or its proxy domain id. A custom hostname returns `404` when its assignment is inactive or the app or its owning account is deleted.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Update(ID, request) -> *whopsdk.App</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the settings, metadata, or status of an app. Fields that are omitted keep their current value.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAppsRequest{
    ID: "id",
}
client.Apps.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App ID (prefixed `app_`). Retrieval also accepts the app's claimed route, an active verified custom hostname, or its proxy domain id. A custom hostname returns `404` when its assignment is inactive or the app or its owning account is deleted.
    
</dd>
</dl>

<dl>
<dd>

**appStoreDescription:** `*string` — The detailed description shown on the app store's in-depth app view page.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*whopsdk.UpdateAppsRequestAppType` — The type of end-user the app is built for. Cannot be changed on an app whose type is already `website`.
    
</dd>
</dl>

<dl>
<dd>

**baseURL:** `*string` — The base production URL where the app is hosted. Set to `null` to take the app proxy offline.
    
</dd>
</dl>

<dl>
<dd>

**categoryID:** `*string` — The App Store category of a business app. Pass an `mcat_` ID from `GET /apps/categories?app_type=b2b_app`, or `null` to clear it. Omit it to keep the current category. Setting a category needs the app to have an App Store product.
    
</dd>
</dl>

<dl>
<dd>

**dashboardPath:** `*string` — The URL path for the account dashboard view.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A short description of the app shown in listings and search results.
    
</dd>
</dl>

<dl>
<dd>

**discoverPath:** `*string` — The URL path for the discover view.
    
</dd>
</dl>

<dl>
<dd>

**experiencePath:** `*string` — The URL path for the member-facing hub view, such as `/experiences/[experienceId]`.
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*whopsdk.UpdateAppsRequestIcon` — The icon image for the app in PNG, JPEG, or GIF format, referencing an uploaded file: `{ id }` for an existing attachment or `{ direct_upload_id }` for a new direct upload.
    
</dd>
</dl>

<dl>
<dd>

**importedFromURL:** `*string` — The address of the existing website this app is imported from, such as `https://shop.example.com`. Must be an `http` or `https` URL. Set to `null` to clear it.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The display name for the app, shown to users on the app store and product pages.
    
</dd>
</dl>

<dl>
<dd>

**oauthClientType:** `*whopsdk.UpdateAppsRequestOauthClientType` — How the app authenticates at the OAuth token endpoint.
    
</dd>
</dl>

<dl>
<dd>

**openapiPath:** `*string` — The URL path to the app's OpenAPI spec file (requires the ai_chat capability).
    
</dd>
</dl>

<dl>
<dd>

**perInstallSchedule:** `*string` — Five-field cron expression, read in UTC, on which Whop runs the production web build's `scheduled()` export once for every installation, with the installation in `ctx.props.app_installation`. It must fire at least once and no more often than every 15 minutes. Slots are skipped while the app has no production web build with a server entry. Set to `null` or an empty string to stop the per-install schedule.
    
</dd>
</dl>

<dl>
<dd>

**productionAndroidBuildID:** `*string` — The app build (`abld_` tag) to serve as the Android production build, or `null` to unassign it. Same rules as `production_web_build_id`.
    
</dd>
</dl>

<dl>
<dd>

**productionIosBuildID:** `*string` — The app build (`abld_` tag) to serve as the iOS production build, or `null` to unassign it. Same rules as `production_web_build_id`.
    
</dd>
</dl>

<dl>
<dd>

**productionWebBuildID:** `*string` — The app build (`abld_` tag) to serve as the web production build, or `null` to unassign it. The build must belong to this app, target web, and be in the draft or approved status; a draft build is queued for approval and takes over once approved. Requires the `developer:manage_builds` scope.
    
</dd>
</dl>

<dl>
<dd>

**redirectURIs:** `[]string` — The whitelisted OAuth callback URLs users are redirected to after authorizing the app.
    
</dd>
</dl>

<dl>
<dd>

**requiredScopes:** `[]string` — The OAuth scopes the app requests from users when they install it.
    
</dd>
</dl>

<dl>
<dd>

**route:** `*string` — The subdomain route where the app's hosted web builds are served.
    
</dd>
</dl>

<dl>
<dd>

**schedule:** `*string` — Five-field cron expression, read in UTC, on which Whop runs the production web build's `scheduled()` export once per slot, such as `* /15 * * * *`. It must fire at least once. Slots are skipped while the app has no production web build with a server entry. Set to `null` or an empty string to stop the global schedule.
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `map[string]any` — Secrets to add or overwrite on the app, as an object of string values. Keys not included are left untouched; pass null or an empty string as the value to delete a secret. Encrypted at rest and injected into the app's hosted server runtime.
    
</dd>
</dl>

<dl>
<dd>

**skillsPath:** `*string` — The URL path to the app's skills directory (requires the ai_chat capability).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.UpdateAppsRequestStatus` — Controls whether the app is published on Whop discovery or accessible only through its direct link. Publishing requires a name, icon, and description.
    
</dd>
</dl>

<dl>
<dd>

**websiteScriptURL:** `*string` — The `https` address of the script Whop adds to the websites of each business that lets this app add its script, such as `https://cdn.example.com/pixel.js`. Set to `null` to stop adding it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Deploy(ID, request) -> *whopsdk.AppDeployment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Builds the app's current source and ships it. Returns the run it started, so the caller can render progress from this response and then follow it on the app's `deployment` field. Only one deployment runs per app at a time — calling this while one is in flight reports that run rather than starting a second, and calling it with nothing to publish reports that instead of starting one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeployAppsRequest{
    ID: "id",
}
client.Apps.Deploy(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The app to deploy, prefixed `app_`.
    
</dd>
</dl>

<dl>
<dd>

**draft:** `*bool` — Upload the build without making it live. Defaults to `false`, which deploys and promotes in one step.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.Logs(ID) -> *whopsdk.LogsAppsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists a hosted app's server runtime logs, most recent first: console output, uncaught exceptions, and failed-request summaries captured on whop.site hosting. Logs are retained for 7 days.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.LogsAppsRequest{
    ID: "id",
}
client.Apps.Logs(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the app, which will look like app_*************.
    
</dd>
</dl>

<dl>
<dd>

**appBuildID:** `*string` — Only return logs from this build.
    
</dd>
</dl>

<dl>
<dd>

**level:** `*whopsdk.LogsAppsRequestLevel` — Only return console lines of this level.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Only return logs whose message contains this text (case-insensitive).
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Start of the time window as an ISO 8601 timestamp. Defaults to 7 days before created_before.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — End of the time window as an ISO 8601 timestamp. Defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Apps.UpdatePermissions(ID, request) -> *whopsdk.App</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replaces the set of permissions the app requests from users when they install it. Requires a user session: the `developer:update_app_authorization` scope cannot be delegated to API keys. Sensitive permissions require step-up verification.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdatePermissionsAppsRequest{
    ID: "id",
    RequestedPermissions: []*whopsdk.UpdatePermissionsAppsRequestRequestedPermissionsItem{
        &whopsdk.UpdatePermissionsAppsRequestRequestedPermissionsItem{
            Action: "company:basic:read",
            IsRequired: true,
            Justification: "Reads basic account info to render the dashboard home.",
        },
    },
}
client.Apps.UpdatePermissions(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — App ID, prefixed `app_`.
    
</dd>
</dl>

<dl>
<dd>

**requestedPermissions:** `[]*whopsdk.UpdatePermissionsAppsRequestRequestedPermissionsItem` — The full set of permissions the app requests on install; permissions not listed are removed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Audiences
<details><summary><code>client.Audiences.List() -> *whopsdk.ListAudiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's custom and lookalike audiences.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAudiencesRequest{
    AccountID: "account_id",
}
client.Audiences.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**audienceID:** `*string` — Audience ID, prefixed `adaud_`, used to filter the response to one audience.
    
</dd>
</dl>

<dl>
<dd>

**audienceType:** `*whopsdk.ListAudiencesRequestAudienceType` — Filter by custom or lookalike audiences.
    
</dd>
</dl>

<dl>
<dd>

**sourceType:** `*whopsdk.ListAudiencesRequestSourceType` — Filter by uploaded customer lists, Whop People filters, or social engagement.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Audiences.Create(request) -> *whopsdk.CreateAudiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a custom audience from a CSV or Whop People filters, or lookalikes of an existing audience. Processing is asynchronous.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAudiencesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.Audiences.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**audienceType:** `*whopsdk.CreateAudiencesRequestAudienceType` — Audience type. Defaults to `custom`.
    
</dd>
</dl>

<dl>
<dd>

**autoRefresh:** `*bool` — People audiences only. When `true`, the default, Whop rebuilds membership twice a day. When `false`, the audience keeps the people it matched at creation. You cannot change it later.
    
</dd>
</dl>

<dl>
<dd>

**columnMapping:** `*whopsdk.CreateAudiencesRequestColumnMapping` — CSV audiences only. The CSV header for each identity field. Map `email`, `phone`, or both.
    
</dd>
</dl>

<dl>
<dd>

**count:** `*int` — Lookalikes only. Number of lookalike audiences to create, from 1 to 6.
    
</dd>
</dl>

<dl>
<dd>

**fileID:** `*string` — CSV audiences only. File ID of the CSV, prefixed `file_`, from `POST /files`.
    
</dd>
</dl>

<dl>
<dd>

**filters:** `map[string]any` — People audiences only. The filters that define membership, with the same keys as `GET /people`. `event_from` and `event_to` stay fixed when the audience rebuilds. For a rolling window, use `event_within_days`, `first_seen_within_days`, or `last_seen_within_days`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Audience display name. Required for custom audiences. Lookalikes take their name from the source audience.
    
</dd>
</dl>

<dl>
<dd>

**percentage:** `*int` — Lookalikes only. Total reach as a whole percent, from 1 to 20. It must divide evenly by `count`. For example, 3 audiences at 6% make the 0 to 2%, 2 to 4%, and 4 to 6% bands.
    
</dd>
</dl>

<dl>
<dd>

**sourceAudienceID:** `*string` — Lookalikes only. The ready custom audience to build from, prefixed `adaud_`. It must have at least 100 people.
    
</dd>
</dl>

<dl>
<dd>

**sourceType:** `*whopsdk.CreateAudiencesRequestSourceType` — Custom audience source. Defaults to `people_filter` when `filters` is set, otherwise `csv_upload`. Send only that source's fields.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Audiences.Delete(ID) -> *whopsdk.DeleteAudiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an audience so it is no longer available for targeting.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAudiencesRequest{
    ID: "id",
}
client.Audiences.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Audience ID, prefixed `adaud_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Audiences.Update(ID, request) -> *whopsdk.Audience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Renames an audience. For an audience built from People filters that keeps itself up to date, pass `filters` to replace them, which rebuilds membership immediately. Whether an audience auto refreshes is set when it is created.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAudiencesRequest{
    ID: "id",
}
client.Audiences.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Audience ID, prefixed `adaud_`.
    
</dd>
</dl>

<dl>
<dd>

**filters:** `map[string]any` — Replaces the People filters that define membership. The whole definition is replaced rather than merged, so send every filter you want to keep — a filter you leave out stops applying. Keys and values are the ones `GET /people` accepts, such as an `os` of `iOS` or a `country` of `US`, and at least one filter is required. Date filters must be rolling windows — `first_seen_within_days` or `last_seen_within_days` — so the audience re-anchors every time it rebuilds; fixed dates such as `first_seen_after` are rejected, as is `audience_id`. An array value holds at most 500 items, and each value at most 10 KB. Only an audience with a `source_type` of `people_filter` and `auto_refresh` of `true` accepts filters: an uploaded list has no filters to replace, and with auto refresh off the audience keeps the people it matched when it was built, so create a new audience instead.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — New audience display name. A blank value is ignored rather than clearing the name.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Audiences.AddPeople(ID, request) -> *whopsdk.Audience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds users from a new CSV file to an existing uploaded custom audience. The file uses the audience's saved column mapping, processing happens in the background, and existing audience members remain unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AddPeopleAudiencesRequest{
    ID: "id",
    FileID: "file_xxxxxxxxxxxxxx",
}
client.Audiences.AddPeople(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Audience ID, prefixed `adaud_`.
    
</dd>
</dl>

<dl>
<dd>

**fileID:** `string` — The new customer CSV — a file id (`file_...`) returned by `POST /files`. Its headers must match the audience's saved column mapping.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AuthorizedUsers
<details><summary><code>client.AuthorizedUsers.List() -> *whopsdk.ListAuthorizedUsersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authorized users on an account's team.

Required permissions:
 - `company:authorized_user:read`
 - `member:email:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAuthorizedUsersRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    UserID: whopsdk.String(
        "user_xxxxxxxxxxxxx",
    ),
    CreatedBefore: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    CreatedAfter: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.AuthorizedUsers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Filter results to a specific user to check if they are an authorized team member.
    
</dd>
</dl>

<dl>
<dd>

**role:** `*whopsdk.AuthorizedUserRoles` 
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only return authorized users created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only return authorized users created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company to list authorized users for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AuthorizedUsers.Create(request) -> *whopsdk.AuthorizedUser</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a user to an account's team as an authorized user with the given role.

Required permissions:
 - `authorized_user:create`
 - `member:email:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAuthorizedUsersRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Role: whopsdk.GrantableAuthorizedUserRolesOwner,
    UserID: "user_xxxxxxxxxxxxx",
}
client.AuthorizedUsers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The ID of the company to add the authorized user to.
    
</dd>
</dl>

<dl>
<dd>

**elevation:** `*whopsdk.CreateAuthorizedUsersRequestElevation` — Re-authentication proof required to perform this sensitive action.
    
</dd>
</dl>

<dl>
<dd>

**role:** `whopsdk.GrantableAuthorizedUserRoles` — The role to assign to the authorized user within the company. Supported roles: 'moderator', 'sales_manager'.
    
</dd>
</dl>

<dl>
<dd>

**sendEmails:** `*bool` — Whether to send notification emails to the user on creation.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — The ID of the user to add as an authorized user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AuthorizedUsers.Retrieve(ID) -> *whopsdk.AuthorizedUser</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing authorized user.

Required permissions:
 - `company:authorized_user:read`
 - `member:email:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAuthorizedUsersRequest{
    ID: "ausr_xxxxxxxxxxxxx",
}
client.AuthorizedUsers.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the authorized user to retrieve. Team member IDs may start with `ausr_` or `mber_`. Treat them as opaque.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AuthorizedUsers.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes an authorized user from an account's team.

Required permissions:
 - `authorized_user:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAuthorizedUsersRequest{
    ID: "ausr_xxxxxxxxxxxxx",
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.AuthorizedUsers.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the authorized user or user to remove. Team member IDs may start with `ausr_` or `mber_`. Treat them as opaque.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The ID of the company the authorized user belongs to. Optional if the authorized user ID is provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Automation Enrollments
<details><summary><code>client.AutomationEnrollments.List() -> *whopsdk.ListAutomationEnrollmentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists members' enrollments in automations, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAutomationEnrollmentsRequest{}
client.AutomationEnrollments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only this account's enrollments, prefixed `biz_`. Defaults to the credential's account, or every account a user can read.
    
</dd>
</dl>

<dl>
<dd>

**automationID:** `*string` — Only this automation's enrollments, prefixed `ato_`.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — Only this member's enrollments, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAutomationEnrollmentsRequestStatus` — Only enrollments with this status.
    
</dd>
</dl>

<dl>
<dd>

**version:** `*int` — Only members on this automation version.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAutomationEnrollmentsRequestOrder` — Field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAutomationEnrollmentsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationEnrollments.Retrieve(ID) -> *whopsdk.AutomationEnrollment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a member's enrollment in an automation, with the step they're waiting on.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAutomationEnrollmentsRequest{
    ID: "id",
}
client.AutomationEnrollments.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation enrollment ID, prefixed `atoe_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationEnrollments.Cancel(ID) -> *whopsdk.AutomationEnrollment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels an `active` enrollment: the member gets none of the automation's remaining steps, and their enrollment becomes `canceled`. The member can enroll in the automation again later.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelAutomationEnrollmentsRequest{
    ID: "id",
}
client.AutomationEnrollments.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation enrollment ID, prefixed `atoe_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Automation Steps
<details><summary><code>client.AutomationSteps.List() -> *whopsdk.ListAutomationStepsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists automation steps. With `automation_id`, lists one version of that automation in the order its steps run: the draft version unless `version` names another. The steps on each branch of a `logic_branch` step come directly after it. Without it, lists the steps of every version of every automation, newest first. Steps get new IDs at every publish, so list them again afterwards and match them up by `key`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAutomationStepsRequest{}
client.AutomationSteps.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**automationID:** `*string` — Only this automation's steps, in run order, prefixed `ato_`. `order` doesn't apply.
    
</dd>
</dl>

<dl>
<dd>

**version:** `*int` — With `automation_id`, the version to list, such as its `published_version`. Defaults to its `draft_version`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Without `automation_id`, only this account's steps, prefixed `biz_`. Defaults to the credential's account, or every account a user can read.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAutomationStepsRequestOrder` — Field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAutomationStepsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationSteps.Create(request) -> *whopsdk.AutomationStep</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a step to an automation's draft version, directly after `previous_step_id`, or first when it's left out. The step that held that position now runs after the new one, on the first branch of a new `logic_branch` step. Steps can't be moved, so add each one where it belongs. Setting `source_code` also needs every read permission listed for previewing a step, which the step's code reads the account with.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAutomationStepsRequest{
    ActionType: whopsdk.CreateAutomationStepsRequestActionTypeWait,
    AutomationID: "ato_xxxxxxxxxxxxxx",
}
client.AutomationSteps.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actionType:** `whopsdk.CreateAutomationStepsRequestActionType` — What the step does: `wait` holds the member for `config.delay_seconds`, `email` emails them, and `message` sends them a message from a team member. `logic_branch` sends them down one of `config.branches`. A draft step can switch between `email` and `message`, which clears `config.sender_id`. A `wait` or a `logic_branch` can't become another kind of step, or the other way round.
    
</dd>
</dl>

<dl>
<dd>

**automationID:** `string` — ID of the automation to add the step to, prefixed `ato_`.
    
</dd>
</dl>

<dl>
<dd>

**config:** `*whopsdk.AutomationStepConfig` 
    
</dd>
</dl>

<dl>
<dd>

**previousStepBranch:** `*string` — The branch of `previous_step_id` the new step runs on, as that step's `config.branches` spells it. Required when the previous step is a `logic_branch`.
    
</dd>
</dl>

<dl>
<dd>

**previousStepID:** `*string` — ID of the draft step the new one runs after, prefixed `atos_`. Leave it out to make the new step run first.
    
</dd>
</dl>

<dl>
<dd>

**sourceCode:** `*string` — An `email` or `message` step's code: a TSX module whose default export gets the member and returns `message.send()` or `message.skip()` from `whop:message`. `message.exit()` is deprecated. To take members out of the automation, use a `logic_branch` step with a branch that has no steps. An `email` step sends its `subject`, its `react` element as the body and its `text` as the plain-text part. A `message` step sends its `text`. The code can import `react` and `@react-email/components`. It reads the account through the `whop` client from `whop:message`, which can only read. That client holds every account-level `:read` permission that both the admin role and Whop AI hold, except `payout:account:read`, as listed for previewing a step. Setting it, or previewing the step, needs every one of those permissions. A `logic_branch` step's code returns one of `config.branches`. Up to 64,000 characters. `null` on a `wait`, and until it is written.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationSteps.Retrieve(ID) -> *whopsdk.AutomationStep</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an automation step, with how many members are waiting for it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAutomationStepsRequest{
    ID: "id",
}
client.AutomationSteps.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation step ID, prefixed `atos_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationSteps.Delete(ID) -> *whopsdk.AutomationStep</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a step of the draft version. The step after it runs in its place. Deleting a `logic_branch` step also deletes the steps on its branches. Members already in the automation aren't affected until the draft is published.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAutomationStepsRequest{
    ID: "id",
}
client.AutomationSteps.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation step ID, prefixed `atos_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationSteps.Update(ID, request) -> *whopsdk.AutomationStep</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Edits a step of the draft version. A published version's steps never change. Edit the same `key` in the draft instead. `previous_step_id` and `previous_step_branch` can't change. Setting `source_code` also needs every read permission listed for previewing a step, which the step's code reads the account with.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAutomationStepsRequest{
    ID: "id",
}
client.AutomationSteps.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation step ID, prefixed `atos_`.
    
</dd>
</dl>

<dl>
<dd>

**actionType:** `*whopsdk.UpdateAutomationStepsRequestActionType` — What the step does: `wait` holds the member for `config.delay_seconds`, `email` emails them, and `message` sends them a message from a team member. `logic_branch` sends them down one of `config.branches`. A draft step can switch between `email` and `message`, which clears `config.sender_id`. A `wait` or a `logic_branch` can't become another kind of step, or the other way round.
    
</dd>
</dl>

<dl>
<dd>

**config:** `*whopsdk.AutomationStepConfig` 
    
</dd>
</dl>

<dl>
<dd>

**sourceCode:** `*string` — An `email` or `message` step's code: a TSX module whose default export gets the member and returns `message.send()` or `message.skip()` from `whop:message`. `message.exit()` is deprecated. To take members out of the automation, use a `logic_branch` step with a branch that has no steps. An `email` step sends its `subject`, its `react` element as the body and its `text` as the plain-text part. A `message` step sends its `text`. The code can import `react` and `@react-email/components`. It reads the account through the `whop` client from `whop:message`, which can only read. That client holds every account-level `:read` permission that both the admin role and Whop AI hold, except `payout:account:read`, as listed for previewing a step. Setting it, or previewing the step, needs every one of those permissions. A `logic_branch` step's code returns one of `config.branches`. Up to 64,000 characters. `null` on a `wait`, and until it is written.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AutomationSteps.Preview(ID, request) -> *whopsdk.AutomationStepPreview</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Runs an `email`, `message` or `logic_branch` step's code for one member, as if they had reached it. Returns what it would send, or the branch it would take. Nothing is sent. The step's code reads the account with every account-level `:read` permission that both the admin role and Whop AI hold, except `payout:account:read`. So previewing, like setting `source_code`, needs `automation:write` and every one of those permissions. OAuth apps can't be granted all of them, so they can't preview or set step code.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PreviewAutomationStepsRequest{
    ID: "id",
    MemberID: "mber_xxxxxxxxxxxxxx",
}
client.AutomationSteps.Preview(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation step ID, prefixed `atos_`.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `string` — The member to preview the step for, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**triggerResourceID:** `*string` — ID of the record the automation's trigger event was about for this member, such as a `pay_` payment.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Automations
<details><summary><code>client.Automations.List() -> *whopsdk.ListAutomationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists automations, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListAutomationsRequest{}
client.Automations.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only this account's automations, prefixed `biz_`. Defaults to the credential's account, or every account a user can read.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListAutomationsRequestStatus` — Only automations with this status.
    
</dd>
</dl>

<dl>
<dd>

**triggerEvent:** `*whopsdk.ListAutomationsRequestTriggerEvent` — Only automations this webhook event enrolls into.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListAutomationsRequestOrder` — Field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListAutomationsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Create(request) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an automation, `stopped`, with an empty draft version. Add steps with `POST /automation_steps`, then publish it with `POST /automations/{id}/publish`, which makes it `active`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateAutomationsRequest{
    Name: "Welcome",
}
client.Automations.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Required for user credentials; otherwise defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — The automation's name, shown on the dashboard. Up to 255 characters.
    
</dd>
</dl>

<dl>
<dd>

**triggerEvent:** `*whopsdk.CreateAutomationsRequestTriggerEvent` — The webhook event that enrolls the member it's about, such as `payment.succeeded`. `null` for an automation that only `POST /automations/{id}/trigger` enrolls into. Fixed once the automation has been published.
    
</dd>
</dl>

<dl>
<dd>

**triggerFilter:** `map[string]*whopsdk.CreateAutomationsRequestTriggerFilterValue` — Webhook body fields the triggering event must match to enroll its member. `null` for every event. Each key is a dotted path into the trigger event's webhook `data`, such as `product.id`, and takes a value or a list of values. An event must match one value of every path. For `events.created`, paths go into one entry of the webhook's `events`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Retrieve(ID) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an automation, with how many members are in it now and how many times members have enrolled in it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveAutomationsRequest{
    ID: "id",
}
client.Automations.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation ID, prefixed `ato_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Delete(ID) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an automation. It stops enrolling members, and every member in it stops.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteAutomationsRequest{
    ID: "id",
}
client.Automations.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation ID, prefixed `ato_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Update(ID, request) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Renames an automation, changes its trigger event before its first publish, sets its secrets, or changes its status. Changing `secrets` or `status` also needs `automation:manage`. Use `POST /automations/{id}/publish` to publish the draft, and the steps endpoints to change what it does.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateAutomationsRequest{
    ID: "id",
}
client.Automations.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation ID, prefixed `ato_`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The automation's name, shown on the dashboard. Up to 255 characters.
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `map[string]*string` — Secrets to set, by name, merged into the automation's: a name set to `null` is removed. Step code reads them as environment variables, and no endpoint returns their values. Names are uppercase letters, digits and underscores, starting with a letter, up to 64 characters. Up to 50 secrets, each up to 4 KB.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.UpdateAutomationsRequestStatus` — `active` enrolls members and runs their steps. `closed` stops new enrollments and lets members already in it finish. `stopped` stops new enrollments and ends every member's enrollment. `active` and `closed` need a published version.
    
</dd>
</dl>

<dl>
<dd>

**triggerEvent:** `*whopsdk.UpdateAutomationsRequestTriggerEvent` — The webhook event that enrolls the member it's about, such as `payment.succeeded`. `null` for an automation that only `POST /automations/{id}/trigger` enrolls into. Fixed once the automation has been published.
    
</dd>
</dl>

<dl>
<dd>

**triggerFilter:** `map[string]*whopsdk.UpdateAutomationsRequestTriggerFilterValue` — Webhook body fields the triggering event must match to enroll its member. `null` for every event. Each key is a dotted path into the trigger event's webhook `data`, such as `product.id`, and takes a value or a list of values. An event must match one value of every path. For `events.created`, paths go into one entry of the webhook's `events`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Publish(ID) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Publishes the draft version: new members start on it, and the automation becomes `active`. Members already in the automation move onto it. A member stays on the same step when it's still there. When the draft removed that step, the member moves to the step that now follows the nearest earlier step the draft kept. The draft is then copied into the next draft version, whose steps get new IDs and keep their `key`. Every draft step's `issues` must be empty. When the draft has no edits since the last publish, no new version is made. Publishing then only makes a `closed` or `stopped` automation `active` again. Publishing requires Economic Intelligence unless this is the account's copy of a Whop default.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PublishAutomationsRequest{
    ID: "id",
}
client.Automations.Publish(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation ID, prefixed `ato_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Automations.Trigger(ID, request) -> *whopsdk.Automation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Enrolls members into an active automation at the first step of its published version: the members you name, or every member `GET /members` lists with the filters you pass, as they match now. Members already in the automation are skipped. Enrolling runs in the background, so this returns the automation right away and `active_enrollments_count` grows as members enroll.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.TriggerAutomationsRequest{
    ID: "id",
    Members: &whopsdk.TriggerAutomationsRequestMembers{
        StringList: []string{
            "mber_xxxxxxxxxxxxxx",
        },
    },
}
client.Automations.Trigger(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Automation ID, prefixed `ato_`.
    
</dd>
</dl>

<dl>
<dd>

**members:** `*whopsdk.TriggerAutomationsRequestMembers` — Who to enroll: up to 1,000 member IDs, or an object of `GET /members` filters. An empty object enrolls every member.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Bounties
<details><summary><code>client.Bounties.List() -> *whopsdk.ListBountiesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists bounties visible to the credential — for an account API key, the account's bounties including scheduled drafts; for a user token, the bounties the user can see and work.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListBountiesRequest{}
client.Bounties.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Scope the list to this account (`biz_` tag). Requires read access to the account; account API keys may pass their own account or a subaccount.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — List the bounties this user participated in (`user_` tag). Must be the authenticated user.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListBountiesRequestStatus` — Filter by lifecycle state.
    
</dd>
</dl>

<dl>
<dd>

**businessGoalType:** `*whopsdk.ListBountiesRequestBusinessGoalType` — Filter by the poster's declared goal. Bounties created before the goal taxonomy carry no goal and never match this filter.
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — Only bounties workable from this country, as an ISO 3166-1 alpha-2 code. Bounties with no country targeting are workable worldwide and always match.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Only bounties posted to this forum experience, prefixed `exp_`. An unknown experience, or one outside the caller's scope, matches nothing.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Substring match on the bounty title or ID.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only bounties created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only bounties created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListBountiesRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListBountiesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Bounties.Create(request) -> *whopsdk.Bounty</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a bounty and escrows its reward pool. Publishes immediately, or as a scheduled draft when you set `publish_at`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateBountiesRequest{
    Description: "Record one continuous pass of a full interior detail, dash to trunk, on a customer vehicle.",
    GrossRewardAmount: 40,
    Title: "Record interior detailing passes",
}
client.Bounties.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**acceptedSubmissionsLimit:** `*int` — Number of submissions that can be accepted (winner slots). Defaults to 1. The escrowed total is `gross_reward_amount` times this limit and must be at least $5.
    
</dd>
</dl>

<dl>
<dd>

**acceptedSubmissionsPerUserLimit:** `*int` — How many winner slots one worker can win. Defaults to `1`. Wins plus proofs awaiting review never exceed this number, and a worker runs one attempt at a time. Cannot exceed `accepted_submissions_limit`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account whose balance funds the bounty pool (`biz_` tag). Defaults to the caller's personal balance. Requires permission to move the account's funds.
    
</dd>
</dl>

<dl>
<dd>

**allowedCountryCodes:** `[]string` — Countries whose residents can work the bounty, as ISO 3166 alpha-2 codes. Empty means worldwide.
    
</dd>
</dl>

<dl>
<dd>

**businessGoalType:** `*whopsdk.CreateBountiesRequestBusinessGoalType` — What the poster wants the work to achieve, declared once here.
    
</dd>
</dl>

<dl>
<dd>

**captureSpec:** `*whopsdk.CreateBountiesRequestCaptureSpec` — Per-bounty overrides of the served capture contract. Only accepted when `business_goal_type` is `data_capture`; omitted fields keep the platform defaults, and the resulting contract is echoed back as `capture_spec` on the bounty.
    
</dd>
</dl>

<dl>
<dd>

**description:** `string` — Full task instructions shown to workers.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Experience to host the bounty in (`exp_` tag). Any visibility — public for an open bounty, private for an invited one. Required unless account_id is set, in which case the bounty anchors in that account's public forum.
    
</dd>
</dl>

<dl>
<dd>

**frequency:** `*whopsdk.CreateBountiesRequestFrequency` — How often the schedule creates a new bounty. Each occurrence is a separate bounty. Defaults to `once`; only applies with `publish_at`.
    
</dd>
</dl>

<dl>
<dd>

**grossRewardAmount:** `float64` — Gross bounty-pool amount (USD) escrowed per accepted submission, in whole dollars. Platform fees and affiliate shares are paid from this amount.
    
</dd>
</dl>

<dl>
<dd>

**publishAt:** `*string` — ISO 8601 time to publish the bounty. When set, the bounty is created as a hidden draft and funded + published at this time instead of immediately.
    
</dd>
</dl>

<dl>
<dd>

**publishAtTimezone:** `*string` — IANA timezone for recurring occurrences. Required when publish_at is set.
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — Short name of the task shown to workers.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Bounties.Retrieve(ID) -> *whopsdk.Bounty</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a bounty by ID. Authentication is optional: a request with no credential reads the bounty when it is publicly visible — published or completed, and not restricted to a private experience's members. Bounties outside the caller's scope, and bounties not publicly visible to an anonymous caller, return `404`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveBountiesRequest{
    ID: "id",
}
client.Bounties.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Bounty ID (`bnty_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Bounties.Update(ID, request) -> *whopsdk.Bounty</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a bounty. A published bounty accepts title, description, and country targeting while it is still open with nothing under review. A scheduled (not-yet-published) draft additionally accepts the reward, winner slots, and schedule.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateBountiesRequest{
    ID: "id",
}
client.Bounties.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Bounty ID (`bnty_` tag).
    
</dd>
</dl>

<dl>
<dd>

**acceptedSubmissionsLimit:** `*int` — Scheduled drafts only. Number of submissions that can be accepted (winner slots).
    
</dd>
</dl>

<dl>
<dd>

**acceptedSubmissionsPerUserLimit:** `*int` — How many winner slots one worker can win. Defaults to `1`. Wins plus proofs awaiting review never exceed this number, and a worker runs one attempt at a time. Cannot exceed `accepted_submissions_limit`. Editable while the bounty is still open with nothing under review.
    
</dd>
</dl>

<dl>
<dd>

**allowedCountryCodes:** `[]string` — Replace the countries whose residents can work the bounty, as ISO 3166 alpha-2 codes. Empty means worldwide.
    
</dd>
</dl>

<dl>
<dd>

**businessGoalType:** `*whopsdk.UpdateBountiesRequestBusinessGoalType` — What the poster wants the work to achieve, declared once here.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — New full task instructions.
    
</dd>
</dl>

<dl>
<dd>

**frequency:** `*whopsdk.UpdateBountiesRequestFrequency` — Scheduled drafts only. How often the schedule creates a new bounty.
    
</dd>
</dl>

<dl>
<dd>

**grossRewardAmount:** `*float64` — Scheduled drafts only. Gross bounty-pool amount (USD) escrowed per accepted submission. The escrowed total (this times accepted_submissions_limit) must stay at least $5.
    
</dd>
</dl>

<dl>
<dd>

**publishAt:** `*string` — Scheduled drafts only. New ISO 8601 time to publish the draft. Must be in the future.
    
</dd>
</dl>

<dl>
<dd>

**publishAtTimezone:** `*string` — Scheduled drafts only. IANA timezone for recurring occurrences.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — New short name of the task.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Bounties.Cancel(ID) -> *whopsdk.Bounty</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a bounty. With no in-flight work, it cancels immediately and refunds the funder. Otherwise it stops new submissions and cancels once the in-flight work resolves and pays out. Repeating the request is a no-op. A bounty that already paid out every slot returns `400`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelBountiesRequest{
    ID: "id",
}
client.Bounties.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Bounty ID (`bnty_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Bounty Submissions
<details><summary><code>client.BountySubmissions.List() -> *whopsdk.ListBountySubmissionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists bounty submissions visible to the credential — for a user token, the submissions they authored plus those on bounties they posted; for an account API key, the submissions on the account's bounties. For the anonymous view of one bounty's reviewed work, use the submissions list under the bounty instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListBountySubmissionsRequest{}
client.BountySubmissions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Scope the list to submissions on this account's bounties (`biz_` tag). Requires read access to the account.
    
</dd>
</dl>

<dl>
<dd>

**bountyID:** `*string` — Only submissions on this bounty (`bnty_` tag).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListBountySubmissionsRequestStatus` — Filter by lifecycle state.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only submissions created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only submissions created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListBountySubmissionsRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListBountySubmissionsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.BountySubmissions.Create(request) -> *whopsdk.BountySubmission</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a submission on a workforce bounty. Include a `deliverable` and the submission goes straight to review; create is the only step. For `data_capture` bounties, omit the deliverable: this starts a claimed attempt whose proof accumulates server-side, and `POST /bounty_submissions/:id/submit` sends it to review once complete. Requires a user credential — account API keys cannot author submissions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateBountySubmissionsRequest{
    BountyID: "bnty_xxxxxxxxxxxxxx",
}
client.BountySubmissions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**affiliateCode:** `*string` — Affiliate code crediting the referrer, when the worker arrived through one.
    
</dd>
</dl>

<dl>
<dd>

**bountyID:** `string` — The bounty to submit to (`bnty_` tag).
    
</dd>
</dl>

<dl>
<dd>

**deliverable:** `*whopsdk.CreateBountySubmissionsRequestDeliverable` — The submitted work. Combine `urls`, `file_ids`, and `caption` freely; at least one link or file is required.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*whopsdk.CreateBountySubmissionsRequestMetadata` — Optional capture metadata describing where and how the footage was recorded. Persisted on the submission. On a `data_capture` bounty every field except `fov` is required whenever metadata is provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.BountySubmissions.Retrieve(ID) -> *whopsdk.BountySubmission</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves one bounty submission the credential can see — one the caller authored, or one on a bounty they posted or their account owns. Reading another member's work on an account's bounty takes `account_id`, the same way the list does.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveBountySubmissionsRequest{
    ID: "id",
}
client.BountySubmissions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The bounty submission to act on (`btys_` tag).
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Read the submission as this account (`biz_` tag), scoping the lookup to its bounties rather than the caller's own work. Requires read access to the account. Without it the lookup covers only what the credential owns — the submissions the caller authored plus those on bounties they posted.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.BountySubmissions.Delete(ID) -> *whopsdk.DeleteBountySubmissionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels the caller's own active attempt on a bounty and discards any accumulated capture clips. Only the worker who started the attempt can cancel it — account API keys cannot.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteBountySubmissionsRequest{
    ID: "id",
}
client.BountySubmissions.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The bounty submission to act on (`btys_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.BountySubmissions.Submit(ID, request) -> *whopsdk.BountySubmission</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submits a claimed attempt for review. A livestream attempt needs an ended proof stream and can attach a `deliverable`; a data capture attempt instead needs enough validated clip time and takes no payload. Only the worker who started the attempt can submit it — account API keys cannot.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SubmitBountySubmissionsRequest{
    ID: "id",
}
client.BountySubmissions.Submit(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The claimed attempt to submit for review (`btys_` tag).
    
</dd>
</dl>

<dl>
<dd>

**deliverable:** `*whopsdk.SubmitBountySubmissionsRequestDeliverable` — Work to attach to a livestream attempt. Combine `urls`, `file_ids`, and `caption` freely; all are optional. If the attempt already went to review when its stream ended, the deliverable attaches to it once, until reviewers start voting. Data capture attempts take no deliverable.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CardTransactions
<details><summary><code>client.CardTransactions.List() -> *whopsdk.ListCardTransactionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the card transactions of an account or a user, newest first. Covers every card the owner has ever had, including canceled cards and spend that predates a re-application, and team members only see transactions on the cards assigned to them. Pass `transaction_ids` to fetch specific transactions instead of paging for them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCardTransactionsRequest{
    TransactionIDs: []*string{
        whopsdk.String(
            "citx_xxxxxxxxxxxxxx",
        ),
    },
    CardID: []*string{
        whopsdk.String(
            "icrd_xxxxxxxxxxxxxx",
        ),
    },
    CardholderID: []*string{
        whopsdk.String(
            "user_xxxxxxxxxxxxxx",
        ),
    },
}
client.CardTransactions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account whose card transactions to list, prefixed `biz_`. Provide this or `user_id`. Defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user whose personal card transactions to list, prefixed `user_`. Provide this or `account_id`. Only that user can read them.
    
</dd>
</dl>

<dl>
<dd>

**transactionIDs:** `*string` — Return only these card transactions, each prefixed `citx_`. Repeat the parameter, or pass one comma-separated value.
    
</dd>
</dl>

<dl>
<dd>

**cardID:** `*string` — Return only transactions charged to these cards, each prefixed `icrd_`.
    
</dd>
</dl>

<dl>
<dd>

**cardholderID:** `*string` — Return only transactions on cards assigned to these users, each prefixed `user_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListCardTransactionsRequestStatus` — Return only transactions with this status.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Return only transactions authorized at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Return only transactions authorized at or before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListCardTransactionsRequestOrder` — The field to sort by. Defaults to `created_at`.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListCardTransactionsRequestDirection` — The sort direction. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CardTransactions.Retrieve(ID) -> *whopsdk.CardTransaction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single card transaction from any card the owner has ever had, including canceled cards. Team members can retrieve only transactions on the cards assigned to them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCardTransactionsRequest{
    ID: "id",
}
client.CardTransactions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The card transaction ID, prefixed `citx_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The account that owns the transaction, prefixed `biz_`. Provide this or `user_id`. Defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user that owns the transaction, prefixed `user_`. Provide this or `account_id`. Only that user can read it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Cards
<details><summary><code>client.Cards.List() -> *whopsdk.ListCardsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the Whop cards of an account or user, including ones still being set up. Team members only see the cards assigned to them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCardsRequest{}
client.Cards.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID: a biz_ identifier for a business, or a user_ identifier for a personal account. Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Cards.Create(request) -> *whopsdk.CreateCardsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Issues a virtual card, or applies for card issuing. An account with no application files one here and gets back a `202`; call again to issue the card once it is approved. An account whose application was denied or canceled applies again the same way, replacing that application.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCardsRequest{}
client.Cards.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID: a biz_ identifier for a business, or a user_ identifier for a personal account. Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**assignedUserID:** `*string` — The account member (a user_ identifier) to assign the card to. Required for business card issuing accounts. When this call files the card application, the member applies with their identity. An account API key that sends neither this nor kind is refused.
    
</dd>
</dl>

<dl>
<dd>

**billing:** `*whopsdk.CreateCardsRequestBilling` — The card's initial billing address. On a business card it also registers the assigned member as a cardholder if they are not one yet. For an individual card, region is also required.
    
</dd>
</dl>

<dl>
<dd>

**cardholder:** `*whopsdk.CreateCardsRequestCardholder` — Details for a business card's assigned member when they are not registered as a cardholder yet. Send with billing to register them and start provisioning in one call instead of sending them an onboarding invitation. The legal name comes from the member's approved identity verification when they have one, and from these fields when they do not.
    
</dd>
</dl>

<dl>
<dd>

**kind:** `*whopsdk.CreateCardsRequestKind` — Who the card application verifies, set only on the call that files it; sending it while the account's application is in progress or approved is a 400. `business` applies as the account with its approved KYB. `individual` applies as a person: assigned_user_id when given, otherwise the account owner, using the identity verified on the account. Omit it to apply as the business when its KYB is approved, and as an individual otherwise.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A display name for the card.
    
</dd>
</dl>

<dl>
<dd>

**spendLimit:** `*float64` — Spending limit amount, in dollars.
    
</dd>
</dl>

<dl>
<dd>

**spendLimitFrequency:** `*whopsdk.CreateCardsRequestSpendLimitFrequency` — The window the spend limit applies to.
    
</dd>
</dl>

<dl>
<dd>

**transactionLimit:** `*float64` — Per-transaction limit amount, in dollars.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Cards.Retrieve(ID) -> *whopsdk.RetrieveCardsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single card, including its `secrets` (card number, CVC, and PIN), which List Cards does not return.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCardsRequest{
    ID: "id",
}
client.Cards.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Card ID to retrieve, prefixed `icrd_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The owning account ID: a biz_ identifier for a business, or a user_ identifier for a personal account. Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Cards.Update(ID, request) -> *whopsdk.UpdateCardsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates, freezes, or cancels a card. Updating the card's name, billing address, or limits requires both `payout:account:update` and `company:balance:read`; a card's assigned holder may update their own card's pin and frozen state with any user token.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateCardsRequest{
    ID: "id",
}
client.Cards.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Card ID to retrieve, prefixed `icrd_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The owning account ID: a biz_ identifier for a business, or a user_ identifier for a personal account. Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**billing:** `*whopsdk.UpdateCardsRequestBilling` — The billing address. On an issued card this replaces the card's billing address and region is also required. On an invited card, sending it as the invited user completes onboarding and starts card provisioning.
    
</dd>
</dl>

<dl>
<dd>

**canceled:** `*bool` — Pass `true` to permanently cancel the card. A canceled card cannot be uncanceled. Cannot be combined with other fields.
    
</dd>
</dl>

<dl>
<dd>

**cardholder:** `*whopsdk.UpdateCardsRequestCardholder` — Details for the cardholder. On an invited card, these fields complete onboarding. The legal name comes from an approved identity verification when the invited user has one, and from these fields when they do not. On an issued card, only email and phone can be changed. 3D Secure verification codes go to that email and phone.
    
</dd>
</dl>

<dl>
<dd>

**frozen:** `*bool` — Pass `true` to freeze the card, `false` to unfreeze it. The assigned cardholder may freeze their own card without the payout:account:update scope.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A display name for the card.
    
</dd>
</dl>

<dl>
<dd>

**pin:** `*string` — New 4-digit PIN. Can only be set on a card assigned to the acting user, who may set it without the payout:account:update scope.
    
</dd>
</dl>

<dl>
<dd>

**removeLimit:** `*bool` — Pass `true` to remove the spending limit (make the card unlimited).
    
</dd>
</dl>

<dl>
<dd>

**spendLimit:** `*float64` — Spending limit amount, in dollars.
    
</dd>
</dl>

<dl>
<dd>

**spendLimitFrequency:** `*whopsdk.UpdateCardsRequestSpendLimitFrequency` — The window the spend limit applies to.
    
</dd>
</dl>

<dl>
<dd>

**transactionLimit:** `*float64` — Per-transaction limit amount, in dollars.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Cashback Rules
<details><summary><code>client.CashbackRules.Create(request) -> *whopsdk.CashbackRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a future-dated card cashback rule for your direct subaccounts, funded by the authenticated platform account. Creating a rule does not transfer funds; pay cashback out with `POST /cashback_rules/payout`. Requires `payout:transfer_funds`. Supports `Idempotency-Key` for safe retries.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCashbackRulesRequest{
    RateBps: 500,
    StartsAt: whopsdk.MustParseDateTime(
        "2026-01-01T12:00:00Z",
    ),
}
client.CashbackRules.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**description:** `*string` — Optional description of the rule.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — Exclusive end, strictly later than starts_at. Omit or set null for no expiration.
    
</dd>
</dl>

<dl>
<dd>

**merchantCategoryCode:** `*string` — Four-digit MCC, including leading zeros. Null matches any MCC. When both merchant filters are absent, scoped_account_id is required.
    
</dd>
</dl>

<dl>
<dd>

**merchantName:** `*string` — Raw merchant name reported by the card provider, not the enriched display name. Omit or set null to match any merchant name. Supplied names must contain a non-whitespace character and match together with any MCC filter.
    
</dd>
</dl>

<dl>
<dd>

**rateBps:** `int` — Cashback rate in basis points: 500 means 5%.
    
</dd>
</dl>

<dl>
<dd>

**scopedAccountID:** `*string` — Account ID, prefixed `biz_`, of one direct subaccount to limit the rule to. Required when both merchant filters are omitted or `null`, in which case the rule matches all eligible transactions for that account. Otherwise, omit or set `null` to designate all direct subaccounts.
    
</dd>
</dl>

<dl>
<dd>

**startsAt:** `time.Time` — Inclusive start, strictly later than the current time, as an ISO 8601 timestamp.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CashbackRules.List() -> *whopsdk.ListCashbackRulesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the cashback rules funded by the authenticated platform account, including scheduled, expired, and discarded rules. Requires an account-scoped credential with `payout:transfer:read`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCashbackRulesRequest{}
client.CashbackRules.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListCashbackRulesRequestOrder` — Field to sort by. Defaults to created_at.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListCashbackRulesRequestDirection` — Sort direction. Defaults to desc.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CashbackRules.Payout(request) -> *whopsdk.CashbackPayout</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pays out cashback on demand from the authenticated platform's available USD balance to its direct subaccounts. Covers completed, unpaid card transactions created before the request, each under its latest matching rule, which must be funded by the authenticated platform. Filters combine, and an empty body includes every eligible transaction. Payouts process in the background and amounts are calculated then, so the response confirms queuing, not payment. If a payout fails for insufficient funds, add USD to the platform's balance. Requires `payout:transfer_funds`. Supports `Idempotency-Key`, and overlapping requests cannot pay the same card transaction twice.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PayoutCashbackRulesRequest{}
client.CashbackRules.Payout(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Pay only this direct subaccount.
    
</dd>
</dl>

<dl>
<dd>

**cashbackRuleID:** `*string` — Pay only transactions whose winning cashback rule has this ID and is funded by the authenticated platform.
    
</dd>
</dl>

<dl>
<dd>

**transactionID:** `*string` — Pay only this card transaction belonging to a direct subaccount.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CashbackRules.Update(ID, request) -> *whopsdk.CashbackRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the merchant filters, description, or expiration of a cashback rule funded by the authenticated platform account; its start, rate, and accounts can't change. Omitted fields stay unchanged. Scheduled, active, and expired rules can be updated, but discarded rules can't. Updating a rule does not transfer funds. Requires `payout:transfer_funds`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateCashbackRulesRequest{
    ID: "id",
}
client.CashbackRules.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the cashback rule, prefixed cicbr_.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Description of the rule. Set null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — Exclusive end as an ISO 8601 timestamp, strictly later than the original starts_at. May be in the past to end an active rule. Set null to remove the expiration.
    
</dd>
</dl>

<dl>
<dd>

**merchantCategoryCode:** `*string` — Four-digit MCC, including leading zeros. Null matches any MCC. When both merchant filters are absent, scoped_account_id is required.
    
</dd>
</dl>

<dl>
<dd>

**merchantName:** `*string` — Raw merchant name reported by the card provider. Set null to match any merchant name. Supplied names must contain a non-whitespace character and match together with any MCC filter. Clearing both filters requires an existing scoped_account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Channel Members
<details><summary><code>client.ChannelMembers.List() -> *whopsdk.ListChannelMembersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List or search the current members of a channel. Set include_deleted to true to include former members with a deleted_at timestamp.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListChannelMembersRequest{
    ChannelID: "channel_id",
}
client.ChannelMembers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**channelID:** `string` — The channel whose members to list.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search by name or username.
    
</dd>
</dl>

<dl>
<dd>

**includeDeleted:** `*bool` — Include former members with a deleted_at timestamp. Defaults to current members only.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ChannelMembers.Create(request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add a member to a direct or support channel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateChannelMembersRequest{
    ChannelID: "feed_xxxxxxxxxxxxxxxxxxxxxx",
    UserID: "user_xxxxxxxxxxxxxx",
}
client.ChannelMembers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**channelID:** `string` — The channel to add the user to.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — The user to add.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ChannelMembers.Retrieve(ID) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a channel member and their read position.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveChannelMembersRequest{
    ID: "id",
}
client.ChannelMembers.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ChannelMembers.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a channel member, or leave the channel yourself. Requires dms:channel:manage and access to the channel. Removing someone else also requires permission to manage its members.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteChannelMembersRequest{
    ID: "id",
}
client.ChannelMembers.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ChannelMembers.Update(ID, request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update your notification preference using your stored membership ID in a private or support channel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateChannelMembersRequest{
    ID: "id",
    NotificationPreference: whopsdk.UpdateChannelMembersRequestNotificationPreferenceAll,
}
client.ChannelMembers.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>

<dl>
<dd>

**notificationPreference:** `whopsdk.UpdateChannelMembersRequestNotificationPreference` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Channels
<details><summary><code>client.Channels.List() -> *whopsdk.ListChannelsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List channels you can access.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListChannelsRequest{
    Kind: []*whopsdk.ListChannelsRequestKindItem{
        whopsdk.ListChannelsRequestKindItemPrivate.Ptr(),
    },
}
client.Channels.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**kind:** `*whopsdk.ListChannelsRequestKindItem` — Channel kinds to return. Combine `private` and `support`, or pass `community` alone. `private` includes one-to-one and group direct messages.
    
</dd>
</dl>

<dl>
<dd>

**supportRole:** `*whopsdk.ListChannelsRequestSupportRole` — Which support channels to return. `customer` returns support chats you opened, including when `account_id` is set. `staff` returns the support inbox of the account in `account_id`, and requires permission to read that account's support chats. Applies only to `support` channels.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Filter channels by their owning account, prefixed `biz_`. Applies to private, community and support channels.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Return only the channel with this `external_id`. Requires `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Return only channels whose name contains this text. Private and support channels also match a member's username or name. `%` and `_` match literally.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListChannelsRequestStatus` — Return only support channels with this resolution. Requires `kind` to be `support` alone.
    
</dd>
</dl>

<dl>
<dd>

**awaitingReply:** `*bool` — `true` returns unresolved support channels whose last message came from the customer; `false` returns the other support channels. Other channel kinds are returned either way.
    
</dd>
</dl>

<dl>
<dd>

**unread:** `*bool` — `true` returns channels with messages you have not read; `false` returns the rest. Requires authenticating as a user.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — `true` returns private and support channels you have pinned; `false` returns those you have not. Requires authenticating as a user.
    
</dd>
</dl>

<dl>
<dd>

**viewed:** `*bool` — `true` returns community channels you have opened; `false` returns those you never have. Requires authenticating as a user.
    
</dd>
</dl>

<dl>
<dd>

**requested:** `*bool` — `true` returns your pending direct-message requests; `false` returns your accepted private channels. Requires `private` in `kind` and authenticating as a user. With `support` also in `kind`, `false` keeps support channels and `true` returns only pending requests.
    
</dd>
</dl>

<dl>
<dd>

**hasMessages:** `*bool` — `true` returns channels with a cached `last_message_at` timestamp. `false` returns channels without one. Omit to return both. Deleted or moderated messages may leave a timestamp. Pending messages may not set one.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListChannelsRequestOrder` — The field to sort by. Defaults to `last_viewed_at` for community channels and `last_message_at` for private and support channels. Ties sort in a stable order. Cannot be supplied with updated_after.
    
</dd>
</dl>

<dl>
<dd>

**includeMembers:** `*whopsdk.ListChannelsRequestIncludeMembers` — Members to include for private and support channels, with their public profiles. `current` includes current members. `current_and_deleted` also includes former members, marked with `deleted_at`. Omit or pass `null` to leave out members.
    
</dd>
</dl>

<dl>
<dd>

**includeLastMessage:** `*bool` — Include the most recent message you can see, with its author.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListChannelsRequestDirection` — The sort direction. Defaults to `desc`. Cannot be supplied with updated_after.
    
</dd>
</dl>

<dl>
<dd>

**includeDeleted:** `*bool` — Include redacted entries for deleted channels and your removed memberships. Use deleted_at to remove these channels from your cache.
    
</dd>
</dl>

<dl>
<dd>

**updatedAfter:** `*string` — Return channels where the channel or your membership changed at or after this ISO 8601 timestamp. Cannot be more than one hour old, including on subsequent pages. For older changes, reload channels without updated_after. Results use ascending synchronized_at order. Cannot be combined with order, direction, query, status, awaiting_reply, unread, pinned, viewed, requested, has_messages, created_before, or created_after.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Return only channels created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Return only channels created after this ISO 8601 timestamp.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Create(request) -> *whopsdk.Channel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a private, community or support channel. Returns an existing private or support channel unchanged with `200`, or a new channel with `201`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateChannelsRequest{
    Kind: whopsdk.CreateChannelsRequestKindPrivate,
}
client.Channels.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Owning account ID, prefixed `biz_`. Accepted for all channel kinds. Required for community and support channels unless supplied by the credential's account context.
    
</dd>
</dl>

<dl>
<dd>

**customerUserID:** `*string` — Customer ID, prefixed `user_`. Support channels only; requires support management permission. Omit to open your own support conversation.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your own identifier for the channel, for any channel kind. It must be unique among the account's live channels, and it requires an owning account. If a live channel on the account already has it, that channel is returned with status `200`. Another kind of channel with it returns `409`.
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*whopsdk.CreateChannelsRequestIcon` — Channel icon as a file reference, for community channels and private channels with two or more participant IDs. Image files only. Group icons can be up to 5 MB. For community channels it sets the experience logo. Used only when a channel is created.
    
</dd>
</dl>

<dl>
<dd>

**kind:** `whopsdk.CreateChannelsRequestKind` — Channel kind. `private` is a one-to-one or group conversation, `community` creates a Chat experience on the account, and `support` opens a conversation between the account and a customer.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Channel display name, accepted for all channel kinds. Used only when a channel is created. For community channels, names the new Chat experience; defaults to the Chat app's name.
    
</dd>
</dl>

<dl>
<dd>

**notificationsEnabled:** `*bool` — Whether app notifications are on for any channel kind. Webhooks fire either way. Defaults to `true`. Used only when a channel is created; change an existing channel with `PATCH /channels/:id`.
    
</dd>
</dl>

<dl>
<dd>

**participantUserIDs:** `[]string` — Other participant IDs, prefixed `user_`, excluding the sender. Required for private channels and accepted only for them. One ID creates a one-to-one conversation; more create a group.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — Product ID, prefixed `prod_`, to attach the new community channel to. Accepted only for community channels. Must belong to the owning account and requires the `experience:attach` permission on it. Omit to leave the channel unattached.
    
</dd>
</dl>

<dl>
<dd>

**senderUserID:** `*string` — Sender ID, prefixed `user_`. Private channels only. Required for account API keys; omit when authenticating as a user. Requires channel management permission on the account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Retrieve(ID) -> *whopsdk.Channel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a channel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveChannelsRequest{
    ID: "id",
}
client.Channels.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a channel. Deleting a support channel requires `support_chat:create` on the account. Community channels delete their backing experience and accept account API keys with the `experience:delete` permission. Private and support channels require a user identity with channel management permission; account API keys cannot act as a channel participant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteChannelsRequest{
    ID: "id",
}
client.Channels.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Update(ID, request) -> *whopsdk.Channel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a channel. Community icon changes update the experience logo and require `experience:update`. Group private channel icon changes set the channel's own icon and require a group member. One-to-one private and support channels reject icon changes. Support rename and notification changes require `support_chat:create`. Private and support writes require a user identity with channel management permission. Account API keys can update community channels only.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateChannelsRequest{
    ID: "id",
}
client.Channels.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your own identifier for the channel. It must be unique among the account's live channels. Another channel with it returns `409`. Send `null` to clear it.
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*whopsdk.UpdateChannelsRequestIcon` — Channel icon as a file reference, for community channels and group private channels. Image files only. Group icons can be up to 5 MB. For community channels it sets the experience logo, and `null` restores the app icon. For group private channels it sets the channel's own icon, and `null` clears it. Omit to keep the current icon.
    
</dd>
</dl>

<dl>
<dd>

**moderation:** `*whopsdk.UpdateChannelsRequestModeration` — Moderation settings, accepted only for community channels. Requires chat moderation permission. Omitted settings are preserved.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Replacement display name for any channel kind. Send `null` to clear a private or support channel name. Community channels require a name and also rename the experience.
    
</dd>
</dl>

<dl>
<dd>

**notificationsEnabled:** `*bool` — Whether app notifications are on for any channel kind. Webhooks fire either way. Omit to preserve the current setting.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Accept(ID, request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Accept a direct-message request or restore a hidden conversation. Your membership must not have been removed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AcceptChannelsRequest{
    ID: "id",
}
client.Channels.Accept(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Hide(ID, request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Decline a DM request by hiding the channel from your inbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.HideChannelsRequest{
    ID: "id",
}
client.Channels.Hide(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.MarkRead(ID, request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Mark a channel as read and optionally record viewed messages.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MarkReadChannelsRequest{
    ID: "id",
}
client.Channels.MarkRead(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>

<dl>
<dd>

**lastViewedAt:** `*time.Time` — Required for DM-backed kinds; not accepted for experience.
    
</dd>
</dl>

<dl>
<dd>

**viewedMessageIDs:** `[]string` — Messages actually seen in this channel. Optional for all channel kinds; up to 100 IDs. Omitted or empty records no message views. Experience view counts update asynchronously.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.MarkUnread(ID, request) -> *whopsdk.ChannelMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Mark a channel as unread for the authenticated user. Experience channels are unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MarkUnreadChannelsRequest{
    ID: "id",
}
client.Channels.MarkUnread(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Pin(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pin a private or support channel for yourself. Omit position to append a new pin or keep an existing pin in place. An explicit zero-based position inserts or moves the pin and shifts the rest. At most 12 channels can be pinned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PinChannelsRequest{
    ID: "id",
}
client.Channels.Pin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The channel ID, prefixed `feed_`.
    
</dd>
</dl>

<dl>
<dd>

**position:** `*int` — Zero-based position in the resulting list. Must not exceed the last index after insertion. Omit to append a new pin or preserve an existing position.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Reopen(ID, request) -> *whopsdk.Channel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Reopen a resolved support channel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReopenChannelsRequest{
    ID: "id",
}
client.Channels.Reopen(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Resolve(ID, request) -> *whopsdk.Channel</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resolve a support channel.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResolveChannelsRequest{
    ID: "id",
}
client.Channels.Resolve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Public resource ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Channels.Unpin(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a channel from your pins and compact the remaining order. Your discarded memberships and inaccessible channels can be unpinned. Does not return channel data or grant read access.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpinChannelsRequest{
    ID: "id",
}
client.Channels.Unpin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The channel ID, prefixed `feed_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Checkout Configurations
<details><summary><code>client.CheckoutConfigurations.List() -> *whopsdk.ListCheckoutConfigurationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists checkout configurations for an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCheckoutConfigurationsRequest{
    AccountID: "account_id",
}
client.CheckoutConfigurations.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Only return checkout configurations for this variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return checkout configurations created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return checkout configurations created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListCheckoutConfigurationsRequestOrder` — Field used to sort checkout configurations.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListCheckoutConfigurationsRequestDirection` — Sort direction. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CheckoutConfigurations.Create(request) -> *whopsdk.CreateCheckoutConfigurationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a reusable checkout configuration for an existing or inline variant. Send customers to its `purchase_url` to check out.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCheckoutConfigurationsRequest{
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
    VariantID: whopsdk.String(
        "plan_xxxxxxxxxxxxx",
    ),
}
client.CheckoutConfigurations.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**affiliateCode:** `*string` — Affiliate code to apply to the checkout.
    
</dd>
</dl>

<dl>
<dd>

**checkoutStyling:** `*whopsdk.CreateCheckoutConfigurationsRequestCheckoutStyling` — Checkout appearance over the variant's and account's: hex colors, a font key and a corner shape.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Currency used for setup-mode payment method availability.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value metadata copied to payments and memberships.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*whopsdk.CreateCheckoutConfigurationsRequestMode` — Controls whether checkout charges the buyer immediately or saves payment details for later. Defaults to `payment`.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.CreateCheckoutConfigurationsRequestPaymentMethodConfiguration` — Payment method overrides for this checkout. `null` uses the variant or platform defaults.
    
</dd>
</dl>

<dl>
<dd>

**redirectURL:** `*string` — URL customers are sent to after checkout.
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.CreateCheckoutConfigurationsRequestThreeDsLevel` — 3D Secure behavior for supported on-session card payments. `mandate_challenge` requires a 3DS challenge before payment processing; `mandate_if_required` mandates a challenge only when the payment processor requires it; `frictionless_if_required` uses the regular frictionless 3DS flow. Payments of $1,000 or more use `mandate_if_required` unless `mandate_challenge` is selected. Risk and authentication recovery requirements can override the preference. Applies in setup mode; `null` uses frictionless 3DS. Payment mode uses the variant policy.
    
</dd>
</dl>

<dl>
<dd>

**variant:** `*whopsdk.CreateCheckoutConfigurationsRequestVariant` — Variant attributes used to create or find a variant for this checkout configuration. Mutually exclusive with `variant_id`.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Existing variant ID, prefixed `plan_`. Mutually exclusive with `variant`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CheckoutConfigurations.Retrieve(ID) -> *whopsdk.RetrieveCheckoutConfigurationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a checkout configuration by ID. This endpoint is public so a checkout page can load from the configuration URL.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCheckoutConfigurationsRequest{
    ID: "id",
}
client.CheckoutConfigurations.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the checkout configuration.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CheckoutConfigurations.Delete(ID) -> *whopsdk.DeleteCheckoutConfigurationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a checkout configuration so its checkout URL can no longer be used.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteCheckoutConfigurationsRequest{
    ID: "id",
}
client.CheckoutConfigurations.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the checkout configuration.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ClaimLinks
<details><summary><code>client.ClaimLinks.Retrieve(ID) -> *whopsdk.RetrieveClaimLinksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a funded claim link by ID or by its public claim code. By ID, the caller needs `airdrop_link:basic:read` on the funding account, or must own the funding personal account; `code` and `claim_url` are `null` without `airdrop_link:manage` on the funding account or `payout:withdraw_funds` on the personal account. A claim code previews the sender, amount, expiry, and claim availability without authentication. Treat codes as secrets: anyone holding one can claim after signing in.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveClaimLinksRequest{
    ID: "id",
}
client.ClaimLinks.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — A claim-link ID (`airdrp_…`), or the public claim code from the `c` parameter in the claim URL.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClaimLinks.Claim(ID) -> *whopsdk.ClaimClaimLinksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Claims a funded link into the authenticated user's personal balance and returns the updated link. Requires a signed-in user and the public claim code; account API keys cannot claim on a recipient's behalf. Each user can claim a link once. Reuse the same `Idempotency-Key` when retrying the same request. On-chain claims may take several minutes to complete.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ClaimClaimLinksRequest{
    ID: "id",
}
client.ClaimLinks.Claim(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The public claim code from the `c` parameter in the claim URL. A claim-link ID does not authorize redemption.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CompanyTokenTransactions
<details><summary><code>client.CompanyTokenTransactions.List() -> *whopsdk.ListCompanyTokenTransactionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's token transactions, newest first.

Required permissions:
 - `company_token_transaction:read`
 - `member:basic:read`
 - `company:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCompanyTokenTransactionsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    UserID: whopsdk.String(
        "user_xxxxxxxxxxxxx",
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.CompanyTokenTransactions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Filter transactions to only those involving this specific user.
    
</dd>
</dl>

<dl>
<dd>

**transactionType:** `*whopsdk.CompanyTokenTransactionTypes` 
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list token transactions for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CompanyTokenTransactions.Create(request) -> *whopsdk.CompanyTokenTransaction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a token transaction that adds, subtracts, or transfers tokens for a member of an account.

Required permissions:
 - `company_token_transaction:create`
 - `member:basic:read`
 - `company:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCompanyTokenTransactionsRequest{
    Transfer: &whopsdk.CreateCompanyTokenTransactionsRequestTransfer{
        AccountID: "biz_xxxxxxxxxxxxxx",
        Amount: 6.9,
        DestinationUserID: "destination_user_id",
        UserID: "user_xxxxxxxxxxxxx",
    },
}
client.CompanyTokenTransactions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreateCompanyTokenTransactionsRequest` — Parameters for CreateCompanyTokenTransaction
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CompanyTokenTransactions.Retrieve(ID) -> *whopsdk.CompanyTokenTransaction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a token transaction.

Required permissions:
 - `company_token_transaction:read`
 - `member:basic:read`
 - `company:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCompanyTokenTransactionsRequest{
    ID: "id",
}
client.CompanyTokenTransactions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the token transaction to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Confirmation Tokens
<details><summary><code>client.ConfirmationTokens.Retrieve(ID) -> *whopsdk.ConfirmationToken</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a confirmation token's payment method and billing details, never the underlying payment credential, to display what the buyer chose or check that the token is still usable. Requires no authentication and is rate-limited.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveConfirmationTokensRequest{
    ID: "id",
    AccountID: "account_id",
}
client.ConfirmationTokens.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Confirmation token ID, prefixed `ctok_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The account the token was minted for, prefixed `biz_`. It must match the token's account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CourseChapters
<details><summary><code>client.CourseChapters.List() -> *whopsdk.ListCourseChaptersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of chapters within a course, ordered by position.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCourseChaptersRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    CourseID: "cors_xxxxxxxxxxxxx",
}
client.CourseChapters.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**courseID:** `string` — The unique identifier of the course to list chapters for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseChapters.Create(request) -> *whopsdk.CourseChapter</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new chapter within a course to organize lessons into sections.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCourseChaptersRequest{
    CourseID: "cors_xxxxxxxxxxxxx",
}
client.CourseChapters.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**courseID:** `string` — The unique identifier of the course to create the chapter in (for example, "cors_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display title of the chapter (e.g., "Module 1: Introduction").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseChapters.Retrieve(ID) -> *whopsdk.CourseChapter</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing course chapter.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCourseChaptersRequest{
    ID: "chap_xxxxxxxxxxxxx",
}
client.CourseChapters.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the chapter to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseChapters.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete a chapter and all of its lessons from a course.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteCourseChaptersRequest{
    ID: "chap_xxxxxxxxxxxxx",
}
client.CourseChapters.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the chapter to delete (e.g., "chap_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseChapters.Update(ID, request) -> *whopsdk.CourseChapter</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a chapter's title within a course.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateCourseChaptersRequest{
    ID: "chap_xxxxxxxxxxxxx",
    Title: "title",
}
client.CourseChapters.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the chapter to update (e.g., "chap_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — The new display title of the chapter (e.g., "Module 1: Introduction").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CourseLessonInteractions
<details><summary><code>client.CourseLessonInteractions.List() -> *whopsdk.ListCourseLessonInteractionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of lesson interactions for a lesson or course. Callers without admin access to the course's experience see only their own interactions.

Required permissions:
 - `courses:read`
 - `course_analytics:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCourseLessonInteractionsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    UserID: whopsdk.String(
        "user_xxxxxxxxxxxxx",
    ),
    LessonID: whopsdk.String(
        "lesn_xxxxxxxxxxxxx",
    ),
    CourseID: whopsdk.String(
        "cors_xxxxxxxxxxxxx",
    ),
}
client.CourseLessonInteractions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The unique identifier of the user to filter lesson interactions for.
    
</dd>
</dl>

<dl>
<dd>

**lessonID:** `*string` — The unique identifier of the lesson to filter interactions for.
    
</dd>
</dl>

<dl>
<dd>

**courseID:** `*string` — The unique identifier of the course to filter interactions for.
    
</dd>
</dl>

<dl>
<dd>

**completed:** `*bool` — Whether to filter for completed or in-progress lesson interactions.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessonInteractions.Retrieve(ID) -> *whopsdk.CourseLessonInteraction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing course lesson interaction.

Required permissions:
 - `courses:read`
 - `course_analytics:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCourseLessonInteractionsRequest{
    ID: "crsli_xxxxxxxxxxxx",
}
client.CourseLessonInteractions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the lesson interaction to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CourseLessons
<details><summary><code>client.CourseLessons.List() -> *whopsdk.ListCourseLessonsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of lessons within a course or chapter, ordered by position.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCourseLessonsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    CourseID: whopsdk.String(
        "cors_xxxxxxxxxxxxx",
    ),
    ChapterID: whopsdk.String(
        "chap_xxxxxxxxxxxxx",
    ),
}
client.CourseLessons.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**courseID:** `*string` — The unique identifier of the course to return all lessons across all chapters.
    
</dd>
</dl>

<dl>
<dd>

**chapterID:** `*string` — The unique identifier of a chapter to return only its lessons.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.Create(request) -> *whopsdk.CourseLesson</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new lesson within a course chapter. Lessons can contain video, text, or assessment content.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCourseLessonsRequest{
    ChapterID: "chap_xxxxxxxxxxxxx",
    LessonType: whopsdk.LessonTypesText,
}
client.CourseLessons.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**chapterID:** `string` — The unique identifier of the chapter to create the lesson in (e.g., "chap_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**content:** `*string` — The Markdown content body of the lesson.
    
</dd>
</dl>

<dl>
<dd>

**daysFromCourseStartUntilUnlock:** `*int` — The number of days after a student starts the course before this lesson becomes accessible.
    
</dd>
</dl>

<dl>
<dd>

**embedID:** `*string` — The external video identifier for embedded content (e.g., a YouTube video ID or Loom share ID).
    
</dd>
</dl>

<dl>
<dd>

**embedType:** `*whopsdk.EmbedTypes` — The type of video embed for this lesson, such as YouTube or Loom.
    
</dd>
</dl>

<dl>
<dd>

**lessonType:** `whopsdk.LessonTypes` — The content type of the lesson, such as video, text, quiz, or knowledge check.
    
</dd>
</dl>

<dl>
<dd>

**thumbnail:** `*whopsdk.CreateCourseLessonsRequestThumbnail` — The thumbnail image for the lesson in PNG, JPEG, or GIF format.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display title of the lesson (e.g., "Getting Started with APIs").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.Retrieve(ID) -> *whopsdk.CourseLesson</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing course lesson.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCourseLessonsRequest{
    ID: "lesn_xxxxxxxxxxxxx",
}
client.CourseLessons.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the lesson to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete a lesson and remove it from its chapter.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteCourseLessonsRequest{
    ID: "lesn_xxxxxxxxxxxxx",
}
client.CourseLessons.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the lesson to delete (for example, "lesn_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.Update(ID, request) -> *whopsdk.CourseLesson</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a lesson's content, type, visibility, assessment questions, or media attachments.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateCourseLessonsRequest{
    ID: "lesn_xxxxxxxxxxxxx",
}
client.CourseLessons.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the lesson to update (for example, "lesn_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**assessmentCompletionRequirement:** `*whopsdk.UpdateCourseLessonsRequestAssessmentCompletionRequirement` — The passing criteria for quiz or knowledge check lessons, such as minimum grade or correct answers.
    
</dd>
</dl>

<dl>
<dd>

**assessmentQuestions:** `[]*whopsdk.UpdateCourseLessonsRequestAssessmentQuestionsItem` — The full list of assessment questions for quiz or knowledge check lessons. Replaces all existing questions.
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.UpdateCourseLessonsRequestAttachmentsItem` — File attachments for the lesson such as PDFs or documents. Replaces all existing attachments.
    
</dd>
</dl>

<dl>
<dd>

**content:** `*string` — The Markdown content body of the lesson.
    
</dd>
</dl>

<dl>
<dd>

**daysFromCourseStartUntilUnlock:** `*int` — The number of days after a student starts the course before this lesson becomes accessible.
    
</dd>
</dl>

<dl>
<dd>

**embedID:** `*string` — The external video identifier for embedded content (e.g., a YouTube video ID or Loom share ID).
    
</dd>
</dl>

<dl>
<dd>

**embedType:** `*whopsdk.EmbedTypes` — The type of video embed for this lesson, such as YouTube or Loom.
    
</dd>
</dl>

<dl>
<dd>

**lessonType:** `*whopsdk.LessonTypes` — The content type of the lesson, such as video, text, quiz, or knowledge check.
    
</dd>
</dl>

<dl>
<dd>

**mainPdf:** `*whopsdk.UpdateCourseLessonsRequestMainPdf` — The primary PDF document attached to this lesson for student reference.
    
</dd>
</dl>

<dl>
<dd>

**maxAttempts:** `*int` — The maximum number of attempts a student is allowed for assessment lessons.
    
</dd>
</dl>

<dl>
<dd>

**muxAssetID:** `*string` — The identifier of a Mux video asset to attach to this lesson (e.g., "mux_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**thumbnail:** `*whopsdk.UpdateCourseLessonsRequestThumbnail` — The thumbnail image for the lesson in PNG, JPEG, or GIF format.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display title of the lesson (e.g., "Getting Started with APIs").
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.LessonVisibilities` — Controls whether this lesson is visible to students or hidden as a draft.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.MarkAsCompleted(LessonID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Mark a lesson as completed for the current user after they finish the content.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MarkAsCompletedCourseLessonsRequest{
    LessonID: "lesson_id",
}
client.CourseLessons.MarkAsCompleted(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**lessonID:** `string` — The unique identifier of the lesson to mark as completed (for example, "lesn_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.Start(LessonID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Record that the current user has started viewing a lesson, creating progress tracking records.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.StartCourseLessonsRequest{
    LessonID: "lesson_id",
}
client.CourseLessons.Start(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**lessonID:** `string` — The unique identifier of the lesson the user is starting (for example, "lesn_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseLessons.SubmitAssessment(LessonID, request) -> *whopsdk.SubmitAssessmentCourseLessonsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submit answers for a quiz or knowledge check lesson and receive a graded result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SubmitAssessmentCourseLessonsRequest{
    LessonID: "lesson_id",
    Answers: []*whopsdk.SubmitAssessmentCourseLessonsRequestAnswersItem{
        &whopsdk.SubmitAssessmentCourseLessonsRequestAnswersItem{
            QuestionID: "question_id",
        },
    },
}
client.CourseLessons.SubmitAssessment(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**lessonID:** `string` — The unique identifier of the quiz or knowledge check lesson to submit answers for (for example, "lesn_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**answers:** `[]*whopsdk.SubmitAssessmentCourseLessonsRequestAnswersItem` — The list of answers to submit for each assessment question.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CourseStudents
<details><summary><code>client.CourseStudents.List() -> *whopsdk.ListCourseStudentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of students enrolled in a course, with optional name filtering.

Required permissions:
 - `courses:read`
 - `course_analytics:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCourseStudentsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    CourseID: "cors_xxxxxxxxxxxxx",
}
client.CourseStudents.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**courseID:** `string` — The unique identifier of the course to list enrolled students for.
    
</dd>
</dl>

<dl>
<dd>

**keyword:** `*string` — A search term to filter students by name or username.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CourseStudents.Retrieve(ID) -> *whopsdk.CourseStudent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing course student.

Required permissions:
 - `courses:read`
 - `course_analytics:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCourseStudentsRequest{
    ID: "id",
}
client.CourseStudents.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the course student record to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Courses
<details><summary><code>client.Courses.List() -> *whopsdk.ListCoursesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of the courses in an experience or an account. `hidden` courses are included only for callers with `courses:update`.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListCoursesRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    ExperienceID: whopsdk.String(
        "exp_xxxxxxxxxxxxxx",
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.Courses.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — The unique identifier of the experience to list courses for.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company to list courses for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Courses.Create(request) -> *whopsdk.Course</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new course within an experience, with optional chapters, lessons, and a certificate.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCoursesRequest{
    ExperienceID: "exp_xxxxxxxxxxxxxx",
    Title: "title",
}
client.Courses.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**certificateAfterCompletionEnabled:** `*bool` — Whether the course awards students a PDF certificate after completing all lessons.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `string` — The unique identifier of the experience to create the course in (e.g., "exp_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**order:** `*string` — The decimal order position of the course within its experience. Use fractional values (e.g., "1.5") to place between existing courses.
    
</dd>
</dl>

<dl>
<dd>

**requireCompletingLessonsInOrder:** `*bool` — Whether students must complete each lesson sequentially before advancing to the next one.
    
</dd>
</dl>

<dl>
<dd>

**tagline:** `*string` — A short tagline displayed beneath the course title (e.g., "Master the fundamentals of design").
    
</dd>
</dl>

<dl>
<dd>

**thumbnail:** `*whopsdk.CreateCoursesRequestThumbnail` — The thumbnail image for the course in PNG, JPEG, or GIF format.
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — The display title of the course (e.g., "Introduction to Web Development").
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.CourseVisibilities` — Controls whether this course is visible to students or hidden as a draft.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Courses.Retrieve(ID) -> *whopsdk.Course</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing course. A `hidden` course is returned only to callers with `courses:update`.

Required permissions:
 - `courses:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCoursesRequest{
    ID: "cors_xxxxxxxxxxxxx",
}
client.Courses.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the course to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Courses.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete a course and all of its chapters, lessons, and student progress.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteCoursesRequest{
    ID: "cors_xxxxxxxxxxxxx",
}
client.Courses.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the course to delete (for example, "cors_XXXXX").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Courses.Update(ID, request) -> *whopsdk.Course</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a course's title, description, visibility, thumbnail, or chapter ordering.

Required permissions:
 - `courses:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateCoursesRequest{
    ID: "cors_xxxxxxxxxxxxx",
}
client.Courses.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the course to update (for example, "cors_XXXXX").
    
</dd>
</dl>

<dl>
<dd>

**certificateAfterCompletionEnabled:** `*bool` — Whether the course awards students a PDF certificate after completing all lessons.
    
</dd>
</dl>

<dl>
<dd>

**chapters:** `[]*whopsdk.UpdateCoursesRequestChaptersItem` — A list of chapters with nested lessons to reorder or rename in bulk.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A short description of the course displayed to students on the course page.
    
</dd>
</dl>

<dl>
<dd>

**language:** `*whopsdk.Languages` — The primary language spoken in the video content of the course.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*string` — The decimal order position of the course within its experience. Use fractional values (e.g., "1.5") to place between existing courses.
    
</dd>
</dl>

<dl>
<dd>

**requireCompletingLessonsInOrder:** `*bool` — Whether students must complete each lesson sequentially before advancing to the next one.
    
</dd>
</dl>

<dl>
<dd>

**tagline:** `*string` — A short tagline displayed beneath the course title (e.g., "Master the fundamentals of design").
    
</dd>
</dl>

<dl>
<dd>

**thumbnail:** `*whopsdk.UpdateCoursesRequestThumbnail` — The thumbnail image for the course in PNG, JPEG, or GIF format.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display title of the course (e.g., "Introduction to Web Development").
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.CourseVisibilities` — Controls whether this course is visible to students or hidden as a draft.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Deposits
<details><summary><code>client.Deposits.Create(request) -> *whopsdk.CreateDepositsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the deposit methods for an account or user, including crypto addresses, bank transfer instructions, and, for a business, a hosted deposit page. Bitcoin and Tron deposits are converted to USDT on Plasma in the destination's wallet. Business destinations require no authentication. Pass `payment_method_id` to also charge a business's saved payment method for `amount` in USD and add it to the business's balance. That requires authentication with the `payment:charge` scope. The charge has no fees or taxes and does not count as revenue.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateDepositsRequest{
    Destination: "biz_xxxxxxxxxxxxxx",
}
client.Deposits.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**amount:** `*float64` — Amount to prefill on hosted deposit page. Crypto deposits require a $10 minimum. With `payment_method_id`, the amount in USD to charge, and required.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*whopsdk.CreateDepositsRequestCurrency` — Bank account currency to set up for the destination. A USD account is always set up. Pass `cad` once to also set up a CAD account. After that, every request returns the details of all set-up currencies.
    
</dd>
</dl>

<dl>
<dd>

**destination:** `string` — Account ID to fund, `biz_` or `user_`. Any business resolves without authentication; a user account resolves only for that same authenticated user.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*whopsdk.CreateDepositsRequestMetadataValue` — Custom metadata to attach to the payment the charge creates. Ignored unless `payment_method_id` is provided.
    
</dd>
</dl>

<dl>
<dd>

**originBic:** `*string` — SWIFT/BIC of the bank the funds are sent from, 8 or 11 characters. Fills each bank currency's `swift_bic` with the intermediary bank to route the wire through.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — A saved payment method of the business to charge for `amount`, prefixed `payt_`. Save one with Create setup intent and `owner_id` set to the account. Only for a `biz_` destination, and requires authentication with the `payment:charge` scope. A declined charge fails the request with 400.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Deposits.Reverse(ID, request) -> *whopsdk.LedgerActivity</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a deposit back where it came from. If the available balance doesn't cover it, nothing is sent.

- **Bank deposit:** pass its `vbt_` ID. The deposit fee is returned, so the balance only has to cover the rest. Returns a `topup_reversal` row.
- **Card deposit:** pass its `pay_` ID. It's refunded to the card, and its fees aren't returned. Returns a `payment_refund` row.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReverseDepositsRequest{
    ID: "vbt_xxxxxxxxxxxxxx",
}
client.Deposits.Reverse(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — A bank deposit ID, prefixed `vbt_`, or a card deposit's payment ID, prefixed `pay_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The business that received the deposit, prefixed `biz_`. Pass this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*whopsdk.ReverseDepositsRequestMetadataValue` — Custom metadata to store with the reversal.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user that received the deposit, prefixed `user_`. Pass this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Dispute alerts
<details><summary><code>client.DisputeAlerts.List() -> *whopsdk.ListDisputeAlertsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the dispute alerts and early fraud warnings across the accounts you can read.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListDisputeAlertsRequest{}
client.DisputeAlerts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only alerts on this account's payments (`biz_` tag). Omit it to cover every account you can read.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Only alerts on this payment (`pay_` tag). A payment can carry several.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*whopsdk.ListDisputeAlertsRequestType` — Only alerts of this kind. `early_fraud_warning` for issuer fraud reports, `dispute_alert` for pre-dispute notices, `rapid_dispute_resolution` for Visa RDR cases the network already closed.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListDisputeAlertsRequestOrder` — The field to sort alerts by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListDisputeAlertsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only alerts Whop received before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only alerts Whop received after this ISO 8601 timestamp.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.DisputeAlerts.Retrieve(ID) -> *whopsdk.DisputeAlert</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single dispute alert or early fraud warning by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveDisputeAlertsRequest{
    ID: "id",
}
client.DisputeAlerts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute alert ID, prefixed `dspa_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Disputes
<details><summary><code>client.Disputes.List() -> *whopsdk.ListDisputesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the disputes across the accounts you can read.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListDisputesRequest{}
client.Disputes.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only disputes filed against this account (`biz_` tag). Omit it to cover every account you can read.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListDisputesRequestOrder` — The field to sort disputes by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListDisputesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListDisputesRequestStatusItem` — Only disputes in these statuses. Repeat the parameter to pass several — one paginated list covers all of them. Inquiries match only the `warning_` statuses. A `needs_response` dispute whose evidence deadline has passed reports and filters as `under_review` instead.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Only disputes in this three-letter ISO currency.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only disputes opened before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only disputes opened after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search disputes by dispute ID, payment ID, user ID, membership ID, user email, name, or username. Email filtering requires the member:email:read permission.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — Also cover the account's subaccounts. Requires `account_id`, and is a 400 without it. Without `query`, covers the disputes of the account and every subaccount, in any order. The listing is cut off after 10 seconds; add a `query` to narrow it. With `query`, matches on dispute, payment, user or membership ID, buyer email, or a card's first 6 or 8 digits and last 4 separated by a space or dash (`424242 4242`); free-text queries such as a name search only the named account. Subaccounts' disputes are returned only for subaccounts you can read disputes on.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.Summary() -> *whopsdk.SummaryDisputesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Totals up the same disputes the list returns, so you can build status tabs and totals without paging through them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SummaryDisputesRequest{}
client.Disputes.Summary(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**groups:** `*whopsdk.SummaryDisputesRequestGroupsItem` — Which breakdowns to return, keyed by these names under `groups`. Repeat the parameter to ask for several; omit it for all of them.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only disputes filed against this account (`biz_` tag). Omit it to cover every account you can read.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.SummaryDisputesRequestStatusItem` — Only disputes in these statuses. Repeat the parameter to pass several. A `needs_response` dispute whose evidence deadline has passed reports and filters as `under_review` instead.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Only disputes in this three-letter ISO currency.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only disputes opened before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only disputes opened after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search disputes by dispute ID, payment ID, user ID, membership ID, user email, name, or username. Email filtering requires the member:email:read permission.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — Also cover the account's subaccounts. Requires `account_id`, and is a 400 without it. Without `query`, covers the disputes of the account and every subaccount, in any order. The listing is cut off after 10 seconds; add a `query` to narrow it. With `query`, matches on dispute, payment, user or membership ID, buyer email, or a card's first 6 or 8 digits and last 4 separated by a space or dash (`424242 4242`); free-text queries such as a name search only the named account. Subaccounts' disputes are returned only for subaccounts you can read disputes on.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.Retrieve(ID) -> *whopsdk.Dispute</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single dispute.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveDisputesRequest{
    ID: "id",
}
client.Disputes.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute ID (`dspt_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.Update(ID, request) -> *whopsdk.Dispute</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Edits a dispute's evidence while it is still editable. When the evidence is ready, send it to the payment processor with `POST /disputes/:id/submit`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateDisputesRequest{
    ID: "id",
}
client.Disputes.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute ID (`dspt_` tag).
    
</dd>
</dl>

<dl>
<dd>

**evidence:** `*whopsdk.UpdateDisputesRequestEvidence` — The evidence packet to send to the processor. Only the fields you provide are changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.Accept(ID) -> *whopsdk.Dispute</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Accepts a chargeback, conceding it to the customer instead of contesting it. The payment processor closes the dispute as `lost`. This is final — the dispute cannot be contested afterwards. Only a dispute whose `acceptable` is true can be accepted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AcceptDisputesRequest{
    ID: "id",
}
client.Disputes.Accept(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute ID (`dspt_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.Submit(ID) -> *whopsdk.Dispute</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a dispute's evidence to the payment processor. The packet is checked against the processor's limits first, so a file over a cap is refused here with the file and the limit named. Otherwise the dispute is returned as `generating_response` with its evidence locked and the filing completes in the background: the dispute moves to `under_review` with `evidence_submitted_at` set once the processor accepts it, or back to `needs_response` with `submission_failure_reason` set when the processor refuses it, so it can be fixed and sent again before `evidence_due_at`. Either move is sent as `dispute.updated`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SubmitDisputesRequest{
    ID: "id",
}
client.Disputes.Submit(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute ID (`dspt_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Disputes.UploadEvidence(ID, request) -> *whopsdk.Dispute</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replaces the full set of uploaded evidence documents on a dispute, beyond the four fixed evidence slots. Prefer `PATCH /disputes/:id` with `evidence.documents`, which does the same replace alongside every other evidence field in one call.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UploadEvidenceDisputesRequest{
    ID: "id",
    Documents: []*whopsdk.UploadEvidenceDisputesRequestDocumentsItem{
        &whopsdk.UploadEvidenceDisputesRequestDocumentsItem{
            DocumentType: whopsdk.UploadEvidenceDisputesRequestDocumentsItemDocumentTypeReturnPolicy,
        },
    },
}
client.Disputes.UploadEvidence(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The dispute ID (`dspt_` tag).
    
</dd>
</dl>

<dl>
<dd>

**documents:** `[]*whopsdk.UploadEvidenceDisputesRequestDocumentsItem` — The full set of evidence documents the dispute should carry, beyond the four fixed evidence slots. Replaces all previously uploaded documents; an empty list removes them all. Send up to 10, 10MB each and 25MB in total. Accepted content types: application/pdf, application/json, image/jpeg, image/png, image/webp — any other type is rejected. Upload files through `POST /files` and reference them by `id`, or send the files as multipart file parts to upload and attach in one call. Policy documents (`return_policy`, `shipping_policy`, `cancellation_policy`, `terms_of_service`) default from the account's own documents; uploading one here replaces the account copy for this dispute, and a `cancellation_policy` or `return_policy` upload also takes precedence over the matching fixed evidence slot.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Domains
<details><summary><code>client.Domains.List() -> *whopsdk.ListDomainsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists your domains. Filter by account, app, status, hostname, or the state of a capability.

Pass `search` to find domains to buy instead: the exact domain first, even when taken, then your name on popular extensions, then suggestions. Pass `tlds` to check only the extensions you choose. Results aren't reserved.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListDomainsRequest{
    Tlds: []*string{
        whopsdk.String(
            "com",
        ),
    },
}
client.Domains.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only domains belonging to this account, prefixed biz_.
    
</dd>
</dl>

<dl>
<dd>

**appID:** `*string` — Only domains whose website serves this app, prefixed app_.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListDomainsRequestStatus` — Only domains with this status: the most pressing state of their capabilities, or `idle` when they want nothing.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListDomainsRequestOrder` — Field to sort by. Domains with the same value keep their creation order in the same direction.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListDomainsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` — A name or domain to find domains to buy, such as `example` or `example.com`; a subdomain or URL searches its registrable domain. Returns domains with `availability` instead of your domains, without other filters or pagination.
    
</dd>
</dl>

<dl>
<dd>

**tlds:** `*string` — With `search`, check only these extensions, such as `com` or `co.uk`, returned in this order. Repeat for several, up to 100.
    
</dd>
</dl>

<dl>
<dd>

**domain:** `*string` — Only your domain with this hostname, such as `example.com`.
    
</dd>
</dl>

<dl>
<dd>

**verification:** `*whopsdk.ListDomainsRequestVerification` — Only domains with verification in this state, such as `ready`, or `any` for every domain that has verification.
    
</dd>
</dl>

<dl>
<dd>

**registration:** `*whopsdk.ListDomainsRequestRegistration` — Only domains with registration in this state, such as `ready`, or `any` for every domain that has registration.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*whopsdk.ListDomainsRequestPlatform` — Only domains with platform in this state, such as `ready`, or `any` for every domain that has platform.
    
</dd>
</dl>

<dl>
<dd>

**subdomain:** `*whopsdk.ListDomainsRequestSubdomain` — Only domains with subdomain in this state, such as `ready`, or `any` for every domain that has subdomain.
    
</dd>
</dl>

<dl>
<dd>

**website:** `*whopsdk.ListDomainsRequestWebsite` — Only domains with website in this state, such as `ready`, or `any` for every domain that has website.
    
</dd>
</dl>

<dl>
<dd>

**applePay:** `*whopsdk.ListDomainsRequestApplePay` — Only domains with apple_pay in this state, such as `ready`, or `any` for every domain that has apple_pay.
    
</dd>
</dl>

<dl>
<dd>

**pixel:** `*whopsdk.ListDomainsRequestPixel` — Only domains with pixel in this state, such as `ready`, or `any` for every domain that has pixel.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*whopsdk.ListDomainsRequestEmail` — Only domains with email in this state, such as `ready`, or `any` for every domain that has email.
    
</dd>
</dl>

<dl>
<dd>

**transfer:** `*whopsdk.ListDomainsRequestTransfer` — Only domains with transfer in this state, such as `ready`, or `any` for every domain that has transfer.
    
</dd>
</dl>

<dl>
<dd>

**auditType:** `*whopsdk.ListDomainsRequestAuditType` — Only domains with a finished audit of this kind, such as `pixel`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Domains.Create(request) -> *whopsdk.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a domain to your account with the capabilities you want.

Pass `registration` to buy the domain through Whop; it's the default when you pass no capability. Pay its `amount_due` at `purchase_url`, or pass `registration.payment_method_id` to charge a saved card. Whop then registers it, runs its DNS, and renews it every year while `auto_renew` is on.

Pass `registration.auth_code` to transfer in a domain you own at another registrar. The transfer starts once its `amount_due` is paid, or at once when `amount_due` is `null`. While `registration.phase` is `transferring`, its `issues` say what the transfer needs from you.

Pass `verification` to connect a domain you registered elsewhere: its `issues` list the TXT and routing records to publish. A subdomain of a domain this account bought through Whop takes `subdomain` by default, and Whop publishes its DNS records itself. Pass `website` with an `app_id` to serve that app on the domain.

To change a domain you already have, update it instead. Adding a domain this account deleted revives it under its original ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateDomainsRequest{
    Domain: "www.bought.com",
}
client.Domains.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed biz_. Required for user credentials; otherwise defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**applePay:** `*whopsdk.CreateDomainsRequestApplePay` — Accept Apple Pay at checkout on the domain. It needs no other capability. Whop registers the domain with Apple: it stays `pending` until Apple answers, then turns `ready`, or `action_required` when Apple couldn't fetch the domain association file. Serve the file, then check the domain to register it again. Pass `null` to turn Apple Pay off: Whop removes the domain from Apple, and the domain stays, like releasing any other capability.
    
</dd>
</dl>

<dl>
<dd>

**domain:** `string` — Bare hostname, such as example.com or checkout.example.com. A bought domain must be a root domain. Wildcards, paths, schemes, and ports are not accepted.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*whopsdk.CreateDomainsRequestEmail` — Send and receive email on the domain. It needs `registration` or `subdomain`, so only a domain bought through Whop, or a subdomain of one in the same account, can have it. Whop publishes the DNS records and stays `pending` until its email provider verifies them, then turns `ready`. Pass `null` to remove email.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Custom string keys and values.
    
</dd>
</dl>

<dl>
<dd>

**pixel:** `*whopsdk.CreateDomainsRequestPixel` — Track page views on the domain with the Whop pixel. It needs no other capability: it stays `pending` until the pixel records a page view, and turns `action_required` if it goes 7 days without one. Pass `null` to stop tracking.
    
</dd>
</dl>

<dl>
<dd>

**registration:** `*whopsdk.CreateDomainsRequestRegistration` — Buy the domain through Whop, or transfer in a domain you own elsewhere with `auth_code`, then renew it every year and let Whop run its DNS. Pass `null` to release an unpaid or failed purchase, or to cancel a transfer while its current registrar can still stop it.
    
</dd>
</dl>

<dl>
<dd>

**subdomain:** `*whopsdk.CreateDomainsRequestSubdomain` — Use a subdomain of a domain this account bought through Whop, such as shop.example.com under example.com. It's the default when you add such a subdomain without a capability. Whop publishes its DNS records in the root domain's zone, so it needs nothing from you: it stays `pending` until the root domain is set up, then turns `ready`. Whop releases it, and its website, when the account no longer holds the root domain, and deletes it when the root domain leaves the account. Pass `null` to release it. Can't be combined with `verification` or `registration`.
    
</dd>
</dl>

<dl>
<dd>

**transfer:** `*whopsdk.CreateDomainsRequestTransfer` — Move a domain registered through Whop out of this account. For `internal`, turning it on returns a code in `transfer.code`. The receiving account enters it as `registration.auth_code` on its own copy of the domain. Whop then removes the domain's email, email addresses and Apple Pay from this account. It moves the registration with its expiry and stops charging this account to renew it. Then it removes the domain from this account. Pass `null` to turn it off and invalidate the code, until another account has entered it. For `external`, Whop unlocks the domain at its registrar. Then it turns off the domain's website, email, Apple Pay, pixel, subdomains and DNS. After that, `transfer.code` shows the registrar's auth code for the new registrar. The domain leaves this account when the transfer completes. Pass `null` before then to lock the domain again and keep its registration on Whop.
    
</dd>
</dl>

<dl>
<dd>

**verification:** `*whopsdk.CreateDomainsRequestVerification` — Prove you control the domain's DNS: Whop returns a TXT record to publish in `issues`, and whoever publishes it owns the domain on Whop. Pass `null` to release it. Can't be combined with `registration`.
    
</dd>
</dl>

<dl>
<dd>

**website:** `*whopsdk.CreateDomainsRequestWebsite` — Serve a Whop website on the domain. Pass `null` to stop serving it; the domain keeps its other capabilities.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Domains.Retrieve(ID) -> *whopsdk.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a domain by ID or hostname. Both return the same domain, shown as fully as you can see it: everything for your own accounts, and only who has it and what it serves for anyone else.

A hostname no domain on Whop has comes back with its `availability` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveDomainsRequest{
    ID: "id",
}
client.Domains.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Domain ID, prefixed `dom_`, or a hostname such as `example.com`; a bare name looks up `.com`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Domains.Delete(ID) -> *whopsdk.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes the domain from your account and releases its capabilities in the background. Deleting an unpaid purchase cancels it, and deleting a transfer cancels it and refunds it while the current registrar can still stop it. A registered domain can't be deleted; turn off `auto_renew` and it's released after it expires. Adding the domain to this account again revives it under the same ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteDomainsRequest{
    ID: "id",
}
client.Domains.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Domain ID, prefixed `dom_`, or a hostname such as `example.com`; a bare name looks up `.com`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Domains.Update(ID, request) -> *whopsdk.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes a domain's capabilities or metadata. Pass a capability to add it or change its settings, or `null` to release it; capabilities you leave out don't change. Passing a capability that needs action again retries it. Releasing every capability keeps the domain, `idle`; delete it to remove it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateDomainsRequest{
    ID: "id",
}
client.Domains.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Domain ID, prefixed `dom_`, or a hostname such as `example.com`; a bare name looks up `.com`.
    
</dd>
</dl>

<dl>
<dd>

**applePay:** `*whopsdk.UpdateDomainsRequestApplePay` — Accept Apple Pay at checkout on the domain. It needs no other capability. Whop registers the domain with Apple: it stays `pending` until Apple answers, then turns `ready`, or `action_required` when Apple couldn't fetch the domain association file. Serve the file, then check the domain to register it again. Pass `null` to turn Apple Pay off: Whop removes the domain from Apple, and the domain stays, like releasing any other capability.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*whopsdk.UpdateDomainsRequestEmail` — Send and receive email on the domain. It needs `registration` or `subdomain`, so only a domain bought through Whop, or a subdomain of one in the same account, can have it. Whop publishes the DNS records and stays `pending` until its email provider verifies them, then turns `ready`. Pass `null` to remove email.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Replacement custom string keys and values.
    
</dd>
</dl>

<dl>
<dd>

**pixel:** `*whopsdk.UpdateDomainsRequestPixel` — Track page views on the domain with the Whop pixel. It needs no other capability: it stays `pending` until the pixel records a page view, and turns `action_required` if it goes 7 days without one. Pass `null` to stop tracking.
    
</dd>
</dl>

<dl>
<dd>

**registration:** `*whopsdk.UpdateDomainsRequestRegistration` — Buy the domain through Whop, or transfer in a domain you own elsewhere with `auth_code`, then renew it every year and let Whop run its DNS. Pass `null` to release an unpaid or failed purchase, or to cancel a transfer while its current registrar can still stop it.
    
</dd>
</dl>

<dl>
<dd>

**subdomain:** `*whopsdk.UpdateDomainsRequestSubdomain` — Use a subdomain of a domain this account bought through Whop, such as shop.example.com under example.com. It's the default when you add such a subdomain without a capability. Whop publishes its DNS records in the root domain's zone, so it needs nothing from you: it stays `pending` until the root domain is set up, then turns `ready`. Whop releases it, and its website, when the account no longer holds the root domain, and deletes it when the root domain leaves the account. Pass `null` to release it. Can't be combined with `verification` or `registration`.
    
</dd>
</dl>

<dl>
<dd>

**transfer:** `*whopsdk.UpdateDomainsRequestTransfer` — Move a domain registered through Whop out of this account. For `internal`, turning it on returns a code in `transfer.code`. The receiving account enters it as `registration.auth_code` on its own copy of the domain. Whop then removes the domain's email, email addresses and Apple Pay from this account. It moves the registration with its expiry and stops charging this account to renew it. Then it removes the domain from this account. Pass `null` to turn it off and invalidate the code, until another account has entered it. For `external`, Whop unlocks the domain at its registrar. Then it turns off the domain's website, email, Apple Pay, pixel, subdomains and DNS. After that, `transfer.code` shows the registrar's auth code for the new registrar. The domain leaves this account when the transfer completes. Pass `null` before then to lock the domain again and keep its registration on Whop.
    
</dd>
</dl>

<dl>
<dd>

**verification:** `*whopsdk.UpdateDomainsRequestVerification` — Prove you control the domain's DNS: Whop returns a TXT record to publish in `issues`, and whoever publishes it owns the domain on Whop. Pass `null` to release it. Can't be combined with `registration`.
    
</dd>
</dl>

<dl>
<dd>

**website:** `*whopsdk.UpdateDomainsRequestWebsite` — Serve a Whop website on the domain. Pass `null` to stop serving it; the domain keeps its other capabilities.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Domains.Check(ID, request) -> *whopsdk.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Checks the domain's DNS, payment, and provider state again now instead of at its next scheduled check. With `pixel_audit`, it also starts a new audit of the site's pixel. Returns the domain as saved. Retrieve it again to see the result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CheckDomainsRequest{
    ID: "id",
}
client.Domains.Check(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Domain ID, prefixed `dom_`.
    
</dd>
</dl>

<dl>
<dd>

**pixelAudit:** `*bool` — Whether to also start a new pixel audit of a site Whop has audited before. A site is audited at most once an hour, as `pixel.audit.next_check_at` shows. With `domain:read` but not `domain:manage`, the check only starts the audit.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Economic Intelligence
<details><summary><code>client.EconomicIntelligence.List() -> *whopsdk.ListEconomicIntelligenceResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated. Use `GET /recommended_actions` instead. Lists an account's recommendations, newest first by default. `status: ready` lists what the account can act on now. Any other listing is its history of runs. Executed recommendations and runs stay listed after Economic Intelligence turns off. New recommendations are offered only to businesses it is written for. For visitor countries, page views, ad impressions and clicks, or payment volume over a time range, use `GET /stats/time_series/:metric`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListEconomicIntelligenceRequest{}
client.EconomicIntelligence.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Defaults to the API key's own account. Omit with `has_run` for the runs on every account you can read.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListEconomicIntelligenceRequestStatus` — `ready` lists the recommendations the account can run now. A run status lists only the runs in that state. `queued`, `pending` and `superseded` are no longer listed and answer nothing.
    
</dd>
</dl>

<dl>
<dd>

**hasRun:** `*bool` — When true, only recommendations someone has started running, by any user. Without `account_id`, covers every account you can read.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListEconomicIntelligenceRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListEconomicIntelligenceRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EconomicIntelligence.Update(ID, request) -> *whopsdk.EconomicIntelligence</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated. Use `POST /recommended_actions/:id/dismiss` instead.Dismisses a ready recommendation. Send `status: superseded`. A recommendation that is already superseded stays unchanged. Other statuses and fields return a `400` that names `/api/v1/recommended_actions`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateEconomicIntelligenceRequest{
    ID: "id",
    Status: whopsdk.UpdateEconomicIntelligenceRequestStatusSuperseded,
}
client.EconomicIntelligence.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Recommendation ID, prefixed `reca_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Defaults to the API key's own account.
    
</dd>
</dl>

<dl>
<dd>

**status:** `whopsdk.UpdateEconomicIntelligenceRequestStatus` — Use `superseded` to dismiss a ready recommendation.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Email addresses
<details><summary><code>client.EmailAddresses.List() -> *whopsdk.ListEmailAddressesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the email addresses of the accounts you can read, and the mailboxes you own. A password is included only for mailboxes you can use.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListEmailAddressesRequest{}
client.EmailAddresses.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only addresses belonging to this account, prefixed biz_.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListEmailAddressesRequestOrder` — Field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListEmailAddressesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.Create(request) -> *whopsdk.EmailAddress</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a mailbox on one of the account's domains. The domain needs the `email` capability turned on. The address can be created and signed in to while email is still setting up, and it can send once email is `ready`. Give it to a team member with `user_id`, or leave it out to share the mailbox with the account. Creating an address this account deleted brings the mailbox back, with its mail and a new password.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateEmailAddressesRequest{
    Address: "marcus@shinetime.example",
}
client.EmailAddresses.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed biz_. Required for user credentials; otherwise defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**address:** `string` — The full address, such as support@example.com. The part before the @ can use letters, numbers, dots, dashes, underscores and plus signs.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — ID of the team member who owns the mailbox, prefixed `user_`. Only they can read it or send from it. Leave it out, or pass `null`, to share the mailbox with the account. Giving an owned mailbox to someone else empties it: the owner's mail is never shown to anyone else.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.Retrieve(ID) -> *whopsdk.EmailAddress</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an email address. Its owner can always retrieve it; anyone else needs `email:read`. The password is included only if you can use the mailbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveEmailAddressesRequest{
    ID: "id",
}
client.EmailAddresses.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Email address ID, prefixed `emaddr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.Delete(ID) -> *whopsdk.EmailAddress</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes the address. Mail apps signed in to it lose access, and mail sent to it is no longer received. Its mail is kept, and creating the address again in this account brings the mailbox back.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteEmailAddressesRequest{
    ID: "id",
}
client.EmailAddresses.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Email address ID, prefixed `emaddr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.Update(ID, request) -> *whopsdk.EmailAddress</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gives the mailbox to a team member, or shares it with the account, under a new password. A mailbox that had an owner starts empty, because its earlier mail is private to that owner; mail apps sync it again from the start.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateEmailAddressesRequest{
    ID: "id",
}
client.EmailAddresses.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Email address ID, prefixed `emaddr_`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — ID of the team member who owns the mailbox, prefixed `user_`. Only they can read it or send from it. Leave it out, or pass `null`, to share the mailbox with the account. Giving an owned mailbox to someone else empties it: the owner's mail is never shown to anyone else.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.Mobileconfig(ID) -> string</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Downloads an Apple configuration profile that adds the mailbox to Mail on a Mac, iPhone or iPad, signed in and ready to send. Only the owner can download it for an owned mailbox; a shared one needs `email:read` and `email:send`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MobileconfigEmailAddressesRequest{
    ID: "id",
}
client.EmailAddresses.Mobileconfig(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Email address ID, prefixed `emaddr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailAddresses.ResetPassword(ID) -> *whopsdk.EmailAddress</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gives the mailbox a new password. Every mail app signed in with the old one loses access. Only the owner can reset an owned mailbox; a shared one needs `email:read` and `email:send`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResetPasswordEmailAddressesRequest{
    ID: "id",
}
client.EmailAddresses.ResetPassword(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Email address ID, prefixed `emaddr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Events
<details><summary><code>client.Events.List() -> *whopsdk.ListEventsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists identity-linked events, most recent first by default. Pass `identifier` for one person's journey, or omit it to list an account's events within a time range. Events have the same shape as the `POST /events` intake: attribution in `context`, identity in `user`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListEventsRequest{}
client.Events.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**identifier:** `*string` — Any hard identifier of the person: a person ID (prsn_*), user ID, email, phone number, or a tracking cookie value (wuid, anonymous ID, fbp/fbc/ttp/ga). Omit to list recent events for the account.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Optional for account API keys; required for credentials that can access multiple accounts.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*time.Time` — Start of the time range as an ISO 8601 timestamp. Required when identifier is omitted.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*time.Time` — End of the time range as an ISO 8601 timestamp. Required when identifier is omitted; otherwise defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListEventsRequestDirection` — The order events are returned in by time. Defaults to desc (most recent first); asc reads a journey forwards from where it starts. after and before always page forwards and backwards through that order.
    
</dd>
</dl>

<dl>
<dd>

**event:** `*string` — Full event names to filter by, comma-separated (payment.completed, pixel.lead, pixel.page, pixel.custom:<name>) — the same vocabulary the events / people metrics use.
    
</dd>
</dl>

<dl>
<dd>

**source:** `*string` — Canonical source path, exact or with a trailing :* prefix (whop:<campaign>:*, ext:meta:*, referrer:<domain>, direct, unknown). Selects conversions credited to this source.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.ListEventsRequestAttributionModel` — Attribution model for the source filter (defaults to last_touch).
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — Country codes to filter by, comma-separated.
    
</dd>
</dl>

<dl>
<dd>

**city:** `*string` — Cities to filter by, comma-separated.
    
</dd>
</dl>

<dl>
<dd>

**device:** `*string` — Device families to filter by, comma-separated (e.g. iPhone, Mac).
    
</dd>
</dl>

<dl>
<dd>

**browser:** `*string` — Browser families to filter by, comma-separated (e.g. Chrome, Mobile Safari).
    
</dd>
</dl>

<dl>
<dd>

**os:** `*string` — Operating system families to filter by, comma-separated (e.g. iOS, Windows).
    
</dd>
</dl>

<dl>
<dd>

**utmSource:** `*string` — utm_source values to filter by, comma-separated.
    
</dd>
</dl>

<dl>
<dd>

**hostname:** `*string` — Page hostnames to filter by, comma-separated.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*string` — Page paths to filter by, comma-separated.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.Create(request) -> *whopsdk.CreateEventsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Records what an actor did, such as a page view, a lead or a purchase. Whop attributes it to the ads and links that drove it. Send one event, or up to 100 events in `events`. Whop accepts all of them or none. A server sends events with an API key. A browser sends them with no credential, as the Whop Pixel does. Whop sets the event time, the IP address and the location.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateEventsRequestBody{
    EventInput: &whopsdk.EventInput{
        AccountID: "biz_xxxxxxxxxxxxxx",
        Type: whopsdk.EventInputTypeView,
    },
}
client.Events.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreateEventsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.Pulse() -> *whopsdk.PulseEventsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a fully anonymized feed of recent money movement across Whop, most recent first, such as purchases, card spend, and transfers between accounts. Each item carries only its `type`, a USD amount, a coarse location, and a timestamp coarsened to the minute. The payload is identical for every caller and requires no authentication.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PulseEventsRequest{}
client.Events.Pulse(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**event:** `*string` — Filter to one or more types, comma separated — for example `purchase,card_spend`. These are the item's `type`, not its `event_name`: several types share the `ledger_line.created` event name. Omit for every type in the feed. Values outside the feed's own set are rejected.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.ValidatePixel(request) -> *whopsdk.PixelValidation</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Checks whether the Whop pixel is installed for an account, or on one page when you pass a `url`. Use it before launching an ad to confirm its destination is tracked, or in a setup flow to tell a merchant whether their install is live.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ValidatePixelEventsRequest{}
client.Events.ValidatePixel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account to check. Defaults to the authenticated account.
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — A page to check for the pixel, such as an ad destination. Events from that page settle the answer; if it hasn't sent any lately, it is fetched and its source read for the pixel and the conversion events wired on it. Omit it to check the account from its events alone.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experiences
<details><summary><code>client.Experiences.List() -> *whopsdk.ListExperiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the experiences in an account, optionally filtered to those attached to one product or powered by one app.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListExperiencesRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    ProductID: whopsdk.String(
        "prod_xxxxxxxxxxxxx",
    ),
    AppID: whopsdk.String(
        "app_xxxxxxxxxxxxxx",
    ),
    CreatedBefore: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    CreatedAfter: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.Experiences.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — Filter to only experiences attached to this product identifier.
    
</dd>
</dl>

<dl>
<dd>

**appID:** `*string` — Filter to only experiences powered by this app identifier.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only return experiences created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only return experiences created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list experiences for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Create(request) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an experience for an account, powered by an app such as courses, forums, or chat. Attach it to a product with `POST /experiences/:id/attach` to give that product's customers access.

Required permissions:
 - `experience:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateExperiencesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    AppID: "app_xxxxxxxxxxxxxx",
}
client.Experiences.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to create this experience for.
    
</dd>
</dl>

<dl>
<dd>

**appID:** `string` — The unique identifier of the app that powers this experience.
    
</dd>
</dl>

<dl>
<dd>

**isPublic:** `*bool` — Whether the experience is publicly accessible without a membership.
    
</dd>
</dl>

<dl>
<dd>

**logo:** `*whopsdk.CreateExperiencesRequestLogo` — A logo image displayed alongside the experience name.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The display name of the experience. Defaults to the app's name if not provided.
    
</dd>
</dl>

<dl>
<dd>

**notificationsEnabled:** `*bool` — Whether Whop app notifications are enabled for this experience. Webhooks still fire.
    
</dd>
</dl>

<dl>
<dd>

**sectionID:** `*string` — The unique identifier of the section to place the experience in.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Retrieve(ID) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing experience.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
}
client.Experiences.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an experience and detaches it from every product, removing customer access to it. Returns `true` on success.

Required permissions:
 - `experience:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
}
client.Experiences.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Update(ID, request) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an experience's name, logo, visibility, or notification setting, or moves it to another section or position.

Required permissions:
 - `experience:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
}
client.Experiences.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience to update.
    
</dd>
</dl>

<dl>
<dd>

**accessLevel:** `*whopsdk.ExperienceAccessLevels` — The access level of the experience.
    
</dd>
</dl>

<dl>
<dd>

**isPublic:** `*bool` — Whether the experience is publicly accessible without a membership.
    
</dd>
</dl>

<dl>
<dd>

**logo:** `*whopsdk.UpdateExperiencesRequestLogo` — A logo image displayed alongside the experience name.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The display name of the experience.
    
</dd>
</dl>

<dl>
<dd>

**notificationsEnabled:** `*bool` — Whether Whop app notifications are enabled for this experience. Webhooks still fire.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*string` — The position of the experience within its section for display ordering.
    
</dd>
</dl>

<dl>
<dd>

**sectionID:** `*string` — The unique identifier of the section to move the experience into.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Attach(ID, request) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Attaches an experience to a product, giving the product's customers access to it.

Required permissions:
 - `experience:attach`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AttachExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
    ProductID: "prod_xxxxxxxxxxxxx",
}
client.Experiences.Attach(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience to attach.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `string` — The unique identifier of the product to attach the experience to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Detach(ID, request) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Detaches an experience from a product, removing customer access to it through that product.

Required permissions:
 - `experience:detach`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DetachExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
    ProductID: "prod_xxxxxxxxxxxxx",
}
client.Experiences.Detach(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience to detach.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `string` — The unique identifier of the product to detach the experience from.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiences.Duplicate(ID, request) -> *whopsdk.Experience</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Duplicates an experience and attaches the copy to the same products as the original. Forum and chat copies keep the original's settings, such as who can post or comment. No content, such as posts, messages, or lessons, is copied.

Required permissions:
 - `experience:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DuplicateExperiencesRequest{
    ID: "exp_xxxxxxxxxxxxxx",
}
client.Experiences.Duplicate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the experience to duplicate.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The display name for the duplicated experience. Defaults to the original experience's name.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experiments
<details><summary><code>client.Experiments.List() -> *whopsdk.ListExperimentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the experiments and feature flags owned by an account. Requires `experiment:read` on the account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListExperimentsRequest{}
client.Experiments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Owning account ID.
    
</dd>
</dl>

<dl>
<dd>

**relatedResource:** `*whopsdk.ExperimentResourceReference` — Filter by related resource; requires account_id.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListExperimentsRequestStatus` — Only experiments with this status.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListExperimentsRequestOrder` — The field to sort experiments by. `lift` puts the experiment whose primary measure moved the most first. With `account_id=global` only `lift` and `created_at` are allowed.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListExperimentsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Create(request) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an experiment or feature flag in `draft` status for an account. Nothing is served until you activate it with `POST /experiments/:id/activate`, which needs Economic Intelligence on for the account. Requires `experiment:manage` on the account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateExperimentsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    FlagKey: "checkout_redesign_v2",
}
client.Experiments.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Owning account ID. Required; ownership cannot change.
    
</dd>
</dl>

<dl>
<dd>

**bucketBy:** `*whopsdk.CreateExperimentsRequestBucketBy` — Randomization unit, and the only identity the assignment is keyed on. Evaluation fails rather than falling back to another identity. `user` (default) uses `subject[user_id]`. `account` uses `subject[account_id]`, so every user of an account gets the same arm. `anonymous` uses the anonymous id and survives sign-in. `member` uses `subject[member_id]`, the member of the account the subject is, with or without a user. Fixed after creation.
    
</dd>
</dl>

<dl>
<dd>

**control:** `*whopsdk.CreateExperimentsRequestControl` 
    
</dd>
</dl>

<dl>
<dd>

**decisionMode:** `*whopsdk.CreateExperimentsRequestDecisionMode` — How the experiment is decided. `autopilot` ends it as soon as a result is outside the margin of error, shipping the arm that won or keeping control if it lost. If its window passes with no clear result, `autopilot` keeps control. `require_approval` leaves every arm serving for the owner to end. Omit to leave it to the owner. Not accepted on feature flags.
    
</dd>
</dl>

<dl>
<dd>

**flagKey:** `string` — Developer-chosen handle referenced from code, used in evaluation and results calls. Interchangeable with the returned `expt_` id anywhere the API takes an experiment identifier.
    
</dd>
</dl>

<dl>
<dd>

**hypothesis:** `*string` — Required for full experiments; rejected on feature flags. Structure it as "If we [change] for [cohort], then [measurable behavior] will [increase/decrease], resulting in [business outcome], because [evidence]. Created by [name]." Evidence should be something real — a baseline number, a funnel breakdown — not a guess, and [name] is you, not something to leave blank.
    
</dd>
</dl>

<dl>
<dd>

**kind:** `*whopsdk.CreateExperimentsRequestKind` — `experiment` assigns its subjects to arms and takes `variants`. `beforeafter` compares a change with the period before it: it assigns nobody and reads `target_stats`, or its `related_resource`'s primary stats when left out. Defaults to `experiment`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Up to 20 key-value pairs you can attach to the experiment for your own use, such as which pages it changes. Keys are at most 40 characters and values at most 500.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Human-readable display name. Defaults to `flag_key` when omitted.
    
</dd>
</dl>

<dl>
<dd>

**relatedResource:** `*whopsdk.ExperimentResourceReference` — Resource owned by the account that this experiment is bound to, such as an app or product. `null` when unbound. Fixed once the experiment first activates.
    
</dd>
</dl>

<dl>
<dd>

**targetStats:** `[]*whopsdk.ExperimentStat` — The measures the experiment sets out to move, as the stats API reads them. Only an account's experiment takes them.
    
</dd>
</dl>

<dl>
<dd>

**targetingRules:** `[]*whopsdk.CreateExperimentsRequestTargetingRulesItem` — Rules that decide which subjects qualify for the experiment. A subject that matches an `exclude` rule never qualifies. When there are `include` rules, a subject must match one of them and fall within its `pass_percentage`. Empty means every subject qualifies. Must be empty for a `beforeafter` experiment.
    
</dd>
</dl>

<dl>
<dd>

**variants:** `[]*whopsdk.CreateExperimentsRequestVariantsItem` — Treatment arms to create. Users outside every arm form the implicit `control` group. Required unless `feature_flag_only` is `true`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Exposures() -> *whopsdk.ExposuresExperimentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Evaluates experiments and feature flags for a subject and records an exposure. Pass `flag_key` to evaluate one flag, or `flag_keys` to evaluate several flags in one request. Omit both to evaluate every active flag in the account and related resource scope. Requires no authentication. When a credential resolves, the exposure event records its authentication method, API key ID, and signed-in user ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ExposuresExperimentsRequest{}
client.Experiments.Exposures(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**subject:** `*whopsdk.ExposuresExperimentsRequestSubject` — Bucketing subject: the user, member, account, or anonymous ID the experiment's `bucket_by` assigns on. Only the identity matching `bucket_by` is used. When it is missing, evaluating a single flag fails and a batch omits that experiment. Subjects outside every treatment range receive `control`. `subject[account_id]` also enables account-level targeting rules. Experiment ownership comes from the top-level `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**relatedResource:** `*whopsdk.ExperimentResourceReference` — Restricts batch evaluation to this related resource; omitted batches contain only unbound experiments.
    
</dd>
</dl>

<dl>
<dd>

**flagKey:** `*string` — Flag or experiment to evaluate — the flag_key handle or the `expt_` id. Omit to return all flags the caller qualifies for.
    
</dd>
</dl>

<dl>
<dd>

**flagKeys:** `*string` — Flags or experiments to evaluate in one request, as flag_key handles or `expt_` IDs. Each key gets the same evaluation and exposure as `flag_key`. The response leaves out a key it cannot assign to the subject. Do not send it with `flag_key`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when evaluating by flag_key or in a batch; optional for an expt_ ID.
    
</dd>
</dl>

<dl>
<dd>

**properties:** `*string` — JSON-encoded scalar values that property targeting conditions match against. Numeric and boolean strings are coerced. Nested query keys such as properties[variant]=pro remain accepted for existing callers.
    
</dd>
</dl>

<dl>
<dd>

**logExposure:** `*bool` — Set `false` to read an assignment without recording an exposure, such as when a client caches assignments up front and records the exposure when the arm is rendered. Omitted records the exposure.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Retrieve(ID) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves an experiment or feature flag by its `expt_` ID or `flag_key` handle. Requires `experiment:read` on the owning account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveExperimentsRequest{
    ID: "id",
}
client.Experiments.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Update(ID, request) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the targeting rules, treatment allocation, or hypothesis of an existing experiment or feature flag. To change its lifecycle, use the `activate`, `pause`, and `end` endpoints instead. Requires `experiment:manage` on the owning account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateExperimentsRequest{
    ID: "id",
}
client.Experiments.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>

<dl>
<dd>

**control:** `*whopsdk.UpdateExperimentsRequestControl` 
    
</dd>
</dl>

<dl>
<dd>

**decisionMode:** `*whopsdk.UpdateExperimentsRequestDecisionMode` — How the experiment is decided. `autopilot` ends it as soon as a result is outside the margin of error, shipping the arm that won or keeping control if it lost. If its window passes with no clear result, `autopilot` keeps control. `require_approval` leaves every arm serving for the owner to end. Send `null` to leave it to the owner. Not accepted on feature flags. Omit to leave unchanged.
    
</dd>
</dl>

<dl>
<dd>

**hypothesis:** `*string` — Omit to leave unchanged. Send an empty string to clear it. Not accepted on feature flags. When setting it, structure it as "If we [change] for [cohort], then [measurable behavior] will [increase/decrease], resulting in [business outcome], because [evidence]. Created by [name]." same as on create.
    
</dd>
</dl>

<dl>
<dd>

**relatedResource:** `*whopsdk.ExperimentResourceReference` — Resource owned by the account that this experiment is bound to, such as an app or product. `null` when unbound. Fixed once the experiment first activates.
    
</dd>
</dl>

<dl>
<dd>

**targetingRules:** `[]*whopsdk.UpdateExperimentsRequestTargetingRulesItem` — Rules that decide which subjects qualify for the experiment. A subject that matches an `exclude` rule never qualifies. When there are `include` rules, a subject must match one of them and fall within its `pass_percentage`. Empty means every subject qualifies. Must be empty for a `beforeafter` experiment.
    
</dd>
</dl>

<dl>
<dd>

**variants:** `[]*whopsdk.UpdateExperimentsRequestVariantsItem` — Grow treatment allocation. Pass every existing treatment with an equal-or-higher weight; append new names to add arms. Weights never decrease and arms are never removed. Omit to leave unchanged.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Activate(ID, request) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts or resumes an experiment or feature flag so evaluation begins serving it. Activating a draft sets `started_at`. Activating a paused experiment keeps the original start. Only drafts and paused experiments can be activated. Requires `experiment:manage` on the owning account. Activating needs Economic Intelligence on for the owning account. When it is off, the request returns `403` and the experiment keeps its status. Turn it on with `PATCH /accounts/:account_id/preferences`. Creating, editing, pausing, and ending an experiment without a winner do not need it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ActivateExperimentsRequest{
    ID: "id",
}
client.Experiments.Activate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>

<dl>
<dd>

**durationDays:** `*int` — Reporting window length in days, at most 7. Omit to use the default of 7 days. This does not automatically end the experiment.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.End(ID, request) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Concludes the experiment and records required `findings`. Pass `winning_arm` to serve the winning treatment to everyone. A treatment on an automation is published as its live version. Omit it when control won. Ended experiments cannot restart, but may be ended again to correct the winner. Requires `experiment:manage` on the owning account. Passing `winning_arm` needs Economic Intelligence on for the owning account, like activating. Ending without one does not.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.EndExperimentsRequest{
    ID: "id",
    Findings: "Treatment lifted signups 12%, shipping it to everyone.",
}
client.Experiments.End(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>

<dl>
<dd>

**findings:** `string` — What you learned and why you chose this outcome. Required.
    
</dd>
</dl>

<dl>
<dd>

**winningArm:** `*string` — The treatment that won. Setting it rolls that arm out: every later evaluation returns it to every caller, ignoring targeting and allocation, and exposures stop being recorded. Omit it when control won — an ended experiment with no winning arm evaluates to `control` for everyone, so ending again without one also reverts a rollout recorded by mistake. Not accepted on feature flags, which evaluate to disabled once ended.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Pause(ID) -> *whopsdk.Experiment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pauses an active experiment or feature flag: evaluation stops serving it and exposures stop flowing. Assignments are keyed on stable identity, so users return to their original arm when the experiment resumes. Requires `experiment:manage` on the owning account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PauseExperimentsRequest{
    ID: "id",
}
client.Experiments.Pause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experiments.Results(ID) -> *whopsdk.ResultsExperimentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns an experiment's results: one reading per target stat, with the arms it was read on. Requires `experiment:read` on the owning account, and the read scope of each target stat's metric, `stats:read` for most.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResultsExperimentsRequest{
    ID: "id",
}
client.Experiments.Results(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The experiment identifier, the `expt_` id or the `flag_key` handle.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID. Required when `id` is a flag key, optional for an `expt_` ID.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Start of the reporting window, as an ISO 8601 date or timestamp. Defaults to the experiment's start date.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — End of the reporting window, as an ISO 8601 date or timestamp. Defaults to today.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Exports
<details><summary><code>client.Exports.List() -> *whopsdk.ListExportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the exports requested for an account, newest first. Only exports of resources the credential is allowed to export are returned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListExportsRequest{}
client.Exports.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to list exports for, prefixed `biz_`. Defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**resource:** `*whopsdk.ListExportsRequestResource` — Only return exports of this resource.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListExportsRequestStatus` — Only return exports in this status.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return exports created at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return exports created at or before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListExportsRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListExportsRequestDirection` — The sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Exports.Create(request) -> *whopsdk.Export</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts an asynchronous export of a resource for an account. Returns the export in `pending`. Poll `GET /exports/:id` until `status` is `completed` or `failed`, then check `download_url`. The `tax_reports` resource is not available to all accounts yet.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateExportsRequest{
    Resource: whopsdk.CreateExportsRequestResourceAdCampaigns,
}
client.Exports.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to export from, prefixed `biz_`. Defaults to the credential's account.
    
</dd>
</dl>

<dl>
<dd>

**columns:** `[]string` — Column keys to include. Empty means all columns for the resource.
    
</dd>
</dl>

<dl>
<dd>

**filters:** `map[string]any` — Resource-specific filters. For a native REST resource, such as `payouts`, `transfers`, or `products`, these are the query parameters of its list endpoint. For a dashboard table, they are the table's filters. For `tax_reports`, pass `document_type`, `from`, and `to`. Pass no other filters. `document_type` is `jurisdiction_report`, `transaction_report`, or `remittance_letter`. `jurisdiction_report` is a CSV of sales and tax totals for each tax jurisdiction. `transaction_report` is a CSV with one row for each sale, refund, or lost dispute and tax jurisdiction. `remittance_letter` is a PDF of the tax Whop collected and remits for the account. `from` and `to` are ISO 8601 timestamps or dates that cover at most 366 days. A date starts at midnight in `timezone`. A period with nothing to report completes with `download_url` set to `null`.
    
</dd>
</dl>

<dl>
<dd>

**resource:** `whopsdk.CreateExportsRequestResource` — The resource to export, such as `payouts`, `receipts`, or `members`.
    
</dd>
</dl>

<dl>
<dd>

**sendEmail:** `*bool` — Whether to send an email when the export is ready. Defaults to `true`.
    
</dd>
</dl>

<dl>
<dd>

**timezone:** `*string` — IANA timezone for date columns, such as `America/New_York`. Defaults to `UTC`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Exports.Retrieve(ID) -> *whopsdk.Export</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an export's status and download link. `download_url` is `null` if a completed export has no records.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveExportsRequest{
    ID: "id",
}
client.Exports.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The export ID, prefixed `exprt_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## External Accounts
<details><summary><code>client.ExternalAccounts.List() -> *whopsdk.ListExternalAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the external accounts linked to an account or user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListExternalAccountsRequest{}
client.ExternalAccounts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The Account that the external accounts are connected to. Provide either this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The User that the external accounts are connected to. Provide either this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*whopsdk.ListExternalAccountsRequestPlatform` — Only return external accounts for the platform that is specified. An `aimerce` account is returned only with this filter, which requires the `company:manage_checkout` scope instead of `social_account:read`. A `stripe` or `shopify` account is also returned only with this filter, which requires the `payout:account:update` scope.
    
</dd>
</dl>

<dl>
<dd>

**trustLevel:** `*whopsdk.ListExternalAccountsRequestTrustLevel` — Only return external accounts linked with this trust level, such as `oauth` for accounts connected through OAuth.
    
</dd>
</dl>

<dl>
<dd>

**verified:** `*bool` — Only return external accounts that are verified on the platform.
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `*whopsdk.ListExternalAccountsRequestScopesItem` — Only return external accounts that have these scopes.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListExternalAccountsRequestOrder` — The field to sort external accounts by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListExternalAccountsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ExternalAccounts.Create(request) -> *whopsdk.ExternalAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates or returns a Whop-managed TikTok account for an account, or connects the account's existing Klaviyo account with a private API key. Whop no longer creates Facebook pages.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateExternalAccountsRequestBody{
    Aimerce: &whopsdk.CreateAimerceExternalAccount{
        APIKey: "api_key",
    },
}
client.ExternalAccounts.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreateExternalAccountsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ExternalAccounts.Connect(request) -> *whopsdk.ConnectExternalAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts an OAuth connection flow and returns an `authorize_url` to send the user to, where they connect an external account. Personal profile connections must be completed in a browser signed in as the Whop user who started the flow.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ConnectExternalAccountsRequest{
    Platform: whopsdk.ConnectExternalAccountsRequestPlatformTiktok,
    RedirectURL: "https://whop.com/dashboard/biz_xxxxxxxxxxxxxx/settings",
}
client.ExternalAccounts.Connect(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The Account (biz_ identifier) to connect the external account for. An account-scoped API key may omit this to default to its own account. Omit for user profile connections.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.ConnectExternalAccountsRequestPlatform` — The platform to connect the external account on. Use `tiktok` to connect the authenticated user’s TikTok profile, `linkedin` for their LinkedIn profile, `youtube` for their YouTube channel, or `x` for their X profile. Use `stripe` to let Whop read the past payments of the account’s Stripe account: pass `account_id`, and the user installs Whop’s app in Stripe. Use `square` to let Whop read the past payments of the account’s Square account: pass `account_id`, and the user approves Whop’s app in Square. `stripe` and `square` require the `payout:account:update` scope instead of `social_account:create`.
    
</dd>
</dl>

<dl>
<dd>

**redirectURL:** `string` — Where to send the user once they finish connecting their accounts. Must be an `https` URL on whop.com; any other host is rejected. On success, the user is redirected with an `external_account_connected` query param naming the platform; if the connection fails, with an `external_account_error` query param instead. The same values also arrive as `social_account_connected` / `social_account_error`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ExternalAccounts.Delete(ID) -> *whopsdk.DeleteExternalAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disconnects an external account from an account or user without deleting the underlying platform account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteExternalAccountsRequest{
    ID: "id",
}
client.ExternalAccounts.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the external account to disconnect.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The Account that the external account is connected to. Provide either this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The User that the external account is connected to. Provide either this or account_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ExternalAccounts.Refresh(ID, request) -> *whopsdk.ExternalAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated. Returns the external account unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RefreshExternalAccountsRequest{
    ID: "id",
}
client.ExternalAccounts.Refresh(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The external account (a sacc_ identifier) to refresh.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The Account (biz_ identifier) the external account is connected to. An account-scoped API key may omit this to default to its own account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## FeeMarkups
<details><summary><code>client.FeeMarkups.List() -> *whopsdk.ListFeeMarkupsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the fee markups configured for an account. For a platform account, returns the platform's default markups.

Required permissions:
 - `company:update_child_fees`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFeeMarkupsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.FeeMarkups.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list fee markups for. Pass a platform account identifier to retrieve platform default markups.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FeeMarkups.Create(request) -> *whopsdk.FeeMarkup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates or updates an account's markup for one fee type. If the account already has a markup for that `fee_type`, it is updated with the new values.

Required permissions:
 - `company:update_child_fees`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateFeeMarkupsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    FeeType: whopsdk.FeeMarkupTypesCryptoWithdrawalMarkup,
}
client.FeeMarkups.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to create or update the fee markup for.
    
</dd>
</dl>

<dl>
<dd>

**feeType:** `whopsdk.FeeMarkupTypes` — The type of fee this markup applies to, such as processing or platform fees.
    
</dd>
</dl>

<dl>
<dd>

**fixedFeeUsd:** `*float64` — The fixed fee amount in USD to charge per transaction. Must be between 0 and 50.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value metadata to attach to this fee markup.
    
</dd>
</dl>

<dl>
<dd>

**notes:** `*string` — Internal notes about this fee markup for record-keeping purposes.
    
</dd>
</dl>

<dl>
<dd>

**percentageFee:** `*float64` — The percentage fee to charge per transaction. Must be between 0 and 25.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FeeMarkups.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a fee markup, removing the custom fee override so the account reverts to its parent account's default fees.

Required permissions:
 - `company:update_child_fees`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteFeeMarkupsRequest{
    ID: "id",
}
client.FeeMarkups.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the fee markup to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## FeedbackSubmissions
<details><summary><code>client.FeedbackSubmissions.Create(request) -> *whopsdk.CreateFeedbackSubmissionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submits an issue or an unanswered question to Whop for review, recorded under the authenticated user, account, or app. Returns a receipt once the submission is accepted; processing is asynchronous and no reply is sent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateFeedbackSubmissionsRequest{
    Content: "The docs omit the required permission",
    Source: whopsdk.CreateFeedbackSubmissionsRequestSourceMcpReportFeedback,
}
client.FeedbackSubmissions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The ID of the account the feedback is about (biz_...), if any. Recorded as context only; it does not require or grant access to that account.
    
</dd>
</dl>

<dl>
<dd>

**content:** `string` — The problem or question in plain text, with enough context to act on. Leave out credentials, personal data, and payment details.
    
</dd>
</dl>

<dl>
<dd>

**source:** `whopsdk.CreateFeedbackSubmissionsRequestSource` — What kind of submission this is. Use api_report_feedback for an issue or api_ask_question for an unanswered question. The other values are reserved for Whop's own clients: the hosted MCP server, the Whop CLI, and Whop AI chat.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Files
<details><summary><code>client.Files.List() -> *whopsdk.ListFilesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the files with the given IDs, newest first — fetch a batch in one request instead of retrieving each file individually. Only files you created are returned; IDs that do not exist, or that another credential created, are omitted. For a batch larger than one page, follow `page_info` with the same `file_ids` to walk the rest.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFilesRequest{
    FileIDs: []*string{
        whopsdk.String(
            "file_xxxxxxxxxxxxx",
        ),
    },
}
client.Files.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fileIDs:** `*string` — The files to return, each prefixed `file_`. Repeat the parameter to pass several, up to 250 per request. Batches of up to 100 answer in one page by default; larger batches page at up to 100 per response.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListFilesRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListFilesRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Files.Create(request) -> *whopsdk.File</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a file and returns a presigned destination to upload its bytes to. PUT the bytes to `upload_url` (single-part), or to each of `multipart_upload_urls` and then call Complete File Multipart Upload. Once the bytes land the file becomes `ready`, and its ID can be attached wherever a file is accepted — account legal documents, dispute evidence documents. For a step-by-step walkthrough of single-part and multipart uploads, see the [direct file uploads guide](/developer/guides/direct-file-uploads).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateFilesRequest{
    Filename: "terms.pdf",
}
client.Files.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**byteSize:** `*int` — The file's size in bytes. Required when `multipart` is `true`. Multipart uploads support at most 10,000 parts of 5MB each (about 50 GB).
    
</dd>
</dl>

<dl>
<dd>

**filename:** `string` — The name of the file including its extension, e.g. `terms.pdf`.
    
</dd>
</dl>

<dl>
<dd>

**multipart:** `*bool` — Upload the file in 5MB parts. Required for files larger than 5GB; useful above ~100MB. The file must be larger than 5MB.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.CreateFilesRequestVisibility` — `public` files are served via an unsigned CDN URL — use for assets anyone may see. `private` files are served via a signed, expiring URL — use for sensitive documents. Defaults to `private`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Files.Retrieve(ID) -> *whopsdk.File</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a file you uploaded — poll it after uploading the bytes to see `upload_status` become `ready`. Only the creator can retrieve a file this way; a file attached to another resource is read through that resource.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveFilesRequest{
    ID: "id",
}
client.Files.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the file, prefixed `file_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Files.Complete(ID, request) -> *whopsdk.File</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assembles the parts of a multipart upload after every part has been PUT to its presigned URL. Pass the `multipart_upload_id` from Create File and each part's `ETag` response header. For a step-by-step walkthrough of multipart uploads, see the [direct file uploads guide](/developer/guides/direct-file-uploads).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CompleteFilesRequest{
    ID: "id",
    MultipartParts: []*whopsdk.CompleteFilesRequestMultipartPartsItem{
        &whopsdk.CompleteFilesRequestMultipartPartsItem{
            Etag: "etag-1",
            PartNumber: 1,
        },
    },
    MultipartUploadID: "upload-id",
}
client.Files.Complete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the file, prefixed `file_`.
    
</dd>
</dl>

<dl>
<dd>

**multipartParts:** `[]*whopsdk.CompleteFilesRequestMultipartPartsItem` — Every uploaded part, in order.
    
</dd>
</dl>

<dl>
<dd>

**multipartUploadID:** `string` — The ID of the multipart upload, returned by Create File.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## FinancialActivity
<details><summary><code>client.FinancialActivity.List() -> *whopsdk.ListFinancialActivityResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns an account's or user's activity feed: every movement of money in or out.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFinancialActivityRequest{}
client.FinancialActivity.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID (a biz_ identifier). Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**includeOwnedAccounts:** `*bool` — When true, aggregates the authenticated user's personal ledger with the businesses they own (owner role with balance read) into one feed. Requires user_id to be the authenticated user; cannot be combined with account_id or the settlement-date filters. Each returned row includes the owning `account`.
    
</dd>
</dl>

<dl>
<dd>

**includeResource:** `*bool` — Whether to include the `resource` field in the response or not. Consider passing `false` if you need a fast response without as many rich details.
    
</dd>
</dl>

<dl>
<dd>

**lineTypes:** `*whopsdk.ListFinancialActivityRequestLineTypesItem` — Optional ledger line categories to include. Some categories (for example `onchain_deposit`, which covers inbound crypto deposits such as MoonPay onramps) are only returned when explicitly requested here.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListFinancialActivityRequestDirection` — Optional direction filter. `money_in` returns positive activity and `money_out` returns negative activity.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `*string` — Optional prefixed resource ID. Returns activity associated with that resource.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Filter activity by payment ID (pay_), including related refunds, disputes, and fees. Combines with resource_id and other filters within the selected accounts. Unknown payments return an empty list.
    
</dd>
</dl>

<dl>
<dd>

**activityID:** `*string` — Optional ledger activity ID (for example `line_3`). Returns at most that one activity.
    
</dd>
</dl>

<dl>
<dd>

**excludeInternalMovements:** `*bool` — Whether to exclude balance reservations and balanced movements between the account's own balances.
    
</dd>
</dl>

<dl>
<dd>

**balanceType:** `*whopsdk.ListFinancialActivityRequestBalanceType` — Which balance the activity changes. `total` includes available, pending, and reserved funds. `available` includes only movements into or out of available funds, including reservations, releases, and fees. Movements within the selected balance are omitted. Omit to preserve the existing activity feed. Requires account_id or user_id; cannot be combined with available_after or available_before.
    
</dd>
</dl>

<dl>
<dd>

**withdrawalID:** `*string` — Withdrawal ID (wdrl_). With balance_type=available, selects the same period as its statement, after the previous withdrawal and through this withdrawal, excluding this withdrawal and its fee. Requires a single account. Overrides currency and posted-date filters.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Optional currency code filter, for example `usd`.
    
</dd>
</dl>

<dl>
<dd>

**postedAfter:** `*time.Time` — Only include rows posted after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**postedBefore:** `*time.Time` — Only include rows posted before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**availableAfter:** `*time.Time` — Only include balance credits and debits available on or after this `YYYY-MM-DD` date (UTC), distinct from posted_at. Requires currency.
    
</dd>
</dl>

<dl>
<dd>

**availableBefore:** `*time.Time` — Only include balance credits and debits available on or before this `YYYY-MM-DD` date (UTC). Set equal to available_after for a single day. Requires currency.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Maximum number of rows to return.
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` — Cursor returned by the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## FinancialReports
<details><summary><code>client.FinancialReports.Retrieve() -> *whopsdk.RetrieveFinancialReportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a financial report — balance activity, income statement, or balance summary — for an account over a date range.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveFinancialReportsRequest{
    AccountID: "account_id",
    ReportType: whopsdk.RetrieveFinancialReportsRequestReportTypeBalanceSummary,
}
client.FinancialReports.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account that owns the report, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**reportType:** `whopsdk.RetrieveFinancialReportsRequestReportType` — The type of financial report to generate.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Filter rows to this currency, for example `usd`. Defaults to `usd` unless `in_currency` is provided.
    
</dd>
</dl>

<dl>
<dd>

**inCurrency:** `*string` — Aggregate all activity into this display currency via FX conversion.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*time.Time` — Start of the report window as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*time.Time` — Exclusive end of the report window as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**groupBy:** `*whopsdk.RetrieveFinancialReportsRequestGroupBy` — Grouping granularity for report rows. Hourly grouping is supported for account-level balance activity reports only; hourly periods are timestamps in the requested timezone.
    
</dd>
</dl>

<dl>
<dd>

**timezone:** `*string` — IANA timezone (for example `America/New_York`) used to bucket report periods. Defaults to UTC. `from` and `to` remain exact instants.
    
</dd>
</dl>

<dl>
<dd>

**lineTypes:** `*whopsdk.RetrieveFinancialReportsRequestLineTypesItem` — Account-level balance activity only: ledger line categories to include.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.RetrieveFinancialReportsRequestDirection` — Account-level balance activity only: include money moving in or money moving out.
    
</dd>
</dl>

<dl>
<dd>

**includePaymentFeeBreakdown:** `*bool` — Balance activity only: include payment costs grouped by payment method and provider.
    
</dd>
</dl>

<dl>
<dd>

**periodOnlyCurrencies:** `*bool` — Account-level balance activity only: return only currencies with cashflow in the exact requested window. Requires `from` and `to`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Financing Applications
<details><summary><code>client.FinancingApplications.List() -> *whopsdk.ListFinancingApplicationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists payment-financing applications. Without `account_id`, an account credential lists its own account and its direct subaccounts, but not deeper descendants, and a user credential lists every account it can read applications for.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFinancingApplicationsRequest{}
client.FinancingApplications.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only applications for this account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListFinancingApplicationsRequestStatus` — Only applications in this review state.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Applications created at or before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Applications created at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListFinancingApplicationsRequestOrder` — Field to sort by. Defaults to created_at.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListFinancingApplicationsRequestDirection` — Sort direction. Defaults to desc.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FinancingApplications.Create(request) -> *whopsdk.FinancingApplication</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts an application for payment-financing approval, or returns the account's open one: an application in `awaiting_review` takes precedence over one in `requires_collection`, and the open application is reused across different `Idempotency-Key` values. Creating an application does not submit it for review. The account must have a Whop balance set up, and accounts in restricted industries cannot apply. Once an application closes, the account can apply again.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateFinancingApplicationsRequest{}
client.FinancingApplications.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account applying, prefixed `biz_`. Defaults to the account behind an account credential; required with a user credential.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FinancingApplications.Retrieve(ID) -> *whopsdk.FinancingApplication</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a payment-financing application with its review state, requirements, saved answers, documents, current terms, and review feedback. Requires read access to the account that owns it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveFinancingApplicationsRequest{
    ID: "id",
}
client.FinancingApplications.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Financing application ID, prefixed `inrq_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FinancingApplications.Update(ID, request) -> *whopsdk.FinancingApplication</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Saves merchant answers to an application in `requires_collection`. The batch is atomic: if any answer is rejected, none are saved. Omitted requirements and answer fields are left unchanged. Saving answers does not submit the application; call Submit Financing Application when it is complete.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateFinancingApplicationsRequest{
    ID: "id",
    Answers: []*whopsdk.UpdateFinancingApplicationsRequestAnswersItem{
        &whopsdk.UpdateFinancingApplicationsRequestAnswersItem{
            RequirementID: "inrqi_xxxxxxxxxxxxxx",
        },
    },
}
client.FinancingApplications.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Financing application ID, prefixed `inrq_`.
    
</dd>
</dl>

<dl>
<dd>

**answers:** `[]*whopsdk.UpdateFinancingApplicationsRequestAnswersItem` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.FinancingApplications.Submit(ID, request) -> *whopsdk.FinancingApplication</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submits a complete application for financing review, recording the merchant's acceptance, who submitted, and when, then moving it to `awaiting_review`. Before calling, present the application's `terms.content`, policies, and disclosure to the merchant and collect affirmative acceptance; every resubmission needs acceptance again. Only an application in `requires_collection` can be submitted, including after a reviewer requests more information. Retry with the same `Idempotency-Key`: submitting an application already in review without a replay returns an error. Approval does not by itself enable financing payment methods.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SubmitFinancingApplicationsRequest{
    ID: "id",
    MerchantAcceptance: &whopsdk.SubmitFinancingApplicationsRequestMerchantAcceptance{
        Accepted: true,
        TermsVersion: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
    },
}
client.FinancingApplications.Submit(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Financing application ID, prefixed `inrq_`.
    
</dd>
</dl>

<dl>
<dd>

**merchantAcceptance:** `*whopsdk.SubmitFinancingApplicationsRequestMerchantAcceptance` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ForumPosts
<details><summary><code>client.ForumPosts.List() -> *whopsdk.ListForumPostsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of forum posts within a specific experience, with optional filtering by parent post or pinned status.

Required permissions:
 - `forum:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListForumPostsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    ExperienceID: "exp_xxxxxxxxxxxxxx",
}
client.ForumPosts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `string` — The unique identifier of the experience to list forum posts for.
    
</dd>
</dl>

<dl>
<dd>

**includeBountyAnchors:** `*bool` — Whether to include top-level bounty discussion anchors as rich forum items.
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `*string` — The unique identifier of a parent post to list comments for. When set, returns replies to that post.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — Whether to filter for only pinned posts. Set to true to return only pinned posts.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ForumPosts.Create(request) -> *whopsdk.ForumPost</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new forum post or comment within an experience. Supports text content, attachments, polls, paywalling, and pinning.

Required permissions:
 - `forum:post:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateForumPostsRequest{
    ExperienceID: "exp_xxxxxxxxxxxxxx",
}
client.ForumPosts.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company whose public forum to post in. Required when experience_id is 'public'. For example, 'biz_xxxxx'.
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.CreateForumPostsRequestAttachmentsItem` — A list of file attachments to include with the post, such as images or videos.
    
</dd>
</dl>

<dl>
<dd>

**content:** `*string` — The main body of the post in Markdown format. For example, 'Check out this **update**'. Hidden if the post is paywalled and the viewer has not purchased access.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `string` — The unique identifier of the experience to create this post in. For example, 'exp_xxxxx'. Pass 'public' along with account_id to automatically use the account's public forum.
    
</dd>
</dl>

<dl>
<dd>

**isMention:** `*bool` — Whether to send this post as a mention notification to all users in the experience who have mentions enabled.
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `*string` — The unique identifier of the parent post to comment on. Omit this field to create a top-level post.
    
</dd>
</dl>

<dl>
<dd>

**paywallAmount:** `*float64` — The price to unlock this post in the specified paywall currency. For example, 5.00 for $5.00. When set, users must purchase access to view the post content.
    
</dd>
</dl>

<dl>
<dd>

**paywallCurrency:** `*whopsdk.Currencies` — The currency for the paywall price on this post. When set along with paywall_amount, users must purchase access to view the post content.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — Whether this post should be pinned to the top of the forum.
    
</dd>
</dl>

<dl>
<dd>

**poll:** `*whopsdk.CreateForumPostsRequestPoll` — A poll to attach to this post, allowing members to vote on options.
    
</dd>
</dl>

<dl>
<dd>

**richContent:** `*string` — The rich content of the post in Tiptap JSON format. When provided, takes priority over the markdown content field for rendering.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The title of the post, displayed prominently at the top. Required for paywalled posts as it remains visible to non-purchasers.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.ForumPostVisibilityTypes` — Controls who can see this forum post, such as members only or public.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ForumPosts.Retrieve(ID) -> *whopsdk.ForumPost</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing forum post.

Required permissions:
 - `forum:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveForumPostsRequest{
    ID: "id",
}
client.ForumPosts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the forum post to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ForumPosts.Update(ID, request) -> *whopsdk.ForumPost</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Edit the content, attachments, pinned status, or visibility of an existing forum post or comment.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateForumPostsRequest{
    ID: "id",
}
client.ForumPosts.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the forum post to update.
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.UpdateForumPostsRequestAttachmentsItem` — A replacement list of file attachments for this post, such as images or videos.
    
</dd>
</dl>

<dl>
<dd>

**content:** `*string` — The updated body of the post in Markdown format. For example, 'Check out this **update**'. Hidden if the post is paywalled and the viewer has not purchased access.
    
</dd>
</dl>

<dl>
<dd>

**isPinned:** `*bool` — Whether this post should be pinned to the top of the forum. Only top-level posts can be pinned, not comments.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The updated title of the post, displayed prominently at the top. Required for paywalled posts as it remains visible to non-purchasers.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*whopsdk.ForumPostVisibilityTypes` — Controls who can see this forum post, such as members only or public.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Forums
<details><summary><code>client.Forums.List() -> *whopsdk.ListForumsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of forums for an account, with optional filtering by product.

Required permissions:
 - `forum:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListForumsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    ProductID: whopsdk.String(
        "prod_xxxxxxxxxxxxx",
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.Forums.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — The unique identifier of a product to filter by. When set, only forums connected to this product are returned.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list forums for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forums.Retrieve(ID) -> *whopsdk.Forum</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing forum.

Required permissions:
 - `forum:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveForumsRequest{
    ID: "id",
}
client.Forums.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the forum or experience to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forums.Update(ID, request) -> *whopsdk.Forum</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update moderation and notification settings for a forum, such as who can post, who can comment, and email notification preferences.

Required permissions:
 - `forum:moderate`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateForumsRequest{
    ID: "id",
}
client.Forums.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the forum to update. Accepts either an experience ID (e.g. 'exp_xxxxx') or a forum ID.
    
</dd>
</dl>

<dl>
<dd>

**bannedWords:** `[]string` — A list of words that are automatically blocked from posts in this forum. For example, ['spam', 'scam'].
    
</dd>
</dl>

<dl>
<dd>

**bannerImage:** `*whopsdk.UpdateForumsRequestBannerImage` — The banner image displayed at the top of the forum page. Pass null to remove the existing banner.
    
</dd>
</dl>

<dl>
<dd>

**emailNotificationPreference:** `*whopsdk.ForumEmailNotificationPreferences` — Controls how email notifications are sent to members when new posts are created in this forum.
    
</dd>
</dl>

<dl>
<dd>

**whoCanComment:** `*whopsdk.ForumWhoCanCommentTypes` — Controls which roles are allowed to comment on posts in this forum.
    
</dd>
</dl>

<dl>
<dd>

**whoCanPost:** `*whopsdk.ForumWhoCanPostTypes` — Controls which roles are allowed to create new posts in this forum.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## IdentityProfiles
<details><summary><code>client.IdentityProfiles.ListIdentityProfile() -> *whopsdk.ListIdentityProfileResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the identity profiles currently linked to an account, or to every account you can read when `account_id` is omitted.

Required permissions:
 - `identity:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListIdentityProfileRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.IdentityProfiles.ListIdentityProfile(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**profileType:** `*whopsdk.IdentityProfileKinds` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.IdentityProfileStatuses` 
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account to list identity profiles for, prefixed `biz_`. Omit to list profiles across every account you can read, including child accounts under a parent and, with a user credential, your own user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.IdentityProfiles.RetrieveIdentityProfile(ID) -> *whopsdk.IdentityProfile</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing identity profile.

Required permissions:
 - `identity:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveIdentityProfileRequest{
    ID: "idpf_xxxxxxxxxxxxx",
}
client.IdentityProfiles.RetrieveIdentityProfile(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the identity profile (idpf_xxx).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.IdentityProfiles.UnlinkIdentityProfile(ID) -> *whopsdk.IdentityProfile</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unlinks an identity profile from the account or user that owns `ledger_account_id`. Requires `identity:write` on that account or user.

Required permissions:
 - `identity:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnlinkIdentityProfileRequest{
    ID: "idpf_xxxxxxxxxxxxx",
    LedgerAccountID: "ldgr_xxxxxxxxxxxxx",
}
client.IdentityProfiles.UnlinkIdentityProfile(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the IdentityProfile to unlink.
    
</dd>
</dl>

<dl>
<dd>

**ledgerAccountID:** `string` — The ID of the LedgerAccount to unlink the identity profile from.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.IdentityProfiles.ListVerificationsIdentityProfile(ID) -> *whopsdk.ListVerificationsIdentityProfileResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a list of verifications attached to an identity profile, ordered by most recent first.

Required permissions:
 - `identity:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListVerificationsIdentityProfileRequest{
    ID: "idpf_xxxxxxxxxxxxx",
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
}
client.IdentityProfiles.ListVerificationsIdentityProfile(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the identity profile (idpf_xxx).
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Imports
<details><summary><code>client.Imports.List() -> *whopsdk.ListImportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the account's imports, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListImportsRequest{
    AccountID: "account_id",
}
client.Imports.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListImportsRequestOrder` 
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListImportsRequestDirection` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Imports.Create(request) -> *whopsdk.Import</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an import and reads the source for a preview. Poll the import until `status` is `ready`, then confirm it. Imports never email or charge customers: quotes and invoices arrive as unsent drafts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateImportsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Source: whopsdk.CreateImportsRequestSourceJobber,
}
client.Imports.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account to import into, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**fileIDs:** `[]string` — The uploaded export files: the IDs of files uploaded through the files API. Required for file sources (`jobber`, `housecall_pro`, `servicetitan`, `csv_customers`).
    
</dd>
</dl>

<dl>
<dd>

**productsVisible:** `*bool` — Whether imported products are visible on the storefront.
    
</dd>
</dl>

<dl>
<dd>

**source:** `whopsdk.CreateImportsRequestSource` — Where to import from. File sources (`jobber`, `housecall_pro`, `servicetitan`, `csv_customers`) take `file_ids`, and store sources like `shopify` take `url`.
    
</dd>
</dl>

<dl>
<dd>

**types:** `[]whopsdk.CreateImportsRequestTypesItem` — Which data types to preview. Defaults to all the source has.
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — The store or creator page address. Required for store sources (every source except the file sources).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Imports.Retrieve(ID) -> *whopsdk.Import</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns an import: its preview counts, its progress per data type and the first 100 records that failed. Poll it while `status` is `previewing` or `running`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveImportsRequest{
    ID: "id",
}
client.Imports.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Import ID, prefixed `imp_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Imports.Confirm(ID, request) -> *whopsdk.Import</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts writing a `ready` import. Only one import per source runs at a time for an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ConfirmImportsRequest{
    ID: "id",
}
client.Imports.Confirm(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Import ID, prefixed `imp_`.
    
</dd>
</dl>

<dl>
<dd>

**productsVisible:** `*bool` — Whether imported products are visible on the storefront. Defaults to the value set when the import was created.
    
</dd>
</dl>

<dl>
<dd>

**types:** `[]whopsdk.ConfirmImportsRequestTypesItem` — Which of the import's data types to write. Defaults to all of them.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Invoices
<details><summary><code>client.Invoices.List() -> *whopsdk.ListInvoicesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists receipt-backed invoices for accounts the caller can read. Legacy invoices are excluded.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListInvoicesRequest{}
client.Invoices.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListInvoicesRequestStatus` 
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*whopsdk.ListInvoicesRequestStatusesItem` — Only invoices in any of these statuses. Repeat the parameter to pass several. Combined with `status` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**overdue:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**scheduled:** `*bool` — Set to `true` for drafts with a scheduled send, which are the invoices with a `scheduled_send_at`. Set to `false` for every other invoice. Only a `draft` can be scheduled. An `open` invoice is not scheduled, even with a `scheduled_charge_at`. A draft that sends on its due date (`sends_on_due_date`) is not scheduled. Omit to include both.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Only invoices that bill this variant, prefixed `plan_`. An invoice matches when the variant is any of its items.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Text to find invoices by. It matches the invoice number, the invoice ID, and the customer's name, username, or email address. A number matches with or without its prefix and leading zeros. A name matches on any part. An email address matches from its start. The match ignores letter case. `%` and `_` match literally. Combined with the other filters. Name matches need `member:basic:read`. Email matches need `member:email:read`.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListInvoicesRequestOrder` — Field to sort by. Sorting by `due_at` or `scheduled_send_at` puts invoices without that date last in both directions.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListInvoicesRequestDirection` 
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Create(request) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a draft invoice backed by a receipt, with saved items, quantities, prices, and recipients. Issue the draft to resolve final tax and open the invoice. The pay_ ID stays the same when paid. Needs `invoice:create` or `payment:charge`; a `payment_method_id` needs `payment:charge`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateInvoicesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Items: []*whopsdk.CreateInvoicesRequestItemsItem{
        &whopsdk.CreateInvoicesRequestItemsItem{},
    },
}
client.Invoices.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The issuing account.
    
</dd>
</dl>

<dl>
<dd>

**billingAddress:** `*whopsdk.CreateInvoicesRequestBillingAddress` — Create a billing address linked to this member.
    
</dd>
</dl>

<dl>
<dd>

**buyerFeePercentage:** `*float64` — The buyer's adjustable fee in percentage points, with at most two decimal places: `0` for none, or between 5 and 100. The account keeps it, and Whop waives its take rate on the invoice.
    
</dd>
</dl>

<dl>
<dd>

**chargeAtSubscriptionStart:** `*bool` — When true, the customer pays only each item's initial fee now, and their payment method is first charged the renewal price at `subscription_starts_at`. The membership is `scheduled` and has no access until then. Needs `subscription_starts_at`, items that all renew, no split pay, and renewals that charge the payment method. With nothing due now, it also needs `payment_method_id`. Defaults to `false`. Can be updated on drafts.
    
</dd>
</dl>

<dl>
<dd>

**customerName:** `*string` — The contact name when creating an email-only member.
    
</dd>
</dl>

<dl>
<dd>

**dueAt:** `*time.Time` — When payment is due, as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**emailAddress:** `*string` — Resolve or create the member for this email, creating a Whop user when none exists. Mutually exclusive with member_id.
    
</dd>
</dl>

<dl>
<dd>

**items:** `[]*whopsdk.CreateInvoicesRequestItemsItem` — The variants being invoiced, all in the same currency. Each variant may appear once. Use quantity for multiple units. A recurring variant must belong to a product. Its first invoice charges `initial_price` plus `renewal_price`. Later invoices charge only `renewal_price`. When the variant has `trial_period_days`, the first invoice charges only `initial_price`. Paying it starts the trial, and the first renewal is billed when the trial ends. A customer who already had a subscription to the variant gets no trial, so paying starts a paid billing period immediately. Renewal invoices never start a trial. When the trial leaves nothing due, issuing or sending needs a `payment_method_id` or the `send_invoice` collection method. The subscription uses the `collection_method` the invoice was sent or issued with. A finite payment count includes the first paid invoice. With several items, every item that has a product must be a regular product, and all items need compatible payment, tax, access, and trial settings.
    
</dd>
</dl>

<dl>
<dd>

**mailingAddressID:** `*string` — An address associated with the member. Mutually exclusive with billing_address.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The billed customer, a member of the account, prefixed `mber_`. It can't change once the draft is created. Changing email recipients does not change this buyer.
    
</dd>
</dl>

<dl>
<dd>

**memo:** `*string` — A note to the customer, shown on the invoice email, PDF, and checkout page with its line breaks kept. Trimmed; `null` or blank clears it. Can be updated on draft, open, or uncollectible invoices.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Up to 50 caller-owned string key/value pairs. The `invoice_memo` key is reserved and ignored; set `memo` instead.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.CreateInvoicesRequestPaymentMethodConfiguration` — The payment methods the customer can choose from when paying through the invoice's checkout link, in the shape a variant or checkout configuration takes. It takes precedence over the invoice's variants and the account, and changes neither. Send both lists. `null` uses its variants' payment methods. Can be updated on drafts.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — A saved payment method belonging to the member, prefixed `payt_`. Sending or issuing the invoice charges this method at the `charge_at` passed to that call, otherwise on `due_at`, or right away when there is no `due_at` or it has passed. Sending also emails the invoice now when the charge is later; issuing does not. Setting it needs `payment:charge`.
    
</dd>
</dl>

<dl>
<dd>

**recipientEmails:** `[]string` — Email addresses saved for invoice delivery, independent of the billed customer. Saving them sends no email. Defaults to the customer email when omitted on create. Can be updated on draft, open, or uncollectible invoices.
    
</dd>
</dl>

<dl>
<dd>

**subscriptionStartsAt:** `*time.Time` — When the first billing period of the invoice's recurring items starts, as an ISO 8601 timestamp in the future. Renewals count from this moment. `null` starts the period when the invoice is paid. Needs a recurring item. Can be updated on drafts. A start date replaces a variant's free trial, and the invoice bills the full price. With `charge_at_subscription_start`, the subscription, its first renewal charge and its access begin at this moment instead.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — The IANA time zone for the dates on the invoice's email and PDF. Set it so the due date reads as the day you picked. When omitted, a new invoice uses the time zone Whop has for the user creating it, else UTC. Can be updated on drafts.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Retrieve(ID) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a receipt-backed invoice by its pay_ ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveInvoicesRequest{
    ID: "id",
}
client.Invoices.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Delete(ID) -> *whopsdk.DeleteInvoicesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a draft or void invoice. A deleted invoice no longer appears in invoice or payment lists, and its ID returns a `404`. Deleting can't be undone. `invoice:create` can delete only a draft that has no `payment_method_id` and was never sent as a quote. Void an open invoice before you delete it. A draft with a scheduled send or charge must be unscheduled first. A draft renewal invoice can't be deleted, and neither can a void invoice that collected money or still awaits a bank wire. The invoice's `deletable` field is `true` when this call can delete it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteInvoicesRequest{
    ID: "id",
}
client.Invoices.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Update(ID, request) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates draft invoice items and billing fields. Updates of only `recipient_emails` and `memo` are also allowed on unpaid invoices. The customer is set when the draft is created and can't change. To bill someone else, first void the draft. Then create a new invoice. Edit customer contact details through the member API. A draft with no saved payment method and no scheduled send needs `invoice:update`, `invoice:create`, or `payment:charge`; every other update, and setting `payment_method_id`, needs `payment:charge`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateInvoicesRequest{
    ID: "id",
}
client.Invoices.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**billingAddress:** `*whopsdk.UpdateInvoicesRequestBillingAddress` — Create a billing address linked to this member.
    
</dd>
</dl>

<dl>
<dd>

**buyerFeePercentage:** `*float64` — The buyer's adjustable fee in percentage points, with at most two decimal places: `0` for none, or between 5 and 100. The account keeps it, and Whop waives its take rate on the invoice.
    
</dd>
</dl>

<dl>
<dd>

**chargeAtSubscriptionStart:** `*bool` — When true, the customer pays only each item's initial fee now, and their payment method is first charged the renewal price at `subscription_starts_at`. The membership is `scheduled` and has no access until then. Needs `subscription_starts_at`, items that all renew, no split pay, and renewals that charge the payment method. With nothing due now, it also needs `payment_method_id`. Defaults to `false`. Can be updated on drafts.
    
</dd>
</dl>

<dl>
<dd>

**dueAt:** `*time.Time` — When payment is due, as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**items:** `[]*whopsdk.UpdateInvoicesRequestItemsItem` — The variants being invoiced, all in the same currency. Each variant may appear once. Use quantity for multiple units. A recurring variant must belong to a product. Its first invoice charges `initial_price` plus `renewal_price`. Later invoices charge only `renewal_price`. When the variant has `trial_period_days`, the first invoice charges only `initial_price`. Paying it starts the trial, and the first renewal is billed when the trial ends. A customer who already had a subscription to the variant gets no trial, so paying starts a paid billing period immediately. Renewal invoices never start a trial. When the trial leaves nothing due, issuing or sending needs a `payment_method_id` or the `send_invoice` collection method. The subscription uses the `collection_method` the invoice was sent or issued with. A finite payment count includes the first paid invoice. With several items, every item that has a product must be a regular product, and all items need compatible payment, tax, access, and trial settings.
    
</dd>
</dl>

<dl>
<dd>

**mailingAddressID:** `*string` — An address associated with the member. Mutually exclusive with billing_address.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The billed customer, a member of the account, prefixed `mber_`. The customer is set when the draft is created and can't change, so pass the draft's current customer or omit this field. A draft saved without a customer can take one here. Changing email recipients does not change this buyer.
    
</dd>
</dl>

<dl>
<dd>

**memo:** `*string` — A note to the customer, shown on the invoice email, PDF, and checkout page with its line breaks kept. Trimmed; `null` or blank clears it. Can be updated on draft, open, or uncollectible invoices.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Up to 50 caller-owned string key/value pairs. The `invoice_memo` key is reserved and ignored; set `memo` instead.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.UpdateInvoicesRequestPaymentMethodConfiguration` — The payment methods the customer can choose from when paying through the invoice's checkout link, in the shape a variant or checkout configuration takes. It takes precedence over the invoice's variants and the account, and changes neither. Send both lists. `null` uses its variants' payment methods. Can be updated on drafts.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — A saved payment method belonging to the member, prefixed `payt_`. Sending or issuing the invoice charges this method at the `charge_at` passed to that call, otherwise on `due_at`, or right away when there is no `due_at` or it has passed. Sending also emails the invoice now when the charge is later; issuing does not. Setting it needs `payment:charge`.
    
</dd>
</dl>

<dl>
<dd>

**recipientEmails:** `[]string` — Email addresses saved for invoice delivery, independent of the billed customer. Saving them sends no email. Defaults to the customer email when omitted on create. Can be updated on draft, open, or uncollectible invoices.
    
</dd>
</dl>

<dl>
<dd>

**subscriptionStartsAt:** `*time.Time` — When the first billing period of the invoice's recurring items starts, as an ISO 8601 timestamp in the future. Renewals count from this moment. `null` starts the period when the invoice is paid. Needs a recurring item. Can be updated on drafts. A start date replaces a variant's free trial, and the invoice bills the full price. With `charge_at_subscription_start`, the subscription, its first renewal charge and its access begin at this moment instead.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — The IANA time zone for the dates on the invoice's email and PDF. Set it so the due date reads as the day you picked. When omitted, a new invoice uses the time zone Whop has for the user creating it, else UTC. Can be updated on drafts.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Charge(ID, request) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Charges an open invoice now to one of its customer's saved payment methods, canceling any charge scheduled for later. The charge completes asynchronously: the invoice becomes `paid`, or, if declined, stays `open` and its recipients are emailed the `checkout_link`. Refused for drafts and while another payment is in progress.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ChargeInvoicesRequest{
    ID: "id",
}
client.Invoices.Charge(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — The saved payment method to charge, prefixed `payt_`. It must belong to the invoice's customer and be chargeable without the customer present. Omit it to charge the invoice's own `payment_method_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.GeneratePdf(ID, request) -> *whopsdk.InvoicePdf</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates the invoice as a PDF and returns a short-lived link to download it. A draft shows its estimated totals. The buyer's name and email need `member:basic:read` and `member:email:read`, and the Pay now link on an open invoice needs `payment:charge`, or `invoice:create` or `invoice:update` when it has no `payment_method_id`. Each call generates a new file and link, so this endpoint does not replay `Idempotency-Key` responses.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.GeneratePdfInvoicesRequest{
    ID: "id",
}
client.Invoices.GeneratePdf(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**includeDescriptions:** `*bool` — Whether to print each line item's `description` under it. Defaults to `true`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Issue(ID, request) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resolves final tax and opens a draft invoice without emailing it. An invoice with a `payment_method_id` is charged to it off-session, as `POST /payments` charges a saved payment method: at `charge_at` if given, otherwise on `due_at` while it is still ahead, otherwise right away (see `scheduled_charge_at`). With a future `due_at` and no `charge_at`, the customer is charged on the due date without being emailed first. Issuing an open invoice again retains its totals and charges nothing.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.IssueInvoicesRequest{
    ID: "id",
}
client.Invoices.Issue(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**chargeAt:** `*time.Time` — When to charge the draft's `payment_method_id`, as an ISO 8601 timestamp in the future. Only for a draft with a `payment_method_id` and a total above zero. Omit to charge on `due_at` if it is still ahead, or right away otherwise.
    
</dd>
</dl>

<dl>
<dd>

**collectionMethod:** `*whopsdk.IssueInvoicesRequestCollectionMethod` — How the subscription this invoice starts collects each renewal. `charge_automatically` charges the payment method that paid the invoice each period: the draft's `payment_method_id`, or the one the customer pays the invoice link with. `send_invoice` issues a numbered invoice each period, due on the renewal date and emailed with its payment link to the latest invoice's `recipient_emails`, so it needs at least one recipient and isn't available for invoices billed to a business. Defaults to `charge_automatically`. Only for a draft with a recurring item. A scheduled send applies it when it fires (see `scheduled_collection_method`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.MarkUncollectible(ID) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Marks an open invoice as uncollectible. Its checkout link stops working.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MarkUncollectibleInvoicesRequest{
    ID: "id",
}
client.Invoices.MarkUncollectible(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Send(ID, request) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Issues a draft and emails it to its recipients, with reminders after the due date. A draft with no `payment_method_id` needs `invoice:update`, `invoice:create`, or `payment:charge`, and is never charged. A draft with a `payment_method_id` needs `payment:charge`: with a `charge_at`, or when its `due_at` is still ahead, it is emailed now and charged to that method at that time (see `scheduled_charge_at`); otherwise it is charged right away instead of emailed. Voiding the invoice, marking it uncollectible, or paying it first cancels the scheduled charge, and its recipients get the payment link if a charge fails. Sending an open invoice needs `payment:charge` and emails it again, up to three emails a day including the first send. With `send_at`, the draft is sent at that time instead, and cannot be edited, except its recipients, until it is sent or unscheduled. Each email, reminders included, is sent separately to the customer email shown on the invoice and to each address in `recipient_emails`, so recipients never see each other's addresses. With `send_as` set to `quote`, the draft is emailed as a quote with a link to view it, and it stays a draft. It can still be edited, it cannot be paid, and nothing is charged. A draft sent as a quote is not issued automatically on its `due_at`. The link stops working when the invoice is paid, void, or deleted. Send the quote again after an edit. A draft can be sent as a quote up to five times a day. A quote cannot use `send_at`, `charge_at`, or `collection_method`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SendInvoicesRequest{
    ID: "id",
}
client.Invoices.Send(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**chargeAt:** `*time.Time` — When to charge the draft's `payment_method_id`, as an ISO 8601 timestamp in the future and no earlier than `send_at`. Only for a draft with a `payment_method_id` and a total above zero. Omit to charge on `due_at` if it is still ahead when the draft is sent, or right away otherwise. A scheduled send that runs after `charge_at` charges right away.
    
</dd>
</dl>

<dl>
<dd>

**collectionMethod:** `*whopsdk.SendInvoicesRequestCollectionMethod` — How the subscription this invoice starts collects each renewal. `charge_automatically` charges the payment method that paid the invoice each period: the draft's `payment_method_id`, or the one the customer pays the invoice link with. `send_invoice` issues a numbered invoice each period, due on the renewal date and emailed with its payment link to the latest invoice's `recipient_emails`, so it needs at least one recipient and isn't available for invoices billed to a business. Defaults to `charge_automatically`. Only for a draft with a recurring item. A scheduled send applies it when it fires (see `scheduled_collection_method`).
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` — A note to the customer in the quote email. It is not stored. Only with `send_as` set to `quote`. Defaults to "Please review and accept this quote" when it is blank or left out.
    
</dd>
</dl>

<dl>
<dd>

**quote:** `*whopsdk.SendInvoicesRequestQuote` — The quote's deposit. Only with `send_as` set to `quote`. Left out or `null`, a quote sent again keeps its deposit.
    
</dd>
</dl>

<dl>
<dd>

**sendAs:** `*whopsdk.SendInvoicesRequestSendAs` — How to send the draft. `invoice` issues it and emails it to be paid. `quote` emails it as a quote and keeps it a draft. Defaults to `invoice`.
    
</dd>
</dl>

<dl>
<dd>

**sendAt:** `*time.Time` — When to send the draft, as an ISO 8601 timestamp in the future. Omit to send now.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Unschedule(ID) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a draft's scheduled send, so it can be edited again. An invoice with no scheduled send is returned unchanged. A draft with no `payment_method_id` needs `invoice:update`, `invoice:create`, or `payment:charge`; any other invoice needs `payment:charge`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnscheduleInvoicesRequest{
    ID: "id",
}
client.Invoices.Unschedule(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Invoices.Void(ID) -> *whopsdk.Invoice</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Voids a draft or unpaid invoice.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.VoidInvoicesRequest{
    ID: "id",
}
client.Invoices.Void(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## LedgerAccounts
<details><summary><code>client.LedgerAccounts.Retrieve(ID) -> *whopsdk.LedgerAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing ledger account.

Required permissions:
 - `company:balance:read`
 - `payout:account:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveLedgerAccountsRequest{
    ID: "ldgr_xxxxxxxxxxxxx",
}
client.LedgerAccounts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The identifier to look up the ledger account. Accepts a user ID ('user_xxx'), company ID ('biz_xxx'), or ledger account ID ('ldgr_xxx').
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Livestreams
<details><summary><code>client.Livestreams.List() -> *whopsdk.ListLivestreamsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the livestreams in an experience, live and ended, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListLivestreamsRequest{
    ExperienceID: "experience_id",
}
client.Livestreams.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**experienceID:** `string` — ID of a livestreams experience, prefixed `exp_`.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — When `true`, only pinned livestreams, newest `pinned_at` first. When `false`, only livestreams that are not pinned.
    
</dd>
</dl>

<dl>
<dd>

**recorded:** `*bool` — When `true`, only ended livestreams that were recorded, including recordings still processing. `false` or omitted lists every livestream.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.Retrieve(ID) -> *whopsdk.Livestream</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a livestream by ID. Callers with the `livestream:moderate` permission also get its `recap`: the top moments AI picked from chat, and chat activity.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveLivestreamsRequest{
    ID: "id",
}
client.Livestreams.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.AddCoHost(ID, request) -> *whopsdk.Livestream</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Makes someone in a live livestream a co-host until it ends. Co-hosts can change chat settings, manage the stage, and moderate chat, but can't end the livestream.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AddCoHostLivestreamsRequest{
    ID: "id",
    UserID: "user_xxxxxxxxxxxxxx",
}
client.Livestreams.AddCoHost(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — User ID, prefixed `user_`. The user needs access to the livestream.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.Pin(ID, request) -> *whopsdk.Livestream</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pins an ended livestream's recording so everyone in the experience sees it featured, up to 3 per experience. Without `position`, a new pin goes first and an existing pin keeps its place. With `position`, the pin moves there and every pinned livestream in that experience gets a new `pinned_at` in the new order.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PinLivestreamsRequest{
    ID: "id",
}
client.Livestreams.Pin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — ID of the livestream's experience, prefixed `exp_`. When given with `position`, it must match the livestream's experience.
    
</dd>
</dl>

<dl>
<dd>

**position:** `*int` — Zero-based index in the experience's pinned livestreams after the change. Omit it to put a new pin first or keep an existing pin in place.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.RemoveCoHost(ID, request) -> *whopsdk.Livestream</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes a co-host from a live livestream.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RemoveCoHostLivestreamsRequest{
    ID: "id",
    UserID: "user_xxxxxxxxxxxxxx",
}
client.Livestreams.RemoveCoHost(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — User ID, prefixed `user_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.Unpin(ID) -> *whopsdk.Livestream</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unpins a livestream's recording so it is no longer featured in the experience.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpinLivestreamsRequest{
    ID: "id",
}
client.Livestreams.Unpin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Livestreams.RetrieveViewership(ID) -> *whopsdk.LivestreamViewership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a livestream's viewership: peak, average, and unique viewers, total watch time, viewers for each minute, and how many members joined the account during it. Counts update while the livestream is live and settle about five minutes after it ends.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveViewershipLivestreamsRequest{
    ID: "id",
}
client.Livestreams.RetrieveViewership(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Livestream ID, prefixed `lfeed_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Media
<details><summary><code>client.Media.Generate(request) -> *whopsdk.MediaAsset</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts an AI media generation job billed from the account's balance. Generation is asynchronous — poll `GET /media/{id}` until the asset is `ready`, then use `file.id` anywhere attachments are accepted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.GenerateMediaRequest{
    Type: whopsdk.GenerateMediaRequestTypeVideo,
}
client.Media.Generate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Defaults to the account the API key belongs to.
    
</dd>
</dl>

<dl>
<dd>

**adVideo:** `*whopsdk.GenerateMediaRequestAdVideo` — Makes a video ad: Whop writes the prompt, picks product photos, and adds a voiceover with captions. The video is 15 seconds at `720p` in 9:16. Video only. Can't be combined with `prompt`, `reference_media`, `duration_seconds` or `resolution`.
    
</dd>
</dl>

<dl>
<dd>

**durationSeconds:** `*int` — Video length in seconds. Video only; defaults to 5.
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `*string` — What to generate. Up to 2,000 characters. Required unless `ad_video` is set.
    
</dd>
</dl>

<dl>
<dd>

**referenceMedia:** `[]string` — Optional reference file IDs (`file_` prefixed), up to 4. Images guide the output: for video, a single image seeds the opening frame; multiple images guide subject and style instead. Include one video to remake it: its motion and scene are kept and the images are swapped in. Video only; needs an image and can't be combined with `duration_seconds`. The output matches the video's length, up to 30 seconds, and is billed on it.
    
</dd>
</dl>

<dl>
<dd>

**resolution:** `*whopsdk.GenerateMediaRequestResolution` — Video resolution. Video only; defaults to `1080p`. `1080p` is not supported by Seedance 2.0 Fast or Mini; `4k` is only supported by Seedance 2.0.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `whopsdk.GenerateMediaRequestType` — The kind of media to generate.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Media.Retrieve(ID) -> *whopsdk.MediaAsset</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a media asset by ID. Poll this while the asset is `processing`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveMediaRequest{
    ID: "id",
}
client.Media.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Media asset ID, prefixed `media_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Members
<details><summary><code>client.Members.List() -> *whopsdk.ListMembersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the members of an account. A member is one buyer's relationship with the account, regardless of how many memberships they hold.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListMembersRequest{
    UserIDs: []*string{
        whopsdk.String(
            "user_xxxxxxxxxxxxxx",
        ),
    },
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
    VariantIDs: []*string{
        whopsdk.String(
            "plan_xxxxxxxxxxxxx",
        ),
    },
    PromoCodeIDs: []*string{
        whopsdk.String(
            "promo_xxxxxxxxxxxx",
        ),
    },
    AffiliateID: whopsdk.String(
        "aff_xxxxxxxxxxxxxx",
    ),
    BuyerAccountIDs: []*string{
        whopsdk.String(
            "biz_xxxxxxxxxxxxxx",
        ),
    },
}
client.Members.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to list members for (`biz_` tag). Defaults to the account the credential acts as.
    
</dd>
</dl>

<dl>
<dd>

**accessLevel:** `*whopsdk.ListMembersRequestAccessLevel` — Filter by what the member can reach on the account.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListMembersRequestStatus` — Filter by whether the member is still part of the account.
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `*string` — Only return members whose users match these `user_` identifiers.
    
</dd>
</dl>

<dl>
<dd>

**mostRecentActions:** `*whopsdk.ListMembersRequestMostRecentActionsItem` — Only return members whose `most_recent_action` is one of these values.
    
</dd>
</dl>

<dl>
<dd>

**membershipStatus:** `*whopsdk.ListMembersRequestMembershipStatus` — `active` returns members holding at least one membership that currently grants access; `inactive` returns members holding at least one membership that does not. Combined with `product_ids`, `variant_ids`, or `promo_code_ids`, one membership must match all of them.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only return members holding a membership to one of these products, prefixed `prod_`. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `*string` — Only return members holding a membership on one of these variants, prefixed `plan_`. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**promoCodeIDs:** `*string` — Only return members holding a membership bought with one of these promo codes, prefixed `promo_`. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**affiliateID:** `*string` — Only return members this affiliate referred, prefixed `aff_`. Requires `affiliate:basic:read` and sorts by `created_at` only. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**buyerAccountIDs:** `*string` — Only return members bought by these accounts, prefixed `biz_`. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*string` — JSON-encoded object of key and value pairs. Only returns members whose own metadata holds every pair with exactly that value, for example `{"utm_source":"twitter"}`. Takes up to 5 keys. Only the account's newest 50,000 members are searched, and a search that takes over 5 seconds returns a 400. Stored numbers and true or false values match their text. Nested query keys such as `metadata[utm_source]=twitter` also work.
    
</dd>
</dl>

<dl>
<dd>

**supportStatus:** `*whopsdk.ListMembersRequestSupportStatus` — Only return customers whose support chat with the account is in this state. `needs_reply` means the customer wrote last and the chat is unresolved. `responded` means the team wrote last and the chat is unresolved. `resolved` means the chat was resolved. Combines with the other filters. Requires `support_chat:read`.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search members by name or username. An exact email address also matches when the credential holds the member:email:read scope.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only members who joined after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only members who joined before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListMembersRequestOrder` — Sort field. `most_recent_action_at` and `last_activity_at` place members without one first when ascending and last when descending. `needs_reply` lists customers awaiting a support reply first, ordered by their latest qualifying message. Other members follow in last-activity order. Direction applies within each group. Requires `support_chat:read`.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListMembersRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Create(request) -> *whopsdk.Member</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a person to an account as a member. If the person is already a member of the account, that member is returned unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateMembersRequest{
    Email: "dana@shinetime.example",
}
client.Members.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to add the member to (`biz_` tag). Defaults to the account the credential acts as.
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` — The email address of the person to add. If no Whop user has it, one is created.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of the person to add. Ignored when a user on Whop already exists for this email address.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Retrieve(ID) -> *whopsdk.Member</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a member by ID. Accessible to the account and to the member's own user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveMembersRequest{
    ID: "id",
}
client.Members.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Member ID (`mber_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Update(ID, request) -> *whopsdk.Member</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a member.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateMembersRequest{
    ID: "id",
}
client.Members.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Member ID (`mber_` tag).
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*whopsdk.UpdateMembersRequestMetadataValue` — Your own key-value data on this member. Up to 50 keys of at most 100 characters. Values are strings of at most 500 characters, numbers, `true`, `false`, or `null`. At most 200 KB. Replaces existing metadata, and `null` clears it. Requires `member:manage`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name invoices show for this member, in place of the user's own. `null` clears it. Requires `member:manage`.
    
</dd>
</dl>

<dl>
<dd>

**unsubscribeStatus:** `*whopsdk.UpdateMembersRequestUnsubscribeStatus` — `unsubscribed` to opt out of the account's marketing, `null` to opt back in. Only the member can set it, with `user:notifications:update`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Unsubscribe(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unsubscribes a member from the account's marketing communications with the token from their unsubscribe link. Inboxes post here directly for one-click unsubscribe (RFC 8058).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnsubscribeMembersRequest{
    ID: "id",
    Token: "token",
}
client.Members.Unsubscribe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The member to unsubscribe, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**token:** `string` — The token from the member's unsubscribe link.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Memberships
<details><summary><code>client.Memberships.List() -> *whopsdk.ListMembershipsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists every membership the caller can read: an account API key its account's; a user credential their own plus those of every account they manage. `account_id` and `user_id` only narrow that list — values outside the caller's reach return fewer results, not an error.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListMembershipsRequest{
    ExternalAccount: whopsdk.String(
        "discord_123456789012345678",
    ),
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
    VariantIDs: []*string{
        whopsdk.String(
            "plan_xxxxxxxxxxxxx",
        ),
    },
    PromoCodeIDs: []*string{
        whopsdk.String(
            "promo_xxxxxxxxxxxxxx",
        ),
    },
}
client.Memberships.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Narrow to one account (`biz_` tag). With read access to the account this lists all of its memberships; without, only the caller's own memberships in it.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Narrow to one user's memberships (`user_` tag, or `me` for the caller). A user outside the caller's visible set returns an empty list.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — Narrow to one member's memberships (`mber_` tag), including memberships bought by another business. A member outside the caller's visible set returns an empty list.
    
</dd>
</dl>

<dl>
<dd>

**externalAccount:** `*string` — Narrow to memberships linked to one Discord or Telegram account, given as the platform's user ID prefixed with `discord_` or `telegram_`. Discord matches include memberships imported with that Discord ID. Any other format is a 400.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListMembershipsRequestStatus` — Filter by billing state. `trialing`, `active`, `scheduled`, `past_due`, `completed`, `canceled`, and `expired` match the membership's `status`. `active`, `trialing`, and `past_due` exclude memberships set to cancel at period end. The other values are derived buckets that never appear as a `status`. `canceling` matches memberships set to cancel at period end. `paused` matches memberships with payment collection paused. `expiring` matches one-time purchases that have not yet expired. `one_time` matches one-time purchases that never expire. `unclaimed` matches memberships with no buyer user, including memberships bought by another business. `banned` matches memberships whose buyer is banned from the account.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*whopsdk.ListMembershipsRequestStatusesItem` — Filter to memberships matching any of these billing states, with the same meanings as `status`. Repeat the parameter to pass several. Combined with `status` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — Filter to memberships of this product (`prod_` tag).
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Filter to memberships of any of these products, each prefixed `prod_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Filter to memberships of this variant (`plan_` tag).
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `*string` — Filter to memberships of any of these variants, each prefixed `plan_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**promoCodeIDs:** `*string` — Filter to memberships discounted by any of these promo codes, each prefixed `promo_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only memberships created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only memberships created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListMembershipsRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListMembershipsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Invite(request) -> *whopsdk.InviteMembershipsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Emails one recipient an invitation to a free variant's membership. The invitation is bound to that recipient; after signing in, accepting it immediately grants the membership without checkout. This Experimental endpoint is available only to accounts enabled for membership invitations.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.InviteMembershipsRequest{
    VariantID: "plan_xxxxxxxxxxxxxx",
}
client.Memberships.Invite(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**email:** `*string` — Recipient email address. Pass exactly one of `user_id` or `email`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Recipient user ID, prefixed `user_`. Pass exactly one of `user_id` or `email`.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `string` — Free variant whose membership the recipient is invited to, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Retrieve(ID) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a membership by ID or license key. Accessible to the account and to the membership's own user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveMembershipsRequest{
    ID: "id",
}
client.Memberships.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag), or a software license key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Update(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a membership's metadata, scheduled variant change, scheduled cancellation, payment method, renewal cadence, next renewal date, or renewal price.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateMembershipsRequest{
    ID: "id",
    BillingPeriodDays: whopsdk.Int(
        45,
    ),
}
client.Memberships.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag), or a software license key.
    
</dd>
</dl>

<dl>
<dd>

**billingPeriodDays:** `*int` — Number of days between recurring charges, applied to every recurring variant so future renewals use the same cadence. Sets the current period end to the current period start plus this value; when the value is a multiple of 30 or is 365, a membership that renews on a fixed day of the month (for example, after `current_period_end` was set) ends on that day instead. The new period end must remain in the future. Only for active, trialing, or past-due memberships billed automatically by Whop; invoice, externally billed, and canceling memberships are not supported. Existing non-daily memberships cannot be changed to daily billing. Cannot be combined with other fields.
    
</dd>
</dl>

<dl>
<dd>

**cancelAtPeriodEnd:** `*bool` — `true` cancels at the end of the current billing period (the customer keeps access until then); `false` reverses a pending cancellation.
    
</dd>
</dl>

<dl>
<dd>

**cancelsAt:** `*time.Time` — The date after which the membership stops renewing, as an ISO 8601 timestamp. Renewals due before it still charge, and the membership cancels at the first renewal on or after it. It must be in the future. Pass `null` to remove the date. Only for active, trialing, or past-due renewing memberships billed by Whop that are not already canceling at period end. Canceling at period end later ends the membership sooner and keeps the date, which applies again if that cancellation is reversed. Requires the `member:manage` permission. Cannot be combined with `cancel_at_period_end`.
    
</dd>
</dl>

<dl>
<dd>

**currentPeriodEnd:** `*time.Time` — When the next renewal charges, as an ISO 8601 timestamp. A date without a time means midnight UTC. It must fall after today in UTC. Later renewals follow on from this date. Automatic renewals on a variant billed every 30, 60, 90 … 360 or 365 days stay on this day of the month, in UTC. When a month is shorter, they fall on its last day. Only for active or trialing renewing memberships billed by Whop whose payments are not paused. Can be combined only with `renewal_price`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Key-value pairs to merge into the membership's metadata. Pass an empty object to clear it.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — The ID of a payment method the customer has saved with your account. Future renewals charge it, and an open past-due payment is retried on it right away. Requires the `member:payment_methods:manage` permission.
    
</dd>
</dl>

<dl>
<dd>

**renewalPrice:** `*float64` — The amount future renewals charge, in the membership's renewal currency. It can only lower the current renewal price. Moves only this membership to the new price and emails the customer the change. Only for active or trialing renewing memberships billed by Whop whose payments are not paused. Can be combined only with `current_period_end`.
    
</dd>
</dl>

<dl>
<dd>

**scheduledVariantID:** `*string` — The ID of the variant to switch to at renewal, prefixed `plan_`. It must use the same currency and billing period. Pass `null` to clear the change. Send this field by itself. Requires the member:manage permission.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.ApplyPromoCode(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Applies a promo code to an `active` or `trialing` membership that has no promo code and exactly one recurring item. It works for Stripe-billed memberships and memberships billed by Whop's billing engine. The discount lands on the next invoice and follows the code's duration (`once`, `repeating`, or `forever`). The membership's buyer can apply only the `code` in the membership's `cancel_discount`, when they accept it instead of canceling. A buyer's scoped token needs `membership:cancel`. Returns a `cancel_discount_unavailable` error when the membership has no cancellation discount to apply. Returns a `cancel_discount_changed` conflict when the membership's cancellation discount is no longer the one sent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ApplyPromoCodeMembershipsRequest{
    ID: "id",
    PromoCode: "STAY40",
}
client.Memberships.ApplyPromoCode(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**promoCode:** `string` — The promo code to apply, as customers enter it at checkout (for example `SAVE20`). Its stock, variant eligibility, and expiry are checked as at checkout. A buyer sends the `code` from the membership's `cancel_discount`. That code gets the cancellation discount checks, not the checkout checks.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.AssignAffiliate(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assigns an affiliate to a membership and pays them the commission you set on its future payments; past payments are not recalculated. A user who is not yet an affiliate of your account becomes one, which also requires `affiliate:create`. Send a new `commission_type` or `commission_value` for the membership's current affiliate to change their commission; a membership that already has a different affiliate returns a conflict. Works for active or trialing memberships with one recurring variant that bill through Stripe or Whop's billing engine, and not for marketplace memberships, paused payments, or a scheduled cancellation. You cannot assign yourself.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AssignAffiliateMembershipsRequest{
    ID: "id",
    CommissionType: whopsdk.AssignAffiliateMembershipsRequestCommissionTypeFlatFee,
    CommissionValue: 5,
    Email: whopsdk.String(
        "affiliate@example.com",
    ),
}
client.Memberships.AssignAffiliate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**commissionType:** `whopsdk.AssignAffiliateMembershipsRequestCommissionType` — Whether the commission is a percentage of each payment or a fixed amount per payment.
    
</dd>
</dl>

<dl>
<dd>

**commissionValue:** `float64` — A whole number from 1 to 90 for `percentage`, or an amount greater than 1 in the membership currency for `flat_fee`. The payout cannot exceed 90% of the next renewal amount. Flat fees need matching billing and settlement currencies.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Email address of the user to assign. Pass exactly one of `user_id`, `email`, or `username`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user to assign, prefixed `user_`. Pass exactly one of `user_id`, `email`, or `username`.
    
</dd>
</dl>

<dl>
<dd>

**username:** `*string` — Whop username of the user to assign. Pass exactly one of `user_id`, `email`, or `username`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Cancel(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a membership now and revokes access. To cancel at the end of the current billing period, or to undo a pending cancellation, send `cancel_at_period_end` to `PATCH /memberships/:id` instead. Buyers cannot cancel buy-now-pay-later (`splitit`, `sezzle`) or non-trial split-pay memberships.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelMembershipsRequest{
    ID: "id",
}
client.Memberships.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**cancelAtPeriodEnd:** `*bool` — Deprecated: send `cancel_at_period_end` to `PATCH /memberships/:id` instead. `true` stops auto-renewal and keeps access until the current billing period ends. Omit or `false` revokes access immediately.
    
</dd>
</dl>

<dl>
<dd>

**feedbackOptionID:** `*string` — The ID of the feedback option the customer picked as their reason for canceling, from the account's `feedback_options` preference. The membership records the option's label as the customer saw it and its category as `cancel_option`.
    
</dd>
</dl>

<dl>
<dd>

**reason:** `*string` — Free-form note recording why the membership was canceled.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.ChangeVariant(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Immediately switches an active or trialing membership to another recurring variant on the same account. The new variant must use the same currency and billing period. It must have no initial price and must have unlimited stock. The membership keeps its renewal date and affiliate. A request with charge_now requires payment:charge and a saved card that can be charged without an authentication challenge. Clear any scheduled variant change before using charge_now. A 202 response means a prorated payment was created. Poll the membership to track the outcome in `latest_variant_change`. A higher renewal price without a proration charge requires advance notice. An immediate change with none clears any scheduled change. To switch at renewal, update scheduled_variant_id on the membership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ChangeVariantMembershipsRequest{
    ID: "id",
    VariantID: "plan_xxxxxxxxxxxxxx",
}
client.Memberships.ChangeVariant(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `*whopsdk.ChangeVariantMembershipsRequestProrationBehavior` — Use charge_now to charge the upgrade price difference for the rest of the current period. This requires payment:charge. Clear any scheduled variant change before using charge_now. Use none to switch without charging proration.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `string` — The ID of the new variant, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Extend(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds free days to a membership, extending its current billing period, expiration date, or trial depending on the plan type.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ExtendMembershipsRequest{
    ID: "id",
    Days: 7,
}
client.Memberships.Extend(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**days:** `int` — Number of free days to add (1-1095).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Pause(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pauses a membership's recurring payment collection. The customer keeps access but is not charged until the membership is resumed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PauseMembershipsRequest{
    ID: "id",
}
client.Memberships.Pause(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**until:** `*string` — ISO 8601 time to automatically resume payment collection. Must be in the future; only supported for memberships billed by Whop.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Reactivate(ID, request) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Restores access to a `canceled` or `expired` membership that contains only one-time purchases and sets its `status` to `completed`. Lifetime memberships regain lifetime access; for memberships with an expiration, `days` sets the new `current_period_end`. Active and recurring memberships cannot be reactivated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReactivateMembershipsRequest{
    ID: "id",
}
client.Memberships.Reactivate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>

<dl>
<dd>

**days:** `*int` — Days of access from now (1-1095), which sets `current_period_end`. Omit to keep the original `current_period_end`; required once it has passed. Ignored for lifetime memberships.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Resume(ID) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resumes a previously paused membership's recurring payment collection. Billing resumes on the next cycle.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResumeMembershipsRequest{
    ID: "id",
}
client.Memberships.Resume(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.ResyncAccess(ID) -> *whopsdk.Membership</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Re-runs access fulfillment for a membership: recomputes the member's content access on Whop, re-validates their Discord link (re-adding them to the server and re-assigning roles if needed), and re-fulfills TradingView indicator access. Telegram access is invite-based and is not resynced. The work runs in the background and the outcome is written to the membership's logs.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResyncAccessMembershipsRequest{
    ID: "id",
}
client.Memberships.ResyncAccess(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Memberships.Transfer(ID) -> *whopsdk.TransferMembershipsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a one-use transfer URL for a membership. Opening the URL while logged into a different Whop account claims the membership onto that account. The membership's buyer can generate a link for their own membership with `membership:transfer` when the product allows transfers and the membership is `trialing`, `active`, or `completed`. An account credential with `membership:update` bypasses both restrictions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.TransferMembershipsRequest{
    ID: "id",
}
client.Memberships.Transfer(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Membership ID (`mem_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Messages
<details><summary><code>client.Messages.List() -> *whopsdk.ListMessagesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists messages in a channel. Existing public message and channel IDs are preserved. For reconnect synchronization, use inclusive updated_after with include_deleted=true; results use ascending change order. Follow the returned cursors and replace cached messages by ID, including when updated_at is unchanged. The returned updated_at is the stored message update time; reaction changes only affect synchronization ordering. Deleted entries contain identity and timestamps with their content redacted. To jump into history, specify channel_id and one around anchor; results use ascending creation-time order. For older messages in chronological order, use before_message_id with last and direction=asc; for newer messages, use after_message_id with first and direction=asc. Do not supply order or direction with updated_after or an around anchor. Keep message-ID filters when continuing with cursors. For around queries, omit the around anchor and continue with direction=asc.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListMessagesRequest{
    ChannelID: "channel_id",
}
client.Messages.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**channelID:** `string` — Filter by public channel ID. An experience ID is also accepted for experience chat.
    
</dd>
</dl>

<dl>
<dd>

**replyingToMessageID:** `*string` — Return replies to this message.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — Filter by message pin state.
    
</dd>
</dl>

<dl>
<dd>

**includeDeleted:** `*bool` — Include redacted deletion entries for cache synchronization.
    
</dd>
</dl>

<dl>
<dd>

**includeReplyingToMessage:** `*bool` — Include the full replied-to message. Nested replies are not included.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Return messages created strictly after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Return messages created strictly before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**updatedAfter:** `*string` — Return messages changed at or after this ISO 8601 timestamp in ascending change order. Cannot be combined with history filters, around anchors, order, or direction.
    
</dd>
</dl>

<dl>
<dd>

**beforeMessageID:** `*string` — Filter messages strictly before this message in channel_id by creation time and message ID. Deleted anchors are accepted; missing or other-channel IDs return 404. Cannot be combined with around anchors or updated_after.
    
</dd>
</dl>

<dl>
<dd>

**afterMessageID:** `*string` — Filter messages strictly after this message in channel_id by creation time and message ID. Deleted anchors are accepted; missing or other-channel IDs return 404. Cannot be combined with around anchors or updated_after.
    
</dd>
</dl>

<dl>
<dd>

**aroundMessageID:** `*string` — Center the first page around this live message in the selected channel.
    
</dd>
</dl>

<dl>
<dd>

**aroundTimestamp:** `*string` — Center the first page around this ISO 8601 timestamp in the selected channel.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListMessagesRequestOrder` — History sort field. Defaults to created_at. Cannot be supplied with updated_after or around anchors.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListMessagesRequestDirection` — History sort direction. Defaults to desc. Cannot be supplied with updated_after or around anchors.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Create(request) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a Markdown message as the authenticated user or app agent. Channel access, posting restrictions, moderation, and delivery follow the existing chat services. Use Idempotency-Key to safely retry a send. The response and realtime message use the same message ID. Custom author presentation and embeds are read-only. With email_address, the message's text is also emailed to the customer of a support chat with that address's account, if they're a member with an email address. The email answers the email behind replying_to_message_id, or else continues the chat's latest email. The message is posted even when it isn't emailed. Files, GIFs and polls stay in the chat and are left out of the email, and a message with no text isn't emailed. Sending needs member:email:read, and the address's owner or, for a shared address, email:read and email:send.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateMessagesRequest{
    ChannelID: "feed_xxxxxxxxxxxxxxxxxxxxxx",
    Content: "Your **ceramic coating** is booked for Tuesday.",
}
client.Messages.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**attachments:** `[]*whopsdk.CreateMessagesRequestAttachmentsItem` — Files to attach to the message.
    
</dd>
</dl>

<dl>
<dd>

**autoDetectLinks:** `*bool` — Generate previews for URLs in content. Mutually exclusive with link_previews.
    
</dd>
</dl>

<dl>
<dd>

**channelID:** `string` — Public channel ID, or an experience ID for experience chat.
    
</dd>
</dl>

<dl>
<dd>

**content:** `string` — Markdown content. May be empty when the message contains media or a poll.
    
</dd>
</dl>

<dl>
<dd>

**emailAddress:** `*string` — Also send this message as an email from this email address. Pass the address, like `support@example.com`, or its ID, prefixed `emaddr_`.
    
</dd>
</dl>

<dl>
<dd>

**gifs:** `[]*whopsdk.CreateMessagesRequestGifsItem` — Up to 10 GIFs to attach. URLs must use HTTPS on static.klipy.com, static1.klipy.com, or static2.klipy.com. Omit to preserve on edit; an empty list clears them.
    
</dd>
</dl>

<dl>
<dd>

**id:** `*string` — Optional, for clients that show a message before the server confirms it. Use `post_` followed by 22 Base58 characters. Omit to generate an ID. Reuse the same ID and `Idempotency-Key` when retrying a send.
    
</dd>
</dl>

<dl>
<dd>

**linkPreviews:** `[]*whopsdk.CreateMessagesRequestLinkPreviewsItem` — Explicit URLs for the server to preview.
    
</dd>
</dl>

<dl>
<dd>

**poll:** `*whopsdk.CreateMessagesRequestPoll` 
    
</dd>
</dl>

<dl>
<dd>

**replyingToMessageID:** `*string` — A live message in the same channel to reply to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Search() -> *whopsdk.SearchMessagesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Search messages in chats and direct messages accessible to the authenticated user. Select the channel kinds to search with the kind filter. Results use the same message fields as channel history. An account filter includes only chat messages and direct messages belonging to that account. Use a channel filter to search within one chat. Support chats are not included. Search indexes can take time to reflect changes. Changes to chat membership can take up to 60 seconds to affect search access. Pages can contain fewer than `first` messages, or no messages, even when `has_next_page` is `true`. Continue with `end_cursor` and the same filters while `has_next_page` is `true`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SearchMessagesRequest{}
client.Messages.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kind:** `*whopsdk.SearchMessagesRequestKindItem` — Channel kinds to search. Required unless `channel_id` or `experience_id` identifies the kind. `private` includes direct messages and groups. `community` includes chats.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Text to search for. Omit to filter accessible messages.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Limits chat messages and direct messages to this account.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Experience ID, prefixed `exp_`. Limits messages to this experience and excludes direct messages.
    
</dd>
</dl>

<dl>
<dd>

**channelID:** `*string` — Channel ID. Search messages in this channel only.
    
</dd>
</dl>

<dl>
<dd>

**authorUserID:** `*string` — User ID of the message author, prefixed `user_`.
    
</dd>
</dl>

<dl>
<dd>

**mentionedUserIDs:** `*string` — Return messages that mention any of these user IDs.
    
</dd>
</dl>

<dl>
<dd>

**contentTypes:** `*whopsdk.SearchMessagesRequestContentTypesItem` — Return messages with any of these attachment or content types.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — Filter messages by whether they are pinned.
    
</dd>
</dl>

<dl>
<dd>

**messageType:** `*whopsdk.SearchMessagesRequestMessageType` — Message type to search. System messages are excluded from search.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Return messages created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Return messages created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.SearchMessagesRequestOrder` — How to sort messages.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.SearchMessagesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Retrieve(ID) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a live message from an accessible channel. Use list synchronization to retrieve deletion entries.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveMessagesRequest{
    ID: "id",
}
client.Messages.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Existing public message ID.
    
</dd>
</dl>

<dl>
<dd>

**includeReplyingToMessage:** `*bool` — Include the full replied-to message. Nested replies are not included.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a message as its author or a permitted moderator. Deleted messages remain available as redacted entries through list synchronization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteMessagesRequest{
    ID: "id",
}
client.Messages.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Existing public message ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Update(ID, request) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the author's message. Use the pin and unpin actions to change its pin state. Omitted fields are preserved; attachment and preview collections replace their previous values.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateMessagesRequest{
    ID: "id",
}
client.Messages.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Existing public message ID.
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.UpdateMessagesRequestAttachmentsItem` — Replacement attachment list; pass an empty list to remove attachments.
    
</dd>
</dl>

<dl>
<dd>

**content:** `*string` — Replacement Markdown content.
    
</dd>
</dl>

<dl>
<dd>

**gifs:** `[]*whopsdk.UpdateMessagesRequestGifsItem` — Up to 10 GIFs to attach. URLs must use HTTPS on static.klipy.com, static1.klipy.com, or static2.klipy.com. Omit to preserve on edit; an empty list clears them.
    
</dd>
</dl>

<dl>
<dd>

**linkPreviews:** `[]*whopsdk.UpdateMessagesRequestLinkPreviewsItem` — Replacement preview URLs; pass an empty list to remove previews.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Pin(ID) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pins a message in its channel. Requires the channel's pin permission.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PinMessagesRequest{
    ID: "id",
}
client.Messages.Pin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The message to pin.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.React(ID, request) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add your emoji reaction to a message. Reacting again with the same emoji changes nothing.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReactMessagesRequest{
    ID: "id",
    Emoji: "❤️",
}
client.Messages.React(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the message to react to.
    
</dd>
</dl>

<dl>
<dd>

**emoji:** `string` — A single Unicode emoji or a supported shortcode such as `:heart:`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.ListReactions(ID) -> *whopsdk.ListReactionsMessagesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List who reacted to a message, newest first. Optionally filter by emoji.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListReactionsMessagesRequest{
    ID: "id",
}
client.Messages.ListReactions(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the message.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**emoji:** `*string` — Only return reactions with this emoji, as a Unicode emoji or a supported shortcode.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Unpin(ID) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unpins a message in its channel. Requires the channel's pin permission.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpinMessagesRequest{
    ID: "id",
}
client.Messages.Unpin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The message to unpin.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Unreact(ID, request) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove your emoji reaction from a message. Removing a reaction you have not added changes nothing.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnreactMessagesRequest{
    ID: "id",
    Emoji: "❤️",
}
client.Messages.Unreact(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the message to remove your reaction from.
    
</dd>
</dl>

<dl>
<dd>

**emoji:** `string` — The emoji to remove, as a Unicode emoji or a supported shortcode.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Vote(ID, request) -> *whopsdk.ChatMessage</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Vote for one option on a message poll. Each user can vote once per poll.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.VoteMessagesRequest{
    ID: "id",
    PollOptionID: "2",
}
client.Messages.Vote(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the message containing the poll.
    
</dd>
</dl>

<dl>
<dd>

**pollOptionID:** `string` — The option ID from the poll, not its display text.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Notifications
<details><summary><code>client.Notifications.List() -> *whopsdk.ListNotificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's notifications, newest first. Without filters the feed spans every experience the user belongs to plus the teams they are a member of. Requires a user credential — an account API key has no notification feed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListNotificationsRequest{}
client.Notifications.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**unread:** `*bool` — Only return notifications created since the user last viewed their source.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Only return notifications from this experience (`exp_` tag).
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only return team notifications for this account (`biz_` tag).
    
</dd>
</dl>

<dl>
<dd>

**mentions:** `*bool` — Only return notifications that mention the user directly.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Notifications.Create(request) -> *whopsdk.CreateNotificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues a notification to every user of an experience or to an account's team, processed asynchronously. Every send is attributed to an app: use an app API key, or a credential acting on behalf of an app. Narrow the audience with `user_ids` to send a mention.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateNotificationsRequest{
    Content: "Drop off at 4180 Burnet Rd. Plan on two days for the full coating.",
    Title: "Your ceramic coating is booked",
}
client.Notifications.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account whose team members receive the notification (`biz_` tag). Exactly one of `experience_id` or `account_id` is required.
    
</dd>
</dl>

<dl>
<dd>

**content:** `string` — Main body text of the notification.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Experience whose users receive the notification (`exp_` tag). Exactly one of `experience_id` or `account_id` is required.
    
</dd>
</dl>

<dl>
<dd>

**iconUserID:** `*string` — User whose profile picture is used as the notification icon. Defaults to the experience or account avatar.
    
</dd>
</dl>

<dl>
<dd>

**restPath:** `*string` — Path segment appended to the generated deep link that opens your app, for example `/settings/billing`.
    
</dd>
</dl>

<dl>
<dd>

**subtitle:** `*string` — Optional secondary line displayed below the title.
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — Headline text of the notification.
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `[]string` — Optional `user_` tags narrowing the audience. When provided, only these users are notified (as a mention), provided they are in the targeted experience or account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Notifications.Badges() -> *whopsdk.BadgesNotificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's per-experience unread badge state. Requires a user credential. Returns one row per experience the user belongs to (or per requested experience).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.BadgesNotificationsRequest{
    ExperienceIDs: []*string{
        whopsdk.String(
            "exp_xxxxxxxxxxxxxx",
        ),
    },
}
client.Notifications.Badges(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**experienceIDs:** `*string` — Only return badges for these experiences (`exp_` tags).
    
</dd>
</dl>

<dl>
<dd>

**lastFetchedAt:** `*string` — The client's last fetched-at ISO 8601 timestamp, used to partially refresh badges after a websocket message.
    
</dd>
</dl>

<dl>
<dd>

**unread:** `*bool` — Only return badges for experiences with unread notifications.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Notifications.MarkRead(request) -> *whopsdk.MarkReadNotificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Marks the authenticated user's notifications as read, for one experience or all of them, and returns the refreshed badge rows for that scope. Requires a user credential.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MarkReadNotificationsRequest{}
client.Notifications.MarkRead(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**all:** `*bool` — Pass `true` to mark every notification read. Exactly one of `experience_id` or `all` is required.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Experience to mark read (`exp_` tag). Exactly one of `experience_id` or `all` is required.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Notifications.Retrieve(ID) -> *whopsdk.Notification</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single notification, from the feed or from a push or websocket event. Requires a user credential.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveNotificationsRequest{
    ID: "id",
}
client.Notifications.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — A notification `id` from List Notifications, or the ephemeral id delivered with a push or websocket event.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Partner Referral Requests
<details><summary><code>client.PartnerReferralRequests.List() -> *whopsdk.ListPartnerReferralRequestsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists your referral links and attribution requests, including incoming requests for businesses you own, with filters for business, partner, type, and status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPartnerReferralRequestsRequest{}
client.PartnerReferralRequests.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only requests for this business ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**targetUserID:** `*string` — Deprecated: requests to a user have ended. Returns no requests.
    
</dd>
</dl>

<dl>
<dd>

**partnerID:** `*string` — Only requests sent by this partner's user ID, prefixed `user_`.
    
</dd>
</dl>

<dl>
<dd>

**referringAccountID:** `*string` — Only the referral links created for memberships on this business's team, prefixed `biz_`. Needs read access to the business: its owner sees every member's links, a manager the links of the people reporting to them, and other members only their own. With `request_type=lead`, it lists your lead offers that count toward this team, plus your personal lead offers.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPartnerReferralRequestsRequestStatus` — Only requests with this approval status.
    
</dd>
</dl>

<dl>
<dd>

**requestType:** `*whopsdk.ListPartnerReferralRequestsRequestRequestType` — Only requests initiated in this way.
    
</dd>
</dl>

<dl>
<dd>

**authorizedUserID:** `*string` — Only requests created for this team membership, prefixed `ausr_`.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — Only requests that credit this member record, prefixed `mber_`. A request created for a team membership also credits its holder's member record.
    
</dd>
</dl>

<dl>
<dd>

**personal:** `*bool` — When true, only personal requests, created for neither a team membership nor a member record. When false, only requests created for one.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPartnerReferralRequestsRequestOrder` — Field used to sort requests.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPartnerReferralRequestsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Create(request) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a referral link, or sends an attribution request to an existing business for approval. Both require an enrolled partner who is not suspended. Recipients do not need to join the partner program.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePartnerReferralRequestsRequestBody{
    CreatePartnerReferralRequestsRequestBodyAccountID: &whopsdk.CreatePartnerReferralRequestsRequestBodyAccountID{
        AccountID: "biz_xxxxxxxxxxxxxx",
    },
}
client.PartnerReferralRequests.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreatePartnerReferralRequestsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Retrieve(ID) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a referral link or attribution request by ID, including its partner, recipient, approval status, and referral code when present.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePartnerReferralRequestsRequest{
    ID: "id",
}
client.PartnerReferralRequests.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Partner referral request ID, prefixed `prfr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Update(ID, request) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the name of one of your referral links. Only the partner who owns the link can update it. The partner must be enrolled and not suspended. Other request types return a `400`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdatePartnerReferralRequestsRequest{
    ID: "id",
}
client.PartnerReferralRequests.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Partner referral request ID, prefixed `prfr_`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of the referral link, up to 255 characters. Spaces at the start and end are removed. Send `null` to remove the name. An empty string does the same.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Accept(ID) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Accepts a pending attribution request as the receiving user or business owner, assigning the requesting partner as that user's or business's referrer.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AcceptPartnerReferralRequestsRequest{
    ID: "id",
}
client.PartnerReferralRequests.Accept(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Partner referral request ID, prefixed `prfr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Cancel(ID) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a pending attribution request you sent so the recipient can no longer accept it, and returns the cancelled request.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelPartnerReferralRequestsRequest{
    ID: "id",
}
client.PartnerReferralRequests.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Partner referral request ID, prefixed `prfr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PartnerReferralRequests.Decline(ID) -> *whopsdk.PartnerReferralRequest</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Declines a pending attribution request for you or a business you own, marking it as denied without assigning the requesting partner as a referrer.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeclinePartnerReferralRequestsRequest{
    ID: "id",
}
client.PartnerReferralRequests.Decline(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Partner referral request ID, prefixed `prfr_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Partners
<details><summary><code>client.Partners.Create() -> *whopsdk.CreatePartnersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Enrolls the calling user in the Whop partner program, making their partner businesses eligible for earnings, and returns their referral link. Enrolling again keeps the original enrollment time and returns the same link.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Partners.Create(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.FeeOptions() -> *whopsdk.FeeOptionsPartnersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists, per income stream, the fee a business the caller refers would be charged, how low the caller may price it, and the commission the caller earns on that stream. Answers for a referral that does not exist yet, so a referral flow can price the deal before the business is created. Requires `partner:fees:update`, since the floors a partner may price down to are only for a credential that can set them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Partners.FeeOptions(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Leaderboard() -> *whopsdk.LeaderboardPartnersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Ranks referrers by partner business earnings over the chosen `period`, all-time by default. Authentication is optional: authenticated callers also get their own standing, anonymous callers get the rankings alone.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.LeaderboardPartnersRequest{}
client.Partners.Leaderboard(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**period:** `*whopsdk.LeaderboardPartnersRequestPeriod` — Time window for the rankings. `day`, `month`, and `year` count earnings since the start of the current calendar day, month, or year; `last_30_days` counts earnings over the trailing 30 days; `all_time` ranks lifetime earnings.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Retrieve(ID) -> *whopsdk.Partner</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the authenticated user's partner profile: enrollment and verification status, certification completion, active direct business referral count, and default payout rates. Other users' profiles are not accessible. To create and manage referral links, use `/partner_referral_requests`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePartnersRequest{
    ID: "me",
}
client.Partners.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The authenticated partner's user ID, prefixed user_, or me. Other users' profiles are not accessible.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Return `payout_rates` for this business, prefixed `biz_`, instead of the caller's own: the business's rate rows, else the platform defaults. Requires company:basic:read on that business, which every team member holds. The rest of the profile stays the caller's.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payment Method Domains
<details><summary><code>client.PaymentMethodDomains.List() -> *whopsdk.ListPaymentMethodDomainsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the payment method domains registered for your account and its subaccounts. Deprecated: list domains with `GET /domains` and the `apple_pay` filter instead. Stops responding after 2026-12-23.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPaymentMethodDomainsRequest{}
client.PaymentMethodDomains.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only domains registered for this account (`biz_` tag). Defaults to the caller's account plus its subaccounts.
    
</dd>
</dl>

<dl>
<dd>

**hostname:** `*string` — Only the domain with this exact hostname.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPaymentMethodDomainsRequestStatus` — Only domains with this verification status.
    
</dd>
</dl>

<dl>
<dd>

**provider:** `*whopsdk.ListPaymentMethodDomainsRequestProvider` — Only domains registered with this wallet provider.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only domains created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only domains created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPaymentMethodDomainsRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPaymentMethodDomainsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethodDomains.Create(request) -> *whopsdk.PaymentMethodDomain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Registers a hostname with the wallet provider and attempts verification inline. Returns `verified` when the provider fetched the domain-association file (for Apple Pay, `/.well-known/apple-developer-merchantid-domain-association`), or `pending` when it could not: host the file, then retry with `POST /payment_method_domains/:id/verify`. Deprecated: add Apple Pay with `POST /domains` and `apple_pay: {}` instead. Stops responding after 2026-12-23.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePaymentMethodDomainsRequest{
    Hostname: "pending.shinetime.com",
}
client.PaymentMethodDomains.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account to register the domain for (`biz_` tag). Required when authenticating as a user; an account API key supplies its own account.
    
</dd>
</dl>

<dl>
<dd>

**hostname:** `string` — Hostname to register (e.g. `checkout.shinetime.com`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethodDomains.Retrieve(ID) -> *whopsdk.PaymentMethodDomain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a payment method domain to check its verification status. Deprecated: retrieve the domain with `GET /domains/{id}` instead, using the same ID. Stops responding after 2026-12-23.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePaymentMethodDomainsRequest{
    ID: "id",
}
client.PaymentMethodDomains.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment method domain, prefixed `pmd_` or `dom_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethodDomains.Delete(ID) -> *whopsdk.DeletePaymentMethodDomainsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unregisters a payment method domain so its wallet payment methods stop rendering there. Deprecated: remove Apple Pay with `PATCH /domains/{id}` and `apple_pay: null` instead. `DELETE /domains/{id}` removes the whole domain, including any website on it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeletePaymentMethodDomainsRequest{
    ID: "id",
}
client.PaymentMethodDomains.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment method domain, prefixed `pmd_` or `dom_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethodDomains.Verify(ID) -> *whopsdk.PaymentMethodDomain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Re-attempts provider verification of a pending domain once the association file is hosted. Fails with a `bad_request` explaining what to fix; verifying an already `verified` domain is a no-op. Deprecated: check the domain with `POST /domains/{id}/check` instead. Stops responding after 2026-12-23.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.VerifyPaymentMethodDomainsRequest{
    ID: "id",
}
client.PaymentMethodDomains.Verify(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment method domain, prefixed `pmd_` or `dom_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## PaymentMethodTypes
<details><summary><code>client.PaymentMethodTypes.RetrieveCardPresentOnboarding() -> *whopsdk.CardPresentOnboarding</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns whether the account can collect in-person payments with Tap to Pay on the named platform. `status` is `active` when the account can collect, and `needs_onboarding` when it is eligible but not enabled yet. It is `pending` while Whop enables card payments on the account, and `unsupported` otherwise. Tap to Pay is offered in different countries on each platform.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveCardPresentOnboardingPaymentMethodTypesRequest{
    Platform: whopsdk.RetrieveCardPresentOnboardingPaymentMethodTypesRequestPlatformIos,
}
client.PaymentMethodTypes.RetrieveCardPresentOnboarding(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account (`biz_`) to answer for. Defaults to the caller's own account.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.RetrieveCardPresentOnboardingPaymentMethodTypesRequestPlatform` — The Tap to Pay platform to answer for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethodTypes.CreateCardPresentSession(request) -> *whopsdk.CreateCardPresentSessionPaymentMethodTypesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates the short-lived credentials a device needs to collect in-person payments for the account. The credentials let a device collect payments for the account, so the caller must hold `payment:charge` on it. Create a new session for each reader connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateCardPresentSessionPaymentMethodTypesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Platform: whopsdk.CreateCardPresentSessionPaymentMethodTypesRequestPlatformIos,
}
client.PaymentMethodTypes.CreateCardPresentSession(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account (`biz_`) the device collects for. The caller must hold `payment:charge` on it.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.CreateCardPresentSessionPaymentMethodTypesRequestPlatform` — The platform the reader runs on. Tap to Pay is offered in different countries on each platform, so Whop checks the account against the named one.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## PaymentMethods
<details><summary><code>client.PaymentMethods.List() -> *whopsdk.ListPaymentMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of saved payment methods for a member or account, or for the authenticated user when you pass neither.

Required permissions:
 - `member:payment_methods:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPaymentMethodsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    MemberID: whopsdk.String(
        "mber_xxxxxxxxxxxxx",
    ),
    CreatedBefore: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    CreatedAfter: whopsdk.Time(
        whopsdk.MustParseDateTime(
            "2023-12-01T05:00:00Z",
        ),
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.PaymentMethods.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The unique identifier of the member to list payment methods for. Omit this and account_id to list your own saved payment methods.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.Direction` 
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only return payment methods created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only return payment methods created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**futureUsage:** `*whopsdk.FutureUsageTypes` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodTypes:** `*whopsdk.PaymentMethodTypes` — Only return payment methods of these types. Pass the eligible `type` values from the payment method types catalogue so the list holds nothing the purchase cannot take. An empty list returns no payment methods.
    
</dd>
</dl>

<dl>
<dd>

**cardBrands:** `*whopsdk.CardBrands` — Only return cards on these networks, such as the networks the seller accepts. Payment methods that are not cards are unaffected.
    
</dd>
</dl>

<dl>
<dd>

**cardFundingTypes:** `*whopsdk.CardFundingTypes` — Only return cards funded this way. A card whose funding could not be determined is excluded, and payment methods that are not cards are unaffected.
    
</dd>
</dl>

<dl>
<dd>

**hasPayerDocument:** `*bool` — Filter cards by whether they carry the payer identity document their payment provider requires. Payment methods that are not cards are unaffected.
    
</dd>
</dl>

<dl>
<dd>

**expired:** `*bool` — Filter by expiry. Only a card can expire, so `false` keeps every payment method that is not past its expiration month and `true` returns expired cards alone.
    
</dd>
</dl>

<dl>
<dd>

**broken:** `*bool` — Filter by whether the stored credential has permanently stopped charging, such as a vault entry its provider closed.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company. Provide either this or member_id, not both. Omit both to address your own saved payment methods.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethods.Retrieve(ID) -> *whopsdk.PaymentMethod</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a saved payment method from a member's wallet when you pass `member_id` or `account_id`, or from your own otherwise.

Required permissions:
 - `member:payment_methods:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePaymentMethodsRequest{
    ID: "payt_xxxxxxxxxxxxx",
    MemberID: whopsdk.String(
        "mber_xxxxxxxxxxxxx",
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.PaymentMethods.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment method.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The unique identifier of the member. Provide either this or account_id, not both. Omit both to address your own saved payment methods.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company. Provide either this or member_id, not both. Omit both to address your own saved payment methods.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentMethods.DeletePaymentMethod(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a saved payment method. Cannot delete a payment method attached to an active subscription.

Required permissions:
 - `member:payment_methods:manage`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeletePaymentMethodRequest{
    ID: "payt_xxxxxxxxxxxxx",
    MemberID: whopsdk.String(
        "mber_xxxxxxxxxxxxx",
    ),
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
}
client.PaymentMethods.DeletePaymentMethod(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment method to delete.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The unique identifier of the member. Provide either this or account_id, not both. Omit both to address your own saved payment methods.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the company. Provide either this or member_id, not both. Omit both to address your own saved payment methods.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payment Quotes
<details><summary><code>client.PaymentQuotes.Create(request) -> *whopsdk.PaymentQuote</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Prices a purchase the way a payment for it will be charged. The body is the `PaymentInput` a payment takes plus where the buyer is, which a seller that collects no tax on the purchase can leave out. The purchase is priced from exactly what you send: no buyer is looked up, so no stored registration or purchase history applies. Pass the quote's `id` as `quote_id` when you create the payment to charge exactly the purchase, promo code, and tax shown here. A quote is priced once and may be consumed by one payment before `expires_at`. Cart entries must name existing variants with `variant_id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePaymentQuotesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.PaymentQuotes.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**address:** `*whopsdk.CreatePaymentQuotesRequestAddress` — The buyer's billing address. Where tax is calculated when no shipping address is given, and the address a tax registration belongs to. A seller that collects tax on this purchase needs the buyer located by a `country` here, on `shipping_address`, a `presentment_country`, or an `ip_address`; without one the quote is refused with `quote_location_required`. Only the keys you supply are kept. The payment that consumes the quote must put the buyer in the same place, by country, state and postal code, through its own `shipping_address` or its confirmation token's billing address, or it is refused with `quote_mismatch`.
    
</dd>
</dl>

<dl>
<dd>

**discount:** `*whopsdk.PaymentRegisterDiscount` — A discount typed at the register for the whole payment. It comes off what the payment costs after line discounts and the promo code, and can't be more than that amount. Discounts can't bring the payment to zero. Only with a `card_present` `payment_method`, and requires `payment:manage` on the account. Whop takes each line's discount off the line, then the promo code, then the payment's `discount`. Tax is calculated on the discounted amounts.
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` — The buyer's IP address, when your server makes the call on their behalf. Locates the buyer when neither address carries a country and no `presentment_country` is sent. A quote located this way (`located_by` is `ip_address`) is a preview: a payment refuses it with `quote_preview_only`, so quote again with the buyer's address before paying. Also where `presentment_currency` `auto` and `recommended_currencies` find the buyer's local currency, and where a payment method must be able to collect it.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*whopsdk.CreatePaymentQuotesRequestLineItemsItem` — What the buyer is purchasing. Each entry names an existing variant by `variant_id`. Several entries form a cart, which requires every variant to be compatible, belong to this account, and use the same currency.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*whopsdk.CreatePaymentQuotesRequestPaymentMethod` — Prices the purchase as an in-person sale. Send `{ "type": "card_present" }` to quote what a `card_present` payment charges: tax is calculated at the account's business address, and `discount` and `line_items[].discount` are taken off before tax. A `card_present` payment then charges the quote with `quote_id`. An in-person quote takes no `address`, `shipping_address`, `tax_ids`, `ip_address`, `presentment_currency` or `presentment_country`.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCountry:** `*string` — The country to price the purchase for, as an ISO 3166-1 alpha-2 code such as `JP`, when the buyer chose one: a store's country picker. Prices in the currency `auto` would pick for a buyer in that country, so send it instead of `presentment_currency`, never with it. Whether a payment method can collect that currency is still judged where the buyer is: by `ip_address`, and by this country only without one. With no address that carries a country, tax is estimated for this country (`located_by` is `presentment_country`) at the country level, and a quote located this way is a preview a payment refuses with `quote_preview_only`. Send it only once the buyer has chosen a country: without it, an `ip_address` estimates more precisely, such as for a US state. For a country Whop has no currency for, the quote is priced as `auto` for the buyer's `ip_address`, and tax is still estimated for the country.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCurrency:** `*string` — The currency to price and charge the purchase in. Omit it, or send null, to price in the variants' own currency. `auto` prices in the currency of the country Whop places the buyer's `ip_address` in when the purchase can be converted into it and a payment method can collect it, and in the variants' own currency otherwise, including when no `ip_address` is sent or Whop cannot place it in a country. To choose that country instead, send `presentment_country` in place of this. A three-letter ISO 4217 code, such as `eur`, prices in that currency or is refused: with `presentment_currency_unsupported` when the purchase cannot be converted into it (adaptive pricing is off for the variant, the variant is not a one-time purchase, or `plan` describes a variant that does not exist yet), and with `presentment_currency_not_payable` when no payment method can collect it. A converted quote states every amount in this currency at an `exchange_rate` fixed until `expires_at`, and the payment that consumes it is charged in this currency at that rate.
    
</dd>
</dl>

<dl>
<dd>

**shippingAddress:** `*whopsdk.CreatePaymentQuotesRequestShippingAddress` — Where physical goods ship. When present it is where tax is calculated; omit it for digital goods. Only the keys you supply are kept. The payment that consumes the quote must ship to the same place, by country, state and postal code, or it is refused with `quote_mismatch`.
    
</dd>
</dl>

<dl>
<dd>

**taxIDs:** `[]*whopsdk.CreatePaymentQuotesRequestTaxIDsItem` — The buyer's tax registration, for a business purchase. One entry. Prices the purchase as business-to-business where that applies (EU reverse charge, for one) and requires an `address` to belong to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentQuotes.Retrieve(ID) -> *whopsdk.PaymentQuote</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a payment quote. Use it to check which payment holds the quote, through `payment_id`, and when it expires.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePaymentQuotesRequest{
    ID: "id",
}
client.PaymentQuotes.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment quote ID, prefixed `pq_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payment Rules
<details><summary><code>client.PaymentRules.List() -> *whopsdk.ListPaymentRulesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the payment rules on an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPaymentRulesRequest{}
client.PaymentRules.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return rules belonging to this account. Defaults to the account the request is acting for.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPaymentRulesRequestStatus` — Only return rules with this status.
    
</dd>
</dl>

<dl>
<dd>

**action:** `*whopsdk.ListPaymentRulesRequestAction` — Only return rules that take this action.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPaymentRulesRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPaymentRulesRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Create(request) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a payment rule. It is created `active` and applies its `action` to new payments that match all of its `conditions`. A rule on a bank check field applies after the bank authorizes the card.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePaymentRulesRequest{
    Action: whopsdk.CreatePaymentRulesRequestActionAllow,
    Conditions: &whopsdk.CreatePaymentRulesRequestConditions{
        All: []*whopsdk.CreatePaymentRulesRequestConditionsAllItem{
            &whopsdk.CreatePaymentRulesRequestConditionsAllItem{
                Field: whopsdk.CreatePaymentRulesRequestConditionsAllItemFieldRiskScore,
                Operator: whopsdk.CreatePaymentRulesRequestConditionsAllItemOperatorGte,
                Value: &whopsdk.PaymentRuleConditionValue{
                    Double: 70,
                },
            },
        },
    },
    Name: "Review risky cards",
}
client.PaymentRules.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to create the rule on. Defaults to the account the request is acting for.
    
</dd>
</dl>

<dl>
<dd>

**action:** `whopsdk.CreatePaymentRulesRequestAction` — What this account's rule requests when every condition matches. One applicable account-rule action wins, in this order: `allow`, `block`, `review`, `enforce_3ds`. An `allow` overrides this account's other rules, never Whop's own fraud controls. A `review` requests authorization without capture for an eligible card payment through Whop Payments. Off-session renewals require `off_session_payment_rules` to be enabled. Automatic capture is scheduled for 48 hours after authorization. Capture or void the payment before then to decide sooner. Capture may complete later or fail. Review is skipped for unsupported methods, numbered invoice payments, and payments already configured for manual capture. An `enforce_3ds` is skipped when the account rule cannot apply a challenge. Other 3DS requirements still apply. A rule on `avs_check` or `cvv_check` accepts `block` or `review`. Whop authorizes a freshly entered card first. When the rule matches the bank's result, `block` voids and declines the payment. A `review` holds it for you to capture or void, with the same automatic capture.
    
</dd>
</dl>

<dl>
<dd>

**conditions:** `*whopsdk.CreatePaymentRulesRequestConditions` — The conditions a payment is matched against. Up to 10 conditions, and 8 KiB once serialized.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Custom string-to-string values for your integration. Maximum 50 keys, 40 characters per key, 500 characters per value.
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — A name for this rule. Up to 255 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.ListFields() -> *whopsdk.ListFieldsPaymentRulesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the payment attributes a rule condition can read, with the operators and values each one accepts. Small and returned in full on one page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFieldsPaymentRulesRequest{}
client.PaymentRules.ListFields(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to list fields for. Defaults to the account the request is acting for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Retrieve(ID) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a payment rule.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePaymentRulesRequest{
    ID: "id",
}
client.PaymentRules.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a payment rule. It stops applying to new payments but is kept, so the payments it already decided still name it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeletePaymentRulesRequest{
    ID: "id",
}
client.PaymentRules.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Update(ID, request) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a payment rule's name or metadata, keeping its ID and everything recorded against it. A rule's `action` and `conditions` are fixed once created, so the payments it decided keep naming the rule that decided them; use `POST /payment_rules/:id/replace` to change them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdatePaymentRulesRequest{
    ID: "id",
}
client.PaymentRules.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Custom string-to-string values for your integration. Maximum 50 keys, 40 characters per key, 500 characters per value.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A name for this rule. Up to 255 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Activate(ID) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Activates an inactive payment rule so it applies to new payments again. A deleted rule cannot be activated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ActivatePaymentRulesRequest{
    ID: "id",
}
client.PaymentRules.Activate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Deactivate(ID) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deactivates a payment rule so it stops applying to new payments. It keeps its ID and can be activated again.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeactivatePaymentRulesRequest{
    ID: "id",
}
client.PaymentRules.Deactivate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PaymentRules.Replace(ID, request) -> *whopsdk.PaymentRule</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes a payment rule's `action` and `conditions` by deleting it and creating its successor in one step. The successor has a new ID and keeps the replaced rule's name, metadata, and `active` or `inactive` status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReplacePaymentRulesRequest{
    ID: "id",
    Action: whopsdk.ReplacePaymentRulesRequestActionAllow,
    Conditions: &whopsdk.ReplacePaymentRulesRequestConditions{
        All: []*whopsdk.ReplacePaymentRulesRequestConditionsAllItem{
            &whopsdk.ReplacePaymentRulesRequestConditionsAllItem{
                Field: whopsdk.ReplacePaymentRulesRequestConditionsAllItemFieldRiskScore,
                Operator: whopsdk.ReplacePaymentRulesRequestConditionsAllItemOperatorGte,
                Value: &whopsdk.PaymentRuleConditionValue{
                    Double: 70,
                },
            },
        },
    },
}
client.PaymentRules.Replace(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment rule ID.
    
</dd>
</dl>

<dl>
<dd>

**action:** `whopsdk.ReplacePaymentRulesRequestAction` — What this account's rule requests when every condition matches. One applicable account-rule action wins, in this order: `allow`, `block`, `review`, `enforce_3ds`. An `allow` overrides this account's other rules, never Whop's own fraud controls. A `review` requests authorization without capture for an eligible card payment through Whop Payments. Off-session renewals require `off_session_payment_rules` to be enabled. Automatic capture is scheduled for 48 hours after authorization. Capture or void the payment before then to decide sooner. Capture may complete later or fail. Review is skipped for unsupported methods, numbered invoice payments, and payments already configured for manual capture. An `enforce_3ds` is skipped when the account rule cannot apply a challenge. Other 3DS requirements still apply. A rule on `avs_check` or `cvv_check` accepts `block` or `review`. Whop authorizes a freshly entered card first. When the rule matches the bank's result, `block` voids and declines the payment. A `review` holds it for you to capture or void, with the same automatic capture.
    
</dd>
</dl>

<dl>
<dd>

**conditions:** `*whopsdk.ReplacePaymentRulesRequestConditions` — The conditions a payment is matched against. Up to 10 conditions, and 8 KiB once serialized.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payments
<details><summary><code>client.Payments.List() -> *whopsdk.ListPaymentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists payments, newest first. By default, returns sales for the accounts your credential can read: an account credential's own account, or every account a user can read payments for. Set `mode` to `user_sales` to list the sales the signed-in user received personally, outside any account. With a user credential, set `user_id` to `me` to list the user's own payments, including their purchases from any account; a purchase leaves out the account's side of the payment, such as `amount_after_fees`, `metadata` and the risk fields.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPaymentsRequest{
    Currencies: []*string{
        whopsdk.String(
            "eur",
        ),
    },
    MinAmount: whopsdk.Float64(
        995,
    ),
    MaxAmount: whopsdk.Float64(
        995,
    ),
    VariantIDs: []*string{
        whopsdk.String(
            "plan_xxxxxxxxxxxxx",
        ),
    },
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
}
client.Payments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**mode:** `*whopsdk.ListPaymentsRequestMode` — Which sales to list. `account_sales` returns sales for the accounts the caller can read, and with `user_id=me` the user's own purchases too. `user_sales` returns only sales the signed-in user received personally, outside any account; it requires the user's own Whop login session and cannot be combined with `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only payments charged by this account, prefixed `biz_`. With `user_id=me`, an account whose payments you cannot read lists only your own purchases from it.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPaymentsRequestStatus` — Only payments in this lifecycle state.
    
</dd>
</dl>

<dl>
<dd>

**trackingStatus:** `*whopsdk.ListPaymentsRequestTrackingStatus` — Only payments whose most recently attached kept shipment is in this tracking state. `missing_tracking` selects paid payments with a captured shipping address and no kept shipment, excluding fully refunded payments. `needs_tracking` selects payments with an open pre-shipment funds hold and no kept shipment. Shipment states do not imply a payment or refund state. Requires `shipment:basic:read` as well as `payment:basic:read`; user-wide lists include only accounts readable under both scopes, and none of the user's purchases. Only supported with `mode=account_sales`.
    
</dd>
</dl>

<dl>
<dd>

**billingReason:** `*whopsdk.ListPaymentsRequestBillingReason` — Only payments charged for this reason. `subscription_cycle` also matches renewals recorded as `subscription_update`.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Only payments presented in this three-letter currency, such as `usd`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only payments made by this buyer, prefixed `user_`. `me` is the signed-in user and needs a user credential: a whop.com session, an OAuth token or a user-scoped token. It lists the user's own payments: their purchases from any account, and their payments on accounts they read as the seller.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search payments by payment ID, dispute ID, user ID, membership ID, user email, name, or username. Email filtering requires the member:email:read permission.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — Also cover the account's subaccounts. Requires `account_id`, and is a 400 without it. Without `query`, lists the payments of the account and every subaccount, newest first by `created_at` only; another `order` is a 400. The listing is cut off after 10 seconds, which a rare filter on an account with little recent activity can reach; add a `query` to narrow it. With `query`, matches on payment, dispute, user or membership ID, buyer email, or a card's first 6 or 8 digits and last 4 separated by a space or dash (`424242 4242`); free-text queries such as a name search only the named account. Subaccounts' payments are returned only for subaccounts you can read payments on.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — Only payments made by this member, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**membershipID:** `*string` — Only payments billed under this membership, prefixed `mem_`.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — Only payments for this product, prefixed `prod_`.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Only payments priced by this variant, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only payments created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only payments created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*whopsdk.ListPaymentsRequestStatusesItem` — Only payments in any of these lifecycle states, with the same meanings as `status`. Repeat the parameter to pass several. Combined with `status` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**substatuses:** `*whopsdk.ListPaymentsRequestSubstatusesItem` — Only payments whose `substatus` is any of these. Repeat the parameter to pass several. `incomplete` also matches payments that report `incomplete` because no finer status was recorded. A purchase Whop's risk checks blocked reports `failed`, so `failed` matches it and `blocked` does not.
    
</dd>
</dl>

<dl>
<dd>

**billingReasons:** `*whopsdk.ListPaymentsRequestBillingReasonsItem` — Only payments charged for any of these reasons, with the same meanings as `billing_reason`. Repeat the parameter to pass several. Combined with `billing_reason` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**currencies:** `*string` — Only payments presented in any of these three-letter currencies. Repeat the parameter to pass several. Combined with `currency` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**minAmount:** `*float64` — Only payments charged at least this amount, after discounts and including tax, in the payment's presentment currency. This is the same amount `order=amount` sorts by. Where tax is added on top (`tax.behavior` is `exclusive`), that includes the tax. A 995 price with tax added does not match `995`, so match a range instead. A failed payment that charged nothing matches 0, not its price. Inclusive and compared to the cent. Pair it with `currencies` when the account sells in several. Send the same value as `max_amount` to match one exact amount.
    
</dd>
</dl>

<dl>
<dd>

**maxAmount:** `*float64` — Only payments charged at most this amount, measured like `min_amount`: after discounts and including tax, in the currency each payment was presented in. Inclusive and compared to the cent. Must not be less than `min_amount`.
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `*string` — Only payments priced by any of these variants, each prefixed `plan_`. Repeat the parameter to pass several. Combined with `variant_id` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only payments for any of these products, each prefixed `prod_`. Repeat the parameter to pass several. Combined with `product_id` when both are sent.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethods:** `*whopsdk.ListPaymentsRequestPaymentMethodsItem` — Only payments paid with any of these methods: a card brand such as `amex`, a wallet such as `apple_pay`, or a payment method type such as `paypal`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**trackingStates:** `*whopsdk.ListPaymentsRequestTrackingStatesItem` — Only payments whose shipment is in any of these tracking states, or that still need a tracking number (`needs_tracking`). Repeat the parameter to pass several. Requires `account_id` and the shipment:basic:read permission.
    
</dd>
</dl>

<dl>
<dd>

**refundedAfter:** `*time.Time` — Only payments refunded after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**refundedBefore:** `*time.Time` — Only payments refunded before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertedAfter:** `*time.Time` — Only payments with a dispute alert after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertedBefore:** `*time.Time` — Only payments with a dispute alert before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeCreatedAfter:** `*time.Time` — Only payments with a dispute opened after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeCreatedBefore:** `*time.Time` — Only payments with a dispute opened before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPaymentsRequestOrder` — The field to sort by. `amount` sorts by the amount charged, in the currency it was charged in. `status`, `product`, `plan` (initial price, no currency) and `method` are a 400 unless the list is filtered to 50,000 payments or fewer.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPaymentsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Create(request) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Charges a buyer for one or more variants with a payment method already on file (`member_id` and `payment_method_id`), or with a `confirmation_token` for a method the buyer just supplied. Collection runs in the background, so the response is the payment as created, not its outcome: poll Retrieve payment status for how far it has got and what the buyer must still do.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePaymentsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.Payments.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**affiliateCode:** `*string` — The code an affiliate link carries, which is the affiliate's username. The affiliate is credited for this payment as on a checkout session. A code naming no one eligible to earn on the product is ignored, and the payment goes ahead. A promo code with its own affiliate takes precedence. No affiliate is credited on a variant without a product or on a purchase of several variants. At most 255 characters. Not supported with a `card_present` `payment_method`.
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleFreeMemberships:** `*bool` — Lets you charge a free plan to a member who already owns it. Free plans allow one membership per user per product by default. Applies only to REST charges of `member_id` and `payment_method_id`. Defaults to false.
    
</dd>
</dl>

<dl>
<dd>

**applySurcharge:** `*bool` — Adds the account's card surcharge, set in `card_surcharge` on the account's preferences, when the card is a credit card. Send it only after you have shown the buyer the surcharge. Whop calculates the amount. You cannot send an amount. With a `confirmation_token`, the surcharge is a line of its own, calculated on the purchase after discounts and before tax. With a `card_present` `payment_method`, the surcharge is added after the reader reads the card, with `POST /payments/{id}/apply_surcharge`. A debit or prepaid card, or an account that cannot surcharge, pays no surcharge. The payment still goes ahead. Only for a one-time purchase, and not with `quote_id`. Defaults to false.
    
</dd>
</dl>

<dl>
<dd>

**autoCaptureAfterMinutes:** `*int` — Minutes after authorization at which Whop captures the hold automatically unless it has been voided. Requires `capture: false`. Between 5 and 5760 (4 days), or 5 and 1440 (1 day) for `card_present`.
    
</dd>
</dl>

<dl>
<dd>

**billingAddress:** `*whopsdk.CreatePaymentsRequestBillingAddress` — The buyer's billing address, returned on the payment as `billing_address` and used to calculate tax when Whop calculates it for the account. Only with a `paypal` `payment_method`. Only the keys you supply are kept.
    
</dd>
</dl>

<dl>
<dd>

**capture:** `*bool` — Whether to capture a card payment immediately. Defaults to true. Pass false to place an authorization hold that must be captured in full within five days via the capture endpoint, or automatically after `auto_capture_after_minutes`. With a `card_present` `payment_method`, false holds the sale so its line items can change after the tap with `PATCH /payments/{id}`. Capture it for its total, or Whop captures it after `auto_capture_after_minutes` (10 by default).
    
</dd>
</dl>

<dl>
<dd>

**confirmationToken:** `*string` — A confirmation token describing a payment method the buyer just supplied. Provide this instead of `member_id` and `payment_method_id`; the buyer is resolved from the token's billing email, or from `email`. The buyer may still have a step to complete — poll the payment's status for what to do next.
    
</dd>
</dl>

<dl>
<dd>

**discount:** `*whopsdk.PaymentRegisterDiscount` — A discount typed at the register for the whole payment. It comes off what the payment costs after line discounts and the promo code, and can't be more than that amount. Discounts can't bring the payment to zero. Only with a `card_present` `payment_method`, and requires `payment:manage` on the account. Whop takes each line's discount off the line, then the promo code, then the payment's `discount`. Tax is calculated on the discounted amounts.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — The buyer's email, resolving or creating the user the payment belongs to. With `confirmation_token` it overrides the email the token carries, and is ignored when the token was created by a signed-in buyer; with a `card_present` `payment_method` it names a buyer the point of sale already knows, otherwise the sale belongs to a guest until a buyer is attached; with a `paypal` `payment_method` it names the buyer, and when it and `member_id` are both omitted the buyer is the PayPal account that approves the payment. Ignored with `member_id`.
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` — The buyer's IPv4 or IPv6 address, used to assess the charge's risk and passed to the processor. Ignored unless a saved payment method is charged with `off_session` set to false.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*whopsdk.CreatePaymentsRequestLineItemsItem` — What the buyer is purchasing. Each entry takes exactly one of `variant_id` or an inline `variant`. One entry charges that variant; several entries form a cart, which requires every variant to be compatible, belong to this account, and use the same currency. Mutually exclusive with `variant_id` and `variant`.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The member to charge, prefixed `mber_`. Required with `payment_method_id` unless `confirmation_token` is provided. With a `paypal` `payment_method` it names the buyer instead of `email`, and must belong to a user; omit both to take the buyer from the PayPal account that approves.
    
</dd>
</dl>

<dl>
<dd>

**membershipID:** `*string` — The order to add this payment to as a one-time add-on, prefixed `mem_`. Only with `member_id` and `payment_method_id`. The membership must belong to the member and be `active`, `trialing` or `completed`. A membership that renews, expires or has no items is not supported yet. Every variant must be one-time, in stock, not free, without `expiration_days`, and priced in the membership's currency. The membership's first paid payment must be less than 24 hours old. Once the payment is paid, each item becomes a line on the membership. An item whose variant the membership already has adds to that line's quantity. The membership's status, renewal dates and payment method do not change. When `shipping_address` is left out, the payment ships to the address of the membership's last paid payment. Cannot be combined with `promo_code`, `promo_code_id`, `affiliate_code` or `quote_id`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Custom metadata to attach to the payment.
    
</dd>
</dl>

<dl>
<dd>

**offSession:** `*bool` — Whether the buyer is absent from your checkout and can't authenticate. Pass true when you charge the card without the buyer, such as a renewal on your own schedule. Pass false when the buyer is present, such as a one-click upsell right after checkout: the charge is processed as a customer-initiated card-on-file payment, and if the issuer asks the buyer to authenticate, the payment's status is `requires_action` with a `next_action` to send them to, after which they return to `return_url`. From API version 2026-10-07-1 it defaults to false when `return_url` is provided and to true otherwise; before that version it defaults to true. A saved Apple Pay, Google Pay or PayPal payment method is always charged with `off_session` true. Ignored unless `member_id` and `payment_method_id` are provided.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*whopsdk.CreatePaymentsRequestPaymentMethod` — A payment method named on this call rather than described by a confirmation token. `type` names it and the member named after it carries its details. Nothing is collected on this call: the payment is created first and the buyer or device then acts on the `next_action` the status endpoint serves. `card_present` (Tap to Pay): the reader collects the payment with the `client_secret` from the `collect_card_present` `next_action`. `paypal`: the buyer approves on PayPal's page, reached through a `redirect` `next_action`, then returns to `return_url`. `member_id` or `email` names the buyer. Mutually exclusive with `confirmation_token` and `payment_method_id`, and with `member_id` except for `paypal`.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — The stored payment method to charge, prefixed `payt_`. It must belong to the member. Required unless `confirmation_token` is provided. With a card saved from a tap, Whop treats an inline `variant` as the sale's tip. It files the tip as a one-time Tip under a hidden Tip product, from the variant's `currency` and `initial_price` alone. Charging it needs only `payment:charge`.
    
</dd>
</dl>

<dl>
<dd>

**quoteID:** `*string` — A payment quote from `POST /payment_quotes`, prefixed `pq_`. The payment charges exactly the quote: its purchase (its variants and quantities, or the `variant` it priced), which this body may then omit, its promo code, and its tax, the quote's `tax_amount` rather than a figure calculated now. Omit it, or send null, to have tax calculated when the payment is charged. The quote must belong to `account_id`. A purchase field you omit or send as null takes the quote's value; the buyer's email, the addresses and the payment method are this request's own, never the quote's. Whatever you do send must describe the quoted purchase: the same variants, quantities and promo code. A quote that priced `variant` takes only the same `variant` you sent to `POST /payment_quotes` (or omit the purchase to take the quoted one), never `variant_id` or `line_items`, and a quote that priced variants by id never takes `variant`. Unless the quote located no buyer (`located_by` is null), the address the payment carries (its shipping address, else its billing address) must put the buyer where the quote priced tax, by country, state and postal code; otherwise the payment is refused with 400 before the payment method is used. A quote located by IP address or by the country the buyer chose (`located_by` is `ip_address` or `presentment_country`) is a preview and cannot be paid. A `card_present` payment takes only a quote priced with a `card_present` `payment_method`, and its `discount` and `line_items[].discount` must be the ones the quote priced. Any other payment refuses such a quote. A quote is consumed by one payment: a declined payment keeps it and can be retried; a new payment needs a new quote. A quote cannot be charged by a processor that doesn't take quotes, such as a seller's own connected PayPal account; such a payment is refused before the payment method is used. A quote priced in a `presentment_currency` is charged in that currency at the quote's `exchange_rate`. A payment refused over its quote carries an error `code`. `quote_expired`: the quote has expired; quote again. `quote_tax_unavailable`: the quote could not price tax; quote again, or omit `quote_id`. `quote_preview_only`: the quote was located by IP address or by the country the buyer chose; quote again with the buyer's address. `quote_in_use` (409): another payment holds the quote. `quote_mismatch`: the purchase or the buyer's address is not the one quoted. `quote_rate_expired`: the exchange rate the quote was priced at has moved too far to charge; quote again. `payment_method_currency_unsupported`: the payment method cannot pay in the quote's currency; use another method, or quote again in another currency. `quote_processor_unsupported`: the payment would be processed by a processor that doesn't take quotes, such as a seller's own connected PayPal account; use another method, or omit `quote_id` to have tax calculated when the payment is charged.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step such as 3D Secure. An absolute https URL without credentials, at most 2,048 characters. Required when a saved payment method is charged with `off_session` false; otherwise ignored unless `confirmation_token` or a `paypal` `payment_method` is provided.
    
</dd>
</dl>

<dl>
<dd>

**setupFutureUsage:** `*whopsdk.CreatePaymentsRequestSetupFutureUsage` — Attests that the buyer was told the payment method will be saved for later charges. A `paypal` method is saved once the buyer approves on PayPal's page, and can then be charged with `member_id` and `payment_method_id`. A `card_present` method saves the tapped card when the reader collects it. The payment's `payment_method_id` then names the saved card. The reader must also record the buyer's consent to save the card. Omit it for a one-time payment that saves nothing. Other payment methods ignore it.
    
</dd>
</dl>

<dl>
<dd>

**shippingAddress:** `*whopsdk.CreatePaymentsRequestShippingAddress` — Where physical goods ship, returned on the payment as `shipping_address`. Only the keys you supply are kept; omit it for digital goods.
    
</dd>
</dl>

<dl>
<dd>

**statementDescriptor:** `*string` — Overrides the text on the buyer's card statement for this payment only. Takes precedence over the product's and account's custom descriptors, and changes neither. Must start with `WHOP*` unless the business processes as the merchant of record. For a business processing as the merchant of record, Whop removes a `WHOP*` prefix when at least 5 characters, including a letter, remain. Must be 5-22 characters, contain at least one letter, and use only Latin letters, numbers, spaces, underscores, hyphens, or asterisks.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Summary() -> *whopsdk.SummaryPaymentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Totals up the same payments the list returns, so you can build status tabs and filter options without paging through them. Takes the same filters as List Payments.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SummaryPaymentsRequest{
    Currencies: []*string{
        whopsdk.String(
            "usd",
        ),
    },
    MinAmount: whopsdk.Float64(
        995,
    ),
    MaxAmount: whopsdk.Float64(
        995,
    ),
    VariantIDs: []*string{
        whopsdk.String(
            "plan_xxxxxxxxxxxxx",
        ),
    },
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
}
client.Payments.Summary(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**groups:** `*whopsdk.SummaryPaymentsRequestGroupsItem` — Which breakdowns to return, keyed by these names under `groups`. Repeat the parameter to ask for several; omit it for all of them.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only payments charged by this account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*whopsdk.SummaryPaymentsRequestStatusesItem` — Only payments in any of these lifecycle states. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**substatuses:** `*whopsdk.SummaryPaymentsRequestSubstatusesItem` — Only payments whose `substatus` is any of these. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**billingReasons:** `*whopsdk.SummaryPaymentsRequestBillingReasonsItem` — Only payments charged for any of these reasons. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**currencies:** `*string` — Only payments presented in any of these three-letter currencies. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**minAmount:** `*float64` — Only payments charged at least this amount, after discounts and including tax, in the payment's presentment currency. Where tax is added on top (`tax.behavior` is `exclusive`), that includes the tax. A failed payment that charged nothing counts as 0. Inclusive and compared to the cent.
    
</dd>
</dl>

<dl>
<dd>

**maxAmount:** `*float64` — Only payments charged at most this amount, measured like `min_amount`: after discounts and including tax. Inclusive and compared to the cent. Must not be less than `min_amount`.
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `*string` — Only payments priced by any of these variants, each prefixed `plan_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only payments for any of these products, each prefixed `prod_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethods:** `*whopsdk.SummaryPaymentsRequestPaymentMethodsItem` — Only payments paid with any of these methods. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**trackingStates:** `*whopsdk.SummaryPaymentsRequestTrackingStatesItem` — Only payments in any of these tracking states. Requires `account_id` and the shipment:basic:read permission.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only payments created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only payments created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**refundedAfter:** `*time.Time` — Only payments refunded after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**refundedBefore:** `*time.Time` — Only payments refunded before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertedAfter:** `*time.Time` — Only payments with a dispute alert after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertedBefore:** `*time.Time` — Only payments with a dispute alert before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeCreatedAfter:** `*time.Time` — Only payments with a dispute opened after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**disputeCreatedBefore:** `*time.Time` — Only payments with a dispute opened before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search payments by payment ID, dispute ID, user ID, membership ID, user email, name, or username.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — Only for searches: with `query`, also search the account's subaccounts. Requires `account_id` and `query`, and is a 400 without either; it never lists subaccounts' payments on its own. Matches on payment, dispute, user or membership ID, buyer email, or a card's first 6 or 8 digits and last 4 separated by a space or dash (`424242 4242`). Free-text queries such as a name search only the named account. Subaccounts' payments are returned only for subaccounts you can read payments on.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Retrieve(ID) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns one payment, including every purchased line item with its quantity and subtotal. Related records are ids — resolve a variant, membership, member or shipment on its own endpoint, and list this payment's refunds, disputes or Resolution Center cases with `?payment_id=`. A buyer can retrieve their own payment with a user credential; it leaves out the account's side of the payment, as the list does.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePaymentsRequest{
    ID: "id",
}
client.Payments.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Update(ID, request) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a payment's `shipping_address`, `return_url` or `line_items`. On a paid payment with a shipping address, a line can move to another variant of the same product at the same price. The charge doesn't change. The shipping address and lines can change only in the 30 minutes after the membership's first paid payment.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdatePaymentsRequest{
    ID: "id",
}
client.Payments.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment, prefixed `pay_`.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*whopsdk.UpdatePaymentsRequestLineItemsItem` — The payment's line items. Send every line already on the payment back by `id`. On a paid payment that isn't `card_present`, `variant_id` moves a line to another variant of the same product. The payment must have a `shipping_address`. Lines can change only in the 30 minutes after the membership's first paid payment, or after this payment when it has no membership. The new variant must be one-time. It must have the same `initial_price`, `currency`, `application_fee_amount`, `tax_type` and `expiration_days` as the line's variant. When the payment has a promo code, the promo code must apply to both variants or to neither of them. The line keeps the amounts it was charged. The new variant gives up stock for the line's quantity, and the old variant gets that stock back. The membership's items move to the new variant too. A paid payment can't add or remove lines. A paid payment with a refund, a dispute or a shipment can't change its lines. A `card_present` payment taken in the US in USD adds lines with `variant` after the card is read. On an open payment, update within 30 seconds of the card read, before the reader confirms it. On a `capture: false` payment, update before you capture it for the new `total`. Added lines can be kept by `id`, added with `variant`, or removed by leaving them out. Added lines aren't taxed.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step. An absolute https URL without credentials, at most 2,048 characters. Only for payments created with a `confirmation_token`, and only until the buyer has returned. Omit it to leave it unchanged.
    
</dd>
</dl>

<dl>
<dd>

**shippingAddress:** `*whopsdk.UpdatePaymentsRequestShippingAddress` — The complete new shipping address. It replaces the current address as a whole and is never merged with it. Send every field the address should have, including the ones that are not changing. Any field you leave out is cleared: sending only `city` leaves an address with nothing but a city. Pass null to remove the address, or omit `shipping_address` to leave it unchanged. It cannot change once a shipment exists for the payment. It can change only in the 30 minutes after the membership's first paid payment, or after this payment when it has no membership.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.AttachBuyer(ID, request) -> *whopsdk.PaymentStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Attaches the buyer's email address to an in-person payment after the card was tapped. When the payment is `paid`, Whop sends its order confirmation email to the buyer. When the email belongs to a Whop account, the payment and any membership move to that account. Otherwise the anonymous in-person customer takes the email, and a membership sends its `membership.activated` webhook again. The request is refused for a payment taken online, and for a payment that the buyer's card already linked to their Whop account. A retry with the same `Idempotency-Key` returns the first response. A retry with a new key sends the email again.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AttachBuyerPaymentsRequest{
    ID: "id",
}
client.Payments.AttachBuyer(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — The buyer's email address, as the buyer gave it at the point of sale.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Capture(ID, request) -> *whopsdk.PaymentStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Captures a card payment created with `capture: false` for its `total`. The payment must still be in `requires_capture` before `capture_expires_at`. An in-person payment's total can move away from its authorized amount when its line items change after the card was authorized. Above it, Whop captures the difference where the payment processor allows it for the merchant's category. Otherwise Whop raises the authorization first, and the card can decline that. Capturing more or less than the authorized amount is off by default. Contact Whop support to turn it on for your account. Multiple captures are not supported.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CapturePaymentsRequest{
    ID: "id",
}
client.Payments.Capture(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payment.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*float64` — The amount to capture, in the payment's currency. It must equal the payment's `total`, and defaults to it. The total moves away from the authorized amount only when a `card_present` payment's line items change after the card was authorized.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Keys and values added to the payment's `metadata` once it is captured, such as the file of the buyer's signature. Only for an in-person payment created with `capture: false`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.ListFees(ID) -> *whopsdk.ListFeesPaymentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the fee breakdown of one payment — Whop's fee, processing, affiliate and other lines — each in the currency it was collected in and converted to the payment's settlement currency. The list is complete in one page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListFeesPaymentsRequest{
    ID: "id",
}
client.Payments.ListFees(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment whose fees to list, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.GeneratePdf(ID) -> *whopsdk.PaymentPdf</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates the payment's receipt (invoice) as a PDF and returns a short-lived link to download it. Each call generates a new file and link, so this endpoint does not replay `Idempotency-Key` responses.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.GeneratePdfPaymentsRequest{
    ID: "id",
}
client.Payments.GeneratePdf(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment whose receipt to generate, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Refund(ID, request) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Refunds all or part of a payment through the processor that charged it, and updates its membership to match. The buyer is emailed, the affiliate commission on the payment is clawed back, and any open Resolution Center case on the payment is closed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RefundPaymentsRequest{
    ID: "id",
}
client.Payments.Refund(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment to refund, prefixed `pay_`.
    
</dd>
</dl>

<dl>
<dd>

**destinationWallet:** `*string` — The buyer's Solana wallet address, for a crypto payment only. A crypto payment is refunded to the wallet it came from when that wallet is known. When it is not known, the refund is refused until you send this address. The refund then goes to this address as USDC on Solana and cannot be reversed. Not accepted for any other payment.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Your own key-value data to attach to the refund, returned on it and on its `refund.created` and `refund.updated` webhooks. At most 50 keys; keys up to 100 characters and values up to 500.
    
</dd>
</dl>

<dl>
<dd>

**partialAmount:** `*float64` — The amount to refund, stated in this payment's `currency` like every other amount on it. When the buyer was billed in a different currency, it is converted at the payment's own exchange rate before the refund is issued. An amount that covers everything still refundable refunds the rest of the payment — omit it to refund the rest without having to work out what that is.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Retry(ID) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Charges an unpaid payment again with its original payment method and variant. A payment can typically be retried once, and only while its membership is active, trialing or past due, or when it is a membership's failed first payment.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetryPaymentsRequest{
    ID: "id",
}
client.Payments.Retry(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment to retry, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Void(ID) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Voids or cancels an eligible payment. The request is rejected if the payment is no longer eligible. Some processors confirm the release of a card authorization asynchronously: the payment is then returned still `authorized`, and a `payment.canceled` webhook follows once the hold is released. An in-person payment that the reader has not collected needs only `payment:charge`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.VoidPaymentsRequest{
    ID: "id",
}
client.Payments.Void(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The payment to void, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.Resume(PaymentID, request) -> *whopsdk.PaymentStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Charges the saved card again, with the buyer present, for a payment their bank declined until they authenticate (such as with 3DS). Retrieve the payment afterward to get the bank's challenge from `next_action`; once the buyer completes it, they land on `return_url`, or on Whop's hosted verification page if none was given. Only the buyer can call this, with the payment's `client_secret` in the body, an OAuth token for their own account with the `member:payment_methods:use` scope, or the token from a verified `payment` session intent. An API key gets a `403`. Has no effect on a payment that is not waiting on authentication.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ResumePaymentsRequest{
    PaymentID: "payment_id",
}
client.Payments.Resume(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**paymentID:** `string` — The unique identifier of the payment.
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The payment's own `client_secret`, for a buyer without a token.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step. Must be an absolute https URL without credentials (http is allowed for localhost), at most 2,048 characters. Defaults to Whop's hosted verification page. Ignored when the payment is not waiting on authentication.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.UpdateReturnURL(PaymentID, request) -> *whopsdk.PaymentStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes where the buyer lands after completing an off-site step, up until they return. Accepts either a secret key or the payment's own `client_secret` in the body, so the surface that knows the final destination can set it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateReturnURLPaymentsRequest{
    PaymentID: "payment_id",
    ReturnURL: "https://shinetime.example/checkout/thanks",
}
client.Payments.UpdateReturnURL(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**paymentID:** `string` — The unique identifier of the payment.
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The payment's own `client_secret`, for a caller without a secret key.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `string` — Where the buyer continues after completing an off-site step. Must be an absolute https URL without credentials (http is allowed for localhost), at most 2,048 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payments.RetrieveStatus(PaymentID) -> *whopsdk.PaymentStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves how far a payment has got and what the buyer must do next, if anything. A payment is collected in the background, so poll this rather than reading the create response. Accepts either a secret key or the payment's own `client_secret` as a query parameter, so the surface collecting the payment can poll it directly.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveStatusPaymentsRequest{
    PaymentID: "payment_id",
}
client.Payments.RetrieveStatus(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**paymentID:** `string` — The unique identifier of the payment.
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The payment's own `client_secret`, for a caller without a secret key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## PayoutAccounts
<details><summary><code>client.PayoutAccounts.Retrieve(ID) -> *whopsdk.PayoutAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing payout account.

Required permissions:
 - `payout:account:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePayoutAccountsRequest{
    ID: "poact_xxxxxxxxxxxx",
}
client.PayoutAccounts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payout account to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## PayoutMethods
<details><summary><code>client.PayoutMethods.ListPayoutMethod() -> *whopsdk.ListPayoutMethodResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the active payout methods configured for an account, newest first.

Required permissions:
 - `payout:destination:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPayoutMethodRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.PayoutMethods.ListPayoutMethod(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The unique identifier of the company to list payout methods for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PayoutMethods.RetrievePayoutMethod(ID) -> *whopsdk.PayoutMethod</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing payout method.

Required permissions:
 - `payout:destination:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePayoutMethodRequest{
    ID: "potk_xxxxxxxxxxxxx",
}
client.PayoutMethods.RetrievePayoutMethod(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the payout method to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payouts
<details><summary><code>client.Payouts.List() -> *whopsdk.ListPayoutsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's or user's payouts, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPayoutsRequest{}
client.Payouts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID (a biz_ identifier). Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Optional currency code filter, for example `usd`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPayoutsRequestStatus` — Filter to payouts whose `status` reads this word, matching exactly what this version displays — `reversed` finds settled payouts the bank later returned. Requires Api-Version-Date 2026-08-21 or later.
    
</dd>
</dl>

<dl>
<dd>

**source:** `*whopsdk.ListPayoutsRequestSource` — Filter by how the payout was created. A payout with no recorded source never matches.
    
</dd>
</dl>

<dl>
<dd>

**payoutMethodID:** `*string` — Filter to payouts sent to one saved payout method (a pytk_ identifier). An unknown id matches nothing.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only payouts created before this ISO 8601 time (exclusive).
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only payouts created at or after this ISO 8601 time (inclusive).
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Create(request) -> *whopsdk.CreatePayoutsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends money from an account or user balance to a saved payout method for that owner. First create a quote with POST /payouts/quotes, then submit its quote_token with the same payout details before it expires.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePayoutsRequest{
    Amount: 50,
    PayoutMethodID: "potk_xxxxxxxxxxxxxx",
    QuoteToken: "signed-payout-quote",
}
client.Payouts.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account to pay out from, prefixed `biz_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**acknowledgeBankWarning:** `*bool` — Set to `true` to continue when the destination bank could not confirm the payout method account holder's name, or `false` to have the payout refused in that case so the account holder can correct the name or link their bank first. Omitting the field skips the warning gate — a client that cannot show the warning keeps its pre-gate behavior.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `float64` — The amount to pay out in the specified currency.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The currency to pay out. Balances are held per currency and the payout draws only from the balance in this currency, so match the currency the funds arrived in — for example `cad` for an account funded by CAD transfers. When omitted, uses `usd` if that balance can cover a withdrawal, otherwise the account's only other funded currency.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Key-value data to attach to the payout, echoed on every read and in webhook payloads. At most 50 keys, key names up to 40 characters, string values up to 500 characters. Never store secrets or regulated personal data here — webhook bodies are retained for delivery inspection.
    
</dd>
</dl>

<dl>
<dd>

**notes:** `*string` — Free-form notes to attach to the payout, with a maximum of 255 characters. Omit or pass `null` for no notes.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — A saved card of the account, prefixed `payt_`, to charge for this payout instead of paying from the balance. Requires a `quote_token` from `POST /payouts/quotes` made with the same card and `amount`. Only for business accounts paying a saved recipient in `usd` at `standard` speed. The payout is returned under the card payment's `pay_` id until it is submitted, then `GET /payouts/{id}` returns the submitted payout.
    
</dd>
</dl>

<dl>
<dd>

**payoutMethodID:** `string` — The saved payout method to deliver to (a potk_ identifier), or `default`. Pass `default` to use the account's default payout method. It must match the method the `quote_token` was quoted for.
    
</dd>
</dl>

<dl>
<dd>

**platformCoversFees:** `*bool` — Whether the parent platform covers the payout fee instead of the account being paid out. Omit to use the platform's configured fee coverage policy; pass `false` to opt out of it. `true` is only accepted for accounts that belong to a platform, and requires the platform's policy to cover this payout method's category or a caller authorized to manage the platform's child account fees.
    
</dd>
</dl>

<dl>
<dd>

**quoteToken:** `string` — Required server-signed token from POST /payouts/quotes, matching this payout's owner, method, amount, currency and speed. Submit before expiry. For an uncertain payout, retry with the original token and Idempotency-Key to recover the existing payout.
    
</dd>
</dl>

<dl>
<dd>

**speed:** `*whopsdk.CreatePayoutsRequestSpeed` — How fast the funds should arrive. `instant` is only accepted when the account and payout method are eligible; otherwise the payout is rejected.
    
</dd>
</dl>

<dl>
<dd>

**statementDescriptor:** `*string` — Payment description sent with the payout, such as an invoice number or what it pays for. Must be 5-80 printable ASCII characters (letters, digits, spaces and punctuation); Whop sends it in upper case. Not all countries and banks show it on the recipient's statement, and it is not the sender name. Set this value when creating the quote; the payout request may omit it but cannot add or change it.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — User to pay out from, prefixed `user_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.CreateQuote(request) -> *whopsdk.CreateQuotePayoutsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a short-lived, provider-backed quote of a payout's fee, exchange rate, and destination amount. No funds move until you submit the returned `quote_token` to `POST /payouts`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateQuotePayoutsRequest{
    PayoutMethodID: "potk_xxxxxxxxxxxxxx",
}
client.Payouts.CreateQuote(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account to pay out from, prefixed `biz_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*float64` — The amount to pay out in the specified currency, fees included. Provide exactly one of `amount` or `recipient_amount`.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The currency to pay out. When omitted, uses `usd` if that balance can cover a withdrawal, otherwise the account's only other funded currency.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — A saved card of the account, prefixed `payt_`, to quote paying this payout from. The quote's `amount` is the card charge, `fee` adds the estimated card fees to the payout fee, and `net_amount` is what the recipient receives. Send `recipient_amount` instead of `amount` to quote the charge that delivers a set amount.
    
</dd>
</dl>

<dl>
<dd>

**payoutMethodID:** `string` — The saved payout method to quote (a potk_ identifier), or `default` for the account's default payout method. The request fails with 400 when the account has no default.
    
</dd>
</dl>

<dl>
<dd>

**platformCoversFees:** `*bool` — Whether the parent platform covers the payout fee instead of the account being paid out.
    
</dd>
</dl>

<dl>
<dd>

**recipientAmount:** `*float64` — The amount the recipient should receive, with fees added on top. When the payout method pays out in `currency`, the quote's `destination_amount` covers it; otherwise its `net_amount` does. With `payment_method_id`, the card charge is set so the quote's `net_amount` is exactly this amount, or the quote is refused. Provide exactly one of `amount` or `recipient_amount`.
    
</dd>
</dl>

<dl>
<dd>

**speed:** `*whopsdk.CreateQuotePayoutsRequestSpeed` — How fast the funds should arrive.
    
</dd>
</dl>

<dl>
<dd>

**statementDescriptor:** `*string` — Payment description sent with the payout, such as an invoice number or what it pays for. Must be 5-80 printable ASCII characters (letters, digits, spaces and punctuation); Whop sends it in upper case. Not all countries and banks show it on the recipient's statement, and it is not the sender name. Omit or pass `null` to use the default descriptor.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — User to pay out from, prefixed `user_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Retrieve(ID) -> *whopsdk.RetrievePayoutsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a payout by its `wdrl_` ID, or by the `cofr_` conversion request ID a payout carries as `payout_request_id`. Authentication is optional: anyone with the ID can view tracking details, including notes, trace code, exchange rate, and payout request ID, while accounting fields require `payout:withdrawal:read` on the account or user that owns the payout. A supplied invalid credential returns 401.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePayoutsRequest{
    ID: "id",
}
client.Payouts.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Payout ID, prefixed `wdrl_` for a payout returned by `GET /payouts` or `cofr_` for the payout request returned by `POST /payouts`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Optional owning account ID, prefixed `biz_`. The payout ID identifies its ledger. If supplied, this must match the owner and cannot be combined with `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Optional owning user ID, prefixed `user_`. The payout ID identifies its ledger. If supplied, this must match the owner and cannot be combined with `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Cancel(ID) -> *whopsdk.CancelPayoutsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a payout before it is sent to the payout provider, or asks the provider to stop one already sent. While the payout is `in_review`, or `processing` with nothing sent yet (see `cancelable`), it is canceled and the funds, fees included, return to the balance. Once sent, the response is 202 with a `cancellation` object, and the payout reads `canceled` only if the provider confirms it stopped. A `requested` payout returns 409 until it reaches review, a payout the provider can no longer stop returns 409 with error type `not_cancelable`, and canceling an already-canceled payout returns it unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelPayoutsRequest{
    ID: "id",
}
client.Payouts.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Payout ID, prefixed `wdrl_`, or the `cofr_` payout request ID returned by `POST /payouts` — both cancel the same payout.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Owning account ID, prefixed `biz_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Owning user ID, prefixed `user_`. Provide exactly one of `account_id` or `user_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## People
<details><summary><code>client.People.List() -> *whopsdk.ListPeopleResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the people (visitors and customers) of an account: identity-linked profiles assembled from every pixel, payment, and platform event. Filter and sort them to segment an account's audience.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPeopleRequest{
    Source: []*string{
        whopsdk.String(
            "direct",
        ),
    },
    EventName: []*string{
        whopsdk.String(
            "payment.completed",
        ),
    },
}
client.People.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Optional for account API keys; required for credentials that can access multiple accounts.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search people by name, email, phone, or whop user ID (case-insensitive substring match).
    
</dd>
</dl>

<dl>
<dd>

**source:** `*string` — Only include people acquired from any of these sources — canonical paths (whop:<campaign>:<group>:<ad>, ext:<platform>:..., referrer:<domain>, direct, other), exact or with a trailing :* prefix. The same vocabulary the events / people metrics use.
    
</dd>
</dl>

<dl>
<dd>

**attributionModel:** `*whopsdk.ListPeopleRequestAttributionModel` — Attribution model the source filter matches against (defaults to last_touch).
    
</dd>
</dl>

<dl>
<dd>

**eventName:** `*string` — Only include people who fired any of these events, e.g. payment.completed or page.checkout.view.
    
</dd>
</dl>

<dl>
<dd>

**customEvent:** `*string` — Only include people who fired this custom pixel event.
    
</dd>
</dl>

<dl>
<dd>

**eventWithinDays:** `*int` — Match activity within a rolling number of days. Cannot be combined with event_from/event_to.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*time.Time` — Inclusive activity-window start. Alias for event_from.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*time.Time` — Inclusive activity-window end. Alias for event_to.
    
</dd>
</dl>

<dl>
<dd>

**eventFrom:** `*time.Time` — The inclusive start of the matching activity window.
    
</dd>
</dl>

<dl>
<dd>

**eventTo:** `*time.Time` — The inclusive end of the matching activity window, for both stats drilldowns and saved audiences.
    
</dd>
</dl>

<dl>
<dd>

**audienceID:** `*string` — Only include people in this audience. An audience that keeps itself up to date resolves to the People filters that define it, so this always reflects who matches now; uploaded lists and point-in-time snapshots match their recorded members.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only include the person linked to this whop user ID.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Only include the person linked to this email address.
    
</dd>
</dl>

<dl>
<dd>

**phone:** `*string` — Only include the person linked to this phone number.
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — Only include people with activity from this ISO 3166-1 alpha-2 country code.
    
</dd>
</dl>

<dl>
<dd>

**hasPurchased:** `*bool` — true for customers only, false for people who have never purchased.
    
</dd>
</dl>

<dl>
<dd>

**contactable:** `*bool` — true for people who have an email address or phone number — the ones an ad platform can match.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenWithinDays:** `*int` — Only include people first seen within this many days, as a rolling window.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenWithinDays:** `*int` — Only include people last seen within this many days, as a rolling window.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenAfter:** `*time.Time` — Only include people first seen at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenBefore:** `*time.Time` — Only include people first seen before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenAfter:** `*time.Time` — Only include people last seen at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenBefore:** `*time.Time` — Only include people last seen before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**ltvGt:** `*float64` — Select people whose lifetime ltv is greater than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**ltvGte:** `*float64` — Select people whose lifetime ltv is at least this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**ltvLt:** `*float64` — Select people whose lifetime ltv is less than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**ltvLte:** `*float64` — Select people whose lifetime ltv is at most this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**aovGt:** `*float64` — Select people whose lifetime aov is greater than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**aovGte:** `*float64` — Select people whose lifetime aov is at least this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**aovLt:** `*float64` — Select people whose lifetime aov is less than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**aovLte:** `*float64` — Select people whose lifetime aov is at most this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGt:** `*float64` — Select people whose lifetime purchase_count is greater than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGte:** `*float64` — Select people whose lifetime purchase_count is at least this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLt:** `*float64` — Select people whose lifetime purchase_count is less than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLte:** `*float64` — Select people whose lifetime purchase_count is at most this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGt:** `*float64` — Select people whose lifetime event_count is greater than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGte:** `*float64` — Select people whose lifetime event_count is at least this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLt:** `*float64` — Select people whose lifetime event_count is less than this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLte:** `*float64` — Select people whose lifetime event_count is at most this value. LTV and AOV are in USD.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPeopleRequestOrder` — Column to sort by. Defaults to last_seen_at.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPeopleRequestDirection` — Sort direction. Defaults to desc.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.People.Retrieve(ID) -> *whopsdk.RetrievePeopleResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves one person for an account, looked up by person ID, user ID, email address, or phone number.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePeopleRequest{
    ID: "id",
}
client.People.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The person ID (prefixed `prsn_`), user ID (prefixed `user_`), email address, or phone number to look up. A merged person resolves to the surviving profile.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Optional for account API keys; required for credentials that can access multiple accounts.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Permissions
<details><summary><code>client.Permissions.List() -> *whopsdk.ListPermissionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists permission actions and whether the calling credential is granted each one for a resource. Answers for whichever identity authenticated the request — a user session, an OAuth token, or an account or app API key — so it never describes who else can reach the resource.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPermissionsRequest{
    ResourceID: "resource_id",
}
client.Permissions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resourceID:** `string` — Tag of the resource to check against: an account (`biz_`), product (`prod_`), experience (`exp_`), or app (`app_`). A resource the credential cannot see is reported as granted nothing rather than as an error.
    
</dd>
</dl>

<dl>
<dd>

**actions:** `*string` — Comma-separated permission actions to check, for example `stats:read,payment:basic:read`. Every action is returned when omitted.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Plans
<details><summary><code>client.Plans.List() -> *whopsdk.ListPlansResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. List variants with `GET /variants` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPlansRequest{}
client.Plans.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPlansRequestDirection` 
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPlansRequestOrder` 
    
</dd>
</dl>

<dl>
<dd>

**releaseMethods:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**visibilities:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingTypes:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.Create(request) -> *whopsdk.Plan</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Create variants with `POST /variants` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePlansRequest{}
client.Plans.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**adaptivePricingEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleQuantity:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**attributes:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**billingPeriod:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**billingType:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountIntervals:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountPercentage:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutStyling:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customFields:** `[]*whopsdk.CreatePlansRequestCustomFieldsItem` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**expirationDays:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**image:** `*whopsdk.CreatePlansRequestImage` 
    
</dd>
</dl>

<dl>
<dd>

**initialPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**internalNotes:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**offerCancelDiscount:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**overrideTaxType:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.CreatePlansRequestPaymentMethodConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**releaseMethod:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**renewalPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**splitPayRequiredPayments:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**stock:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.CreatePlansRequestThreeDsLevel` 
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialPeriodDays:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**unlimitedStock:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.Retrieve(ID) -> *whopsdk.Plan</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Retrieve variants with `GET /variants/{id}` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePlansRequest{
    ID: "id",
}
client.Plans.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.Delete(ID) -> *whopsdk.DeletePlansResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Delete variants with `DELETE /variants/{id}` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeletePlansRequest{
    ID: "id",
}
client.Plans.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.Update(ID, request) -> *whopsdk.Plan</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Update variants with `PATCH /variants/{id}` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdatePlansRequest{
    ID: "id",
}
client.Plans.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**adaptivePricingEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleQuantity:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**attributes:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**billingPeriod:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountIntervals:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountPercentage:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutStyling:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customFields:** `[]*whopsdk.UpdatePlansRequestCustomFieldsItem` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**expirationDays:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**image:** `*whopsdk.UpdatePlansRequestImage` 
    
</dd>
</dl>

<dl>
<dd>

**initialPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**internalNotes:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**offerCancelDiscount:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**overrideTaxType:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.UpdatePlansRequestPaymentMethodConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**releaseMethod:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**renewalPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**splitPayRequiredPayments:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**stock:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**strikeThroughInitialPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**strikeThroughRenewalPrice:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.UpdatePlansRequestThreeDsLevel` 
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialPeriodDays:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**unlimitedStock:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CalculateTax(ID, request) -> *whopsdk.CalculateTaxPlansResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Quote tax with `POST /payment_quotes` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CalculateTaxPlansRequest{
    ID: "id",
}
client.Plans.CalculateTax(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**address:** `*whopsdk.CalculateTaxPlansRequestAddress` 
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**taxIDs:** `[]*whopsdk.CalculateTaxPlansRequestTaxIDsItem` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Product Affiliates
<details><summary><code>client.ProductAffiliates.List() -> *whopsdk.ListProductAffiliatesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists affiliate enrollments for an account's products, newest first, including affiliates who have not made a referral. Requires `affiliate:basic:read` on the account. Email addresses and email search also require `member:email:read`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListProductAffiliatesRequest{
    AccountID: "account_id",
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxxx",
        ),
    },
}
client.ProductAffiliates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account whose product affiliates are listed (`biz_` tag).
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Matches the start of the affiliate's username or of any word in their name, or their exact email (with `member:email:read`).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListProductAffiliatesRequestStatus` — Only product affiliates with this status.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only product affiliates of these products.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only signups at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only signups before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Products
<details><summary><code>client.Products.List() -> *whopsdk.ListProductsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's products, or searches the public marketplace when you omit `account_id`. Without the `access_pass:basic:read` permission on the account, including when signed out, the list holds only the products its store page lists.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListProductsRequest{
    Visibilities: []*string{
        whopsdk.String(
            "visible",
        ),
    },
    AccessPassTypes: []*string{
        whopsdk.String(
            "regular",
        ),
    },
}
client.Products.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Account to list products for, prefixed `biz_`. Without the `access_pass:basic:read` permission on it, only the products its store page lists are returned. Omit to search the public marketplace.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Filters products by text. The public marketplace list searches product title, account name, headline and description, ranking products that match every word first and the closest partial matches after them; an account's own list is a plain substring match over title, headline and description. Omit to browse by recency.
    
</dd>
</dl>

<dl>
<dd>

**marketplaceCategoryRoute:** `*string` — Only return marketplace products assigned to this category route, such as `trading`.
    
</dd>
</dl>

<dl>
<dd>

**billingTypes:** `*whopsdk.ListProductsRequestBillingTypesItem` — Filter to products with a buyable variant of these billing models, such as `one_time` or `renewal`. On an account list, needs the `access_pass:basic:read` permission.
    
</dd>
</dl>

<dl>
<dd>

**priceMinimum:** `*float64` — Only return products whose advertised buyable variant has a displayed price of at least this amount. Recurring variants use renewal price. On an account list, needs the `access_pass:basic:read` permission.
    
</dd>
</dl>

<dl>
<dd>

**priceMaximum:** `*float64` — Only return products whose advertised buyable variant has a displayed price of at most this amount. Recurring variants use renewal price. On an account list, needs the `access_pass:basic:read` permission.
    
</dd>
</dl>

<dl>
<dd>

**visibilities:** `*string` — Filter to only products matching these visibility states. Ignored on the public marketplace list, which only returns visible products. Without the `access_pass:basic:read` permission on the account, only `visible` matches anything.
    
</dd>
</dl>

<dl>
<dd>

**accessPassTypes:** `*string` — Filter to only products matching these types.
    
</dd>
</dl>

<dl>
<dd>

**labels:** `*string` — Filter to only products carrying all of these labels. Labels are matched lowercased.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListProductsRequestDirection` — The sort direction for results. Defaults to descending.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListProductsRequestOrder` — Field to sort results by. Account lists default to `created_at`, and `position` with `direction` `asc` matches the order the store page shows. Without the `access_pass:basic:read` permission, an account list sorts only by `created_at` or `position`. Marketplace lists default to `discoverable_at`, accept only `created_at` or `discoverable_at`, and can't be combined with `query`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return products created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return products created before this ISO 8601 timestamp.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Create(request) -> *whopsdk.Product</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new product for an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateProductsRequest{
    Dimensions: &whopsdk.CreateProductsRequestDimensions{
        Height: 2,
        Length: 6.5,
        Unit: whopsdk.CreateProductsRequestDimensionsUnitIn,
        Width: 4,
    },
    Title: "Detailing brush",
    Weight: &whopsdk.CreateProductsRequestWeight{
        Unit: whopsdk.CreateProductsRequestWeightUnitOz,
        Value: 8,
    },
}
client.Products.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account to create this product for.
    
</dd>
</dl>

<dl>
<dd>

**collectShippingAddress:** `*bool` — Whether to collect a shipping address at checkout.
    
</dd>
</dl>

<dl>
<dd>

**customCta:** `*whopsdk.CreateProductsRequestCustomCta` — The call-to-action button label.
    
</dd>
</dl>

<dl>
<dd>

**customCtaURL:** `*string` — A URL the call-to-action button links to.
    
</dd>
</dl>

<dl>
<dd>

**customStatementDescriptor:** `*string` — Custom bank statement descriptor. Must start with WHOP*.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A written description displayed on the product page. Maximum 1,500 characters.
    
</dd>
</dl>

<dl>
<dd>

**dimensions:** `*whopsdk.CreateProductsRequestDimensions` — Dimensions of one item, excluding packaging. Replaces all dimensions. Send `null` to clear them.
    
</dd>
</dl>

<dl>
<dd>

**galleryImages:** `[]*whopsdk.CreateProductsRequestGalleryImagesItem` — Images or videos displayed in the product gallery, in display order. Replaces the existing gallery. Send an empty array to clear it; omit or pass null to leave it unchanged. A banner image does not populate the gallery.
    
</dd>
</dl>

<dl>
<dd>

**globalAffiliatePercentage:** `*float64` — The commission rate affiliates earn.
    
</dd>
</dl>

<dl>
<dd>

**globalAffiliateStatus:** `*whopsdk.CreateProductsRequestGlobalAffiliateStatus` — The enrollment status in the global affiliate program.
    
</dd>
</dl>

<dl>
<dd>

**headline:** `*string` — A short marketing headline for the product page. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**labels:** `[]string` — Labels used to group products into collections. Stored lowercased and de-duplicated. Maximum 20 labels, 50 characters each.
    
</dd>
</dl>

<dl>
<dd>

**memberAffiliatePercentage:** `*float64` — The commission rate members earn.
    
</dd>
</dl>

<dl>
<dd>

**memberAffiliateStatus:** `*whopsdk.CreateProductsRequestMemberAffiliateStatus` — The enrollment status in the member affiliate program.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value pairs to store on the product.
    
</dd>
</dl>

<dl>
<dd>

**productTaxCodeID:** `*string` — Tax code ID, prefixed `ptc_`, or a tax code such as `SOFTWARE_B2B`. Whop uses it only on direct sales when the account's `tax_remitted_by` is `self`. Send `null` to remove the code. See [Product Tax Codes](/api-reference/products/tax-codes).
    
</dd>
</dl>

<dl>
<dd>

**redirectPurchaseURL:** `*string` — A URL to redirect the customer to after purchase.
    
</dd>
</dl>

<dl>
<dd>

**route:** `*string` — The URL slug for the product's public link.
    
</dd>
</dl>

<dl>
<dd>

**sendWelcomeMessage:** `*bool` — Deprecated: use `/api/v1/automations` to welcome new members. Whether to send an automated welcome message in a support chat when a user joins this product.
    
</dd>
</dl>

<dl>
<dd>

**taxCategory:** `*whopsdk.CreateProductsRequestTaxCategory` — Category of what the product sells. Whop uses it to choose the tax code of the product. On direct sales when the account's `tax_remitted_by` is `self`, a tax code on the product or the account takes priority. See [Tax Categories](/api-reference/products/tax-categories) for the meaning of each value. If you omit it, the product has no category. A `null` value returns a `400`.
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` — The display name of the product. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` — Whether the product is visible to customers.
    
</dd>
</dl>

<dl>
<dd>

**weight:** `*whopsdk.CreateProductsRequestWeight` — Weight of one item, excluding packaging. Replaces the whole weight. Send `null` to clear it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Retrieve(ID) -> *whopsdk.Product</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a product. Requires no authentication.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveProductsRequest{
    ID: "id",
}
client.Products.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the product.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Delete(ID) -> *whopsdk.DeleteProductsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a product. Only products with no memberships, entries, reviews, or invoices can be deleted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteProductsRequest{
    ID: "id",
}
client.Products.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the product.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Update(ID, request) -> *whopsdk.Product</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an existing product.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateProductsRequest{
    ID: "id",
    Weight: &whopsdk.UpdateProductsRequestWeight{
        Unit: whopsdk.UpdateProductsRequestWeightUnitKg,
        Value: 0.25,
    },
}
client.Products.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the product.
    
</dd>
</dl>

<dl>
<dd>

**bannerImage:** `*whopsdk.UpdateProductsRequestBannerImage` — A wide image for the product, shown on the product page and on listing cards. Pass `{ id }` for an existing attachment or `{ direct_upload_id }` for a completed direct upload; `null` removes it.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A written description displayed on the product page. Maximum 1,500 characters.
    
</dd>
</dl>

<dl>
<dd>

**dimensions:** `*whopsdk.UpdateProductsRequestDimensions` — Dimensions of one item, excluding packaging. Replaces all dimensions. Send `null` to clear them.
    
</dd>
</dl>

<dl>
<dd>

**galleryImages:** `[]*whopsdk.UpdateProductsRequestGalleryImagesItem` — Images or videos displayed in the product gallery, in display order. Replaces the existing gallery. Send an empty array to clear it; omit or pass null to leave it unchanged. A banner image does not populate the gallery.
    
</dd>
</dl>

<dl>
<dd>

**headline:** `*string` — A short marketing headline for the product page. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**labels:** `[]string` — Labels used to group products into collections. Replaces the existing labels. Send an empty array to clear them.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value pairs to store on the product.
    
</dd>
</dl>

<dl>
<dd>

**productTaxCodeID:** `*string` — Tax code ID, prefixed `ptc_`, or a tax code such as `SOFTWARE_B2B`. Whop uses it only on direct sales when the account's `tax_remitted_by` is `self`. Send `null` to remove the code. See [Product Tax Codes](/api-reference/products/tax-codes).
    
</dd>
</dl>

<dl>
<dd>

**sendWelcomeMessage:** `*bool` — Deprecated: use `/api/v1/automations` to welcome new members. Whether to send an automated welcome message in a support chat when a user joins this product.
    
</dd>
</dl>

<dl>
<dd>

**taxCategory:** `*whopsdk.UpdateProductsRequestTaxCategory` — Category of what the product sells. Whop uses it to choose the tax code of the product. On direct sales when the account's `tax_remitted_by` is `self`, a tax code on the product or the account takes priority. See [Tax Categories](/api-reference/products/tax-categories) for the meaning of each value. You cannot remove a category after you set it. A `null` value returns a `400`. If Whop set the category, an update that sends a different category returns a `409` with the code `tax_category_set_by_whop`.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the product. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` — Whether the product is visible to customers.
    
</dd>
</dl>

<dl>
<dd>

**weight:** `*whopsdk.UpdateProductsRequestWeight` — Weight of one item, excluding packaging. Replaces the whole weight. Send `null` to clear it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Publish(ID) -> *whopsdk.Product</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submits an App Store app's product for review. The product moves to `pending_review`; a Whop reviewer approves it before it goes live. Other products can no longer be listed on the whop.com marketplace, so the request fails with `discover_listing_discontinued`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.PublishProductsRequest{
    ID: "id",
}
client.Products.Publish(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the product, prefixed `prod_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Unpublish(ID) -> *whopsdk.Product</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes a product from the whop.com marketplace. The product moves to `not_available`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UnpublishProductsRequest{
    ID: "id",
}
client.Products.Unpublish(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the product, prefixed `prod_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Promo Codes
<details><summary><code>client.PromoCodes.List() -> *whopsdk.ListPromoCodesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's promo codes.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListPromoCodesRequest{
    AccountID: "account_id",
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxxx",
        ),
    },
    VariantIDs: []*string{
        whopsdk.String(
            "plan_xxxxxxxxxxxxxx",
        ),
    },
}
client.PromoCodes.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account whose promo codes are listed (`biz_` tag).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListPromoCodesRequestStatus` — Promo-code status. `expired` groups inactive and archived codes.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only promo codes scoped to these product IDs.
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `*string` — Only promo codes scoped to these variant IDs.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only promo codes created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only promo codes created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListPromoCodesRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListPromoCodesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PromoCodes.Create(request) -> *whopsdk.PromoCode</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a promo code for an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreatePromoCodesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    AmountOff: 25,
    Code: "AFFILIATE25",
    PromoType: whopsdk.CreatePromoCodesRequestPromoTypePercentage,
}
client.PromoCodes.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**amountOff:** `float64` — The discount. For `percentage`, a whole percent from 1 to 100 (25 means 25% off). Responses return it as a fraction, 0.25. For `flat_amount`, an amount in `base_currency` units, such as dollars (5 means $5.00).
    
</dd>
</dl>

<dl>
<dd>

**baseCurrency:** `*whopsdk.CreatePromoCodesRequestBaseCurrency` — Defaults to the currency of the account's country, or `usd`.
    
</dd>
</dl>

<dl>
<dd>

**churnedUsersOnly:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**code:** `string` — The code customers enter at checkout. Stored lowercase.
    
</dd>
</dl>

<dl>
<dd>

**existingMembershipsOnly:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**newUsersOnly:** `*bool` — Defaults to false.
    
</dd>
</dl>

<dl>
<dd>

**onePerCustomer:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**promoDurationMonths:** `*int` — How many billing cycles the discount applies to: 0 for every payment, 1 for the first payment only, N to cover the first N payments. Defaults to 0.
    
</dd>
</dl>

<dl>
<dd>

**promoType:** `whopsdk.CreatePromoCodesRequestPromoType` 
    
</dd>
</dl>

<dl>
<dd>

**stock:** `*int` — How many times the code can be used. Required unless `unlimited_stock` is true.
    
</dd>
</dl>

<dl>
<dd>

**unlimitedStock:** `*bool` — Allow unlimited uses. When false or omitted, `stock` is required.
    
</dd>
</dl>

<dl>
<dd>

**variantIDs:** `[]string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PromoCodes.Retrieve(ID) -> *whopsdk.PromoCode</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a promo code by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrievePromoCodesRequest{
    ID: "id",
}
client.PromoCodes.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Promo code ID (`promo_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PromoCodes.Delete(ID) -> *whopsdk.DeletePromoCodesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Archives a promo code so it cannot be used in future checkouts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeletePromoCodesRequest{
    ID: "id",
}
client.PromoCodes.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Promo code ID (`promo_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PromoCodes.Activate(ID) -> *whopsdk.PromoCode</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Turns an inactive promo code back on so it can be redeemed at checkout.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ActivatePromoCodesRequest{
    ID: "id",
}
client.PromoCodes.Activate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Promo code ID (`promo_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.PromoCodes.Deactivate(ID) -> *whopsdk.PromoCode</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Turns off an active promo code so it can no longer be redeemed at checkout.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeactivatePromoCodesRequest{
    ID: "id",
}
client.PromoCodes.Deactivate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Promo code ID (`promo_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Reactions
<details><summary><code>client.Reactions.List() -> *whopsdk.ListReactionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of emoji reactions on a specific message or forum post, sorted by most recent.

Required permissions (one of):
 - `chat:read`
 - `dms:read`
 - `forum:read`
 - `livestream:chat:read`
 - `support_chat:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListReactionsRequest{
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
    ResourceID: "resource_id",
}
client.Reactions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `string` — The unique identifier of the message or forum post to list reactions for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Reactions.Create(request) -> *whopsdk.Reaction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add an emoji reaction or poll vote to a message or forum post. In forums, the reaction is always a like.

Required permissions (one of):
 - `chat:read`
 - `dms:read`
 - `forum:read`
 - `livestream:chat:read`
 - `support_chat:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateReactionsRequest{
    ResourceID: "resource_id",
}
client.Reactions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**emoji:** `*string` — The emoji to react with, in shortcode or unicode format. For example, ':heart:' or a unicode emoji. Ignored in forums where reactions are always likes.
    
</dd>
</dl>

<dl>
<dd>

**pollOptionID:** `*string` — The unique identifier of a poll option to vote for. Only valid when the target message or post contains a poll.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `string` — The unique identifier of the message or forum post to react to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Reactions.Retrieve(ID) -> *whopsdk.Reaction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing reaction.

Required permissions (one of):
 - `chat:read`
 - `dms:read`
 - `forum:read`
 - `livestream:chat:read`
 - `support_chat:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveReactionsRequest{
    ID: "reac_xxxxxxxxxxxxxxxxxxxxxx",
}
client.Reactions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the reaction to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Reactions.Delete(ID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove an emoji reaction from a message or forum post. Only the reaction author or a channel admin can remove a reaction.

Required permissions (one of):
 - `chat:read`
 - `dms:read`
 - `forum:read`
 - `livestream:chat:read`
 - `support_chat:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteReactionsRequest{
    ID: "reac_xxxxxxxxxxxxxxxxxxxxxx",
}
client.Reactions.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the reaction to remove, or the identifier of the message or forum post to remove a reaction from. When passing a message or post ID, you must also provide the emoji argument.
    
</dd>
</dl>

<dl>
<dd>

**emoji:** `*string` — The emoji to remove, in shortcode or unicode format. For example, ':heart:' or a unicode emoji. Required when the id refers to a message or post instead of a reaction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Recommended Actions
<details><summary><code>client.RecommendedActions.List() -> *whopsdk.ListRecommendedActionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the actions Whop recommends for accounts with Economic Intelligence, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListRecommendedActionsRequest{}
client.RecommendedActions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only this account's actions, prefixed `biz_`. Without it, a user gets the actions of every account they can read that has Economic Intelligence. An account credential gets its own account.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*whopsdk.ListRecommendedActionsRequestStatusesItem` — Only actions in any of these statuses. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListRecommendedActionsRequestOrder` — Field to sort by. With `lift`, the list holds only the actions whose experiment has a result.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListRecommendedActionsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RecommendedActions.Generate(request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Dismisses all of the account's ready actions and generates new ones considering the prompt. Refused while the account has no ready action.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.GenerateRecommendedActionsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.RecommendedActions.Generate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account to generate new actions for, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `*string` — Why the account wants new actions, at most 500 characters. The new ones are generated considering it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RecommendedActions.Retrieve(ID) -> *whopsdk.RecommendedAction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves one recommended action.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveRecommendedActionsRequest{
    ID: "reca_xxxxxxxxxxxxx",
}
client.RecommendedActions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Recommended action ID, prefixed `reca_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RecommendedActions.Update(ID, request) -> *whopsdk.RecommendedAction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Edits the arguments of a `ready` action's steps before it runs. Send the action's `workflow` back with one entry for each step, in the same order. An entry with `arguments` replaces that step's arguments. An entry without them leaves the step as it is. Only `arguments` can change. Other step fields can be sent back only with the values the action has. Changing the `kind` of the `createExperiment` step rewrites the steps around it: `beforeafter` publishes the change before measuring it, and `experiment` tests it on a share of visitors.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateRecommendedActionsRequest{
    ID: "reca_xxxxxxxxxxxxx",
    Workflow: &whopsdk.UpdateRecommendedActionsRequestWorkflow{
        Steps: []*whopsdk.UpdateRecommendedActionsRequestWorkflowStepsItem{
            &whopsdk.UpdateRecommendedActionsRequestWorkflowStepsItem{},
        },
    },
}
client.RecommendedActions.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Recommended action ID, prefixed `reca_`.
    
</dd>
</dl>

<dl>
<dd>

**workflow:** `*whopsdk.UpdateRecommendedActionsRequestWorkflow` — The action's workflow with the arguments to change.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RecommendedActions.Dismiss(ID) -> *whopsdk.RecommendedAction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Dismisses a `ready` or `preparing` action, so it does not run.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DismissRecommendedActionsRequest{
    ID: "reca_xxxxxxxxxxxxx",
}
client.RecommendedActions.Dismiss(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Recommended action ID, prefixed `reca_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RecommendedActions.Execute(ID) -> *whopsdk.RecommendedAction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Runs a `ready` action. The caller must be a user. The caller must also have every scope that the operations in the action's `workflow` steps need. Each step is sent in order, as the caller. The response returns when the run starts. Retrieve the action to follow the `status` of each step.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ExecuteRecommendedActionsRequest{
    ID: "reca_xxxxxxxxxxxxx",
}
client.RecommendedActions.Execute(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Recommended action ID, prefixed `reca_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Refunds
<details><summary><code>client.Refunds.List() -> *whopsdk.ListRefundsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists refunds the caller can read, newest first. Filter by payment, account, or buyer to narrow the results.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListRefundsRequest{}
client.Refunds.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only refunds issued by this account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Only refunds of this payment, prefixed `pay_`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only refunds to this buyer, prefixed `user_`.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only refunds requested before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only refunds requested after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListRefundsRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListRefundsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Refunds.Retrieve(ID) -> *whopsdk.Refund</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns one refund.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveRefundsRequest{
    ID: "id",
}
client.Refunds.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The refund to retrieve, prefixed `rf_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Resolution Center Cases
<details><summary><code>client.ResolutionCenterCases.List() -> *whopsdk.ListResolutionCenterCasesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists resolution center cases. Without `account_id` you get every case you can read: cases you opened as a buyer, and cases on accounts where you are on the team. The filters narrow that list.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListResolutionCenterCasesRequest{
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
    PaymentID: []*string{
        whopsdk.String(
            "pay_xxxxxxxxxxxxxx",
        ),
    },
}
client.ResolutionCenterCases.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only cases filed against this account (`biz_` tag). With read access to the account this lists its whole queue; without, only the cases you opened against it.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only cases opened by this customer: a `user_` tag, or `me` for the calling user. It narrows what you can already read, so `me` lists the cases you opened without the ones on accounts you are a team member of.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListResolutionCenterCasesRequestOrder` — The field to sort cases by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListResolutionCenterCasesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListResolutionCenterCasesRequestStatusItem` — Only cases in these statuses. Repeat the parameter to pass several. One paginated list covers all of them.
    
</dd>
</dl>

<dl>
<dd>

**reason:** `*whopsdk.ListResolutionCenterCasesRequestReasonItem` — Only cases opened for these reasons. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**outcome:** `*whopsdk.ListResolutionCenterCasesRequestOutcomeItem` — Only closed cases that ended these ways. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only cases created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only cases created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only cases about a payment for these products, each prefixed `prod_`. A case matches when any item on its payment is one of them. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Only cases opened on these payments, each prefixed `pay_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethods:** `*whopsdk.ListResolutionCenterCasesRequestPaymentMethodsItem` — Only cases about a payment made with one of these methods. Takes card brands such as `amex`, wallets such as `apple_pay`, and types such as `paypal`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search cases by case ID, payment ID, user ID, membership ID, user email, name, or username. Email search requires the member:email:read permission.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Create(request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Opens a case, as the customer, against one of your own payments. Provide the payment (`receipt_id`), the `reason`, and a `message`. Send `answers` to record the customer's answers to the questions for that reason.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateResolutionCenterCasesRequest{
    Message: "The mobile detailer never showed up for the Ceramic Coating appointment.",
    Reason: whopsdk.CreateResolutionCenterCasesRequestReasonFraudulent,
    ReceiptID: "pay_xxxxxxxxxxxxxx",
}
client.ResolutionCenterCases.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**answers:** `[]*whopsdk.CreateResolutionCenterCasesRequestAnswersItem` — The customer's answers to the questions for this `reason`. Every required question needs an answer, and a question the reason does not ask is refused.
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.CreateResolutionCenterCasesRequestAttachmentsItem` 
    
</dd>
</dl>

<dl>
<dd>

**message:** `string` — The customer's explanation.
    
</dd>
</dl>

<dl>
<dd>

**reason:** `whopsdk.CreateResolutionCenterCasesRequestReason` — What went wrong. Uses the same vocabulary as `/disputes`.
    
</dd>
</dl>

<dl>
<dd>

**receiptID:** `string` — The payment to open the case against (`pay_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Summary() -> *whopsdk.SummaryResolutionCenterCasesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Aggregates the same cases `GET /resolution_center_cases` lists, using the same filters. Use it to build status tabs and issue filters without paging the whole list.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.SummaryResolutionCenterCasesRequest{
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
    PaymentID: []*string{
        whopsdk.String(
            "pay_xxxxxxxxxxxxxx",
        ),
    },
}
client.ResolutionCenterCases.Summary(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**groups:** `*whopsdk.SummaryResolutionCenterCasesRequestGroupsItem` — Which breakdowns to return, keyed by these names under `groups`. Repeat the parameter to ask for several; omit it for all of them.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The account to summarize cases for (`biz_` tag).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only cases opened by this customer: a `user_` tag, or `me` for the calling user.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.SummaryResolutionCenterCasesRequestStatusItem` — Only cases in these statuses.
    
</dd>
</dl>

<dl>
<dd>

**reason:** `*whopsdk.SummaryResolutionCenterCasesRequestReasonItem` — Only cases opened for these reasons.
    
</dd>
</dl>

<dl>
<dd>

**outcome:** `*whopsdk.SummaryResolutionCenterCasesRequestOutcomeItem` — Only closed cases that ended these ways.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only count cases created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only count cases created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only count cases about a payment for these products, each prefixed `prod_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Only count cases opened on these payments, each prefixed `pay_`. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethods:** `*whopsdk.SummaryResolutionCenterCasesRequestPaymentMethodsItem` — Only count cases about a payment paid with any of these methods. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Only count cases that match this search, as on the list.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Retrieve(ID) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single resolution center case with its full event timeline.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveResolutionCenterCasesRequest{
    ID: "id",
}
client.ResolutionCenterCases.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Accept(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Accepts the case in the customer's favor, as the merchant: refunds the payment in full and closes the case.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AcceptResolutionCenterCasesRequest{
    ID: "id",
}
client.ResolutionCenterCases.Accept(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.AcceptResolutionCenterCasesRequestAttachmentsItem` — Up to 3 evidence files, by existing file `id` or `direct_upload_id`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` — An optional note to the customer, recorded on the case timeline.
    
</dd>
</dl>

<dl>
<dd>

**terminateMembership:** `*bool` — Whether to also terminate the customer's membership.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Appeal(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Appeals a decision, as the customer, on a case that closed in the merchant's favor. Escalates the case to Whop for platform review. A case can be appealed once, within 7 days of the decision.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.AppealResolutionCenterCasesRequest{
    ID: "id",
    Message: "The coating is already flaking on the hood two weeks later.",
}
client.ResolutionCenterCases.Appeal(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.AppealResolutionCenterCasesRequestAttachmentsItem` — Up to 3 evidence files, by existing file `id` or `direct_upload_id`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `string` — Why you are appealing the decision.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Deny(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Denies the case, as the merchant: rejects the claim and closes the case with no refund.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DenyResolutionCenterCasesRequest{
    ID: "id",
    Message: "The ceramic coating was applied and the vehicle was collected on 2026-01-05.",
}
client.ResolutionCenterCases.Deny(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.DenyResolutionCenterCasesRequestAttachmentsItem` — Up to 3 evidence files, by existing file `id` or `direct_upload_id`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `string` — Why the claim is being denied. Shown to the customer.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Events(ID) -> *whopsdk.EventsResolutionCenterCasesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the case timeline, newest first. Events the viewer is not allowed to see are omitted — a customer reads the customer-visible timeline, the merchant reads the full one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.EventsResolutionCenterCasesRequest{
    ID: "id",
}
client.ResolutionCenterCases.Events(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Reply(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replies to an open request for information on the case. As the merchant this answers Whop's request (valid while the case awaits your information); as the customer it provides the information requested from you. The actor is resolved from the credential.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReplyResolutionCenterCasesRequest{
    ID: "id",
    Message: "Here are the before and after photos from the Burnet Rd bay.",
}
client.ResolutionCenterCases.Reply(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.ReplyResolutionCenterCasesRequestAttachmentsItem` — Up to 3 evidence files, by existing file `id` or `direct_upload_id`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `string` — The reply to add to the case.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.RequestInfo(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Asks the customer for more information, as the merchant. Allowed up to 3 times per case before you must accept or deny it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RequestInfoResolutionCenterCasesRequest{
    ID: "id",
}
client.ResolutionCenterCases.RequestInfo(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*whopsdk.RequestInfoResolutionCenterCasesRequestAttachmentsItem` — Up to 3 evidence files, by existing file `id` or `direct_upload_id`.
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` — What you need from the customer.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResolutionCenterCases.Withdraw(ID, request) -> *whopsdk.ResolutionCenterCase</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Withdraws (cancels) a case you opened, as the customer. Only possible while the case is still open.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.WithdrawResolutionCenterCasesRequest{
    ID: "id",
}
client.ResolutionCenterCases.Withdraw(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The resolution center case ID (`reso_` tag).
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` — Why you are withdrawing the case, recorded on the case timeline where the merchant can read it. Without one, the timeline says the customer withdrew.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Review reports
<details><summary><code>client.ReviewReports.List() -> *whopsdk.ListReviewReportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the reports filed against customer reviews on the accounts you can moderate, newest first. Use it to check whether a review was reported and where the report stands. Omit `account_id` to cover every account you can moderate.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListReviewReportsRequest{
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
    ReviewID: whopsdk.String(
        "rev_xxxxxxxxxxxxxx",
    ),
}
client.ReviewReports.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only reports on this account's reviews.
    
</dd>
</dl>

<dl>
<dd>

**reviewID:** `*string` — Only reports filed against this review.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListReviewReportsRequestStatus` — Only reports in this status.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only reports filed before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only reports filed after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListReviewReportsRequestOrder` — The field to sort reports by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListReviewReportsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Reviews
<details><summary><code>client.Reviews.List() -> *whopsdk.ListReviewsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the published reviews for a product or account. Without `account_id` or `product_id`, a user lists the reviews they wrote, an account or app API key lists its account's reviews, and a request without credentials returns 400.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListReviewsRequest{
    AccountID: whopsdk.String(
        "biz_xxxxxxxxxxxxxx",
    ),
    ProductID: whopsdk.String(
        "prod_xxxxxxxxxxxxx",
    ),
}
client.Reviews.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account to list reviews for.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — The unique identifier of the product to list reviews for.
    
</dd>
</dl>

<dl>
<dd>

**minStars:** `*int` — The minimum star rating to include in results, from 1 to 5 inclusive.
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` — Whether to return only the reviews the account pinned to its store page, or only the reviews it did not pin.
    
</dd>
</dl>

<dl>
<dd>

**maxStars:** `*int` — The maximum star rating to include in results, from 1 to 5 inclusive.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only return reviews created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only return reviews created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListReviewsRequestOrder` — The field to sort reviews by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListReviewsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**writtenFirst:** `*bool` — Whether to list reviews with written text before star-only reviews. Each group uses the requested sort order.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Reviews.Retrieve(ID) -> *whopsdk.Review</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a published review. Reviews that are not published return 404.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveReviewsRequest{
    ID: "rev_xxxxxxxxxxxxxx",
}
client.Reviews.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the review.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Reviews.Delete(ID) -> *whopsdk.DeleteReviewsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a review the signed-in user wrote. Requires the `review:delete` scope, and returns 404 for a review another user wrote.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteReviewsRequest{
    ID: "rev_xxxxxxxxxxxxxx",
}
client.Reviews.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique identifier of the review.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Search
<details><summary><code>client.Search.List() -> *whopsdk.ListSearchResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Searches one account's records in one call. `account` rows include the account in `account_id`. Use `include_subaccounts` to include its subaccounts. Every other row belongs to one of those accounts.

Each `type` needs its own read permission on the record's account, and rows you can't read are left out without an error: `account` (`biz_`, `company:basic:read`), `member` (`mber_`, `member:basic:read`), `membership` (`mem_`, `member:basic:read`), `payment` (`pay_`, `payment:basic:read`), `affiliate` (`aff_`, `affiliate:basic:read`), `review` (`rev_`, `company:basic:read`), `resolution_center_case` (`reso_`, `payment:resolution_center_case:read`) and `promo_code` (`promo_`, `promo_code:basic:read`). A query containing `@` also needs `member:email:read`, and a phone match `member:phone:read`. An invoice's number finds the invoice as its `payment`.

`query` must be 2 to 250 characters after trimming. A full card number returns a `400`. `data` lists identifier matches first, such as an ID, email address, card digits or invoice number. Within each identifier match type, the newest records appear first. Queries of 3 or more characters also return ranked results after identifier matches, best match first. Each record appears once. `match_reason` explains why a record matched. [Search](/api-reference/search/search) lists the query shapes and match reasons.

`first` limits the response to 20 rows by default and up to 100. Search returns a single page. To filter one resource or page through every match, use its list endpoint, such as `GET /payments?query=`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListSearchRequest{
    Query: "query",
    AccountID: "account_id",
}
client.Search.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**query:** `string` — Text to search for, 2 to 250 characters.
    
</dd>
</dl>

<dl>
<dd>

**types:** `*whopsdk.ListSearchRequestTypesItem` — Kinds of records to search. Defaults to every kind. `account` rows are `account_id` itself and, with `include_subaccounts`, its subaccounts.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `string` — The account to search, prefixed `biz_`. Records other than accounts belong to it, or with `include_subaccounts` to its subaccounts. Your credential needs read access to at least one kind of record on it that search returns, or the account is a 404.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — `true` also searches the subaccounts of a platform `account_id`: an ID, an email, card digits or a phone number finds their records, and the subaccounts themselves are found as `account` rows by name, ID or store link, or by the email of their owner, a team member or a customer. Safe to send for any account: one without subaccounts is searched as if this were false.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Setup Intents
<details><summary><code>client.SetupIntents.List() -> *whopsdk.ListSetupIntentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists setup intents newest first. An account API key lists its own account; a user token lists every account it can read, or one account with `account_id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListSetupIntentsRequest{}
client.SetupIntents.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only setup intents for this account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListSetupIntentsRequestStatus` — Only setup intents in this state.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only setup intents created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only setup intents created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListSetupIntentsRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListSetupIntentsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SetupIntents.Create(request) -> *whopsdk.SetupIntent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Saves a buyer's payment method for later without charging it — one the buyer just supplied through the payment elements in setup mode, or one already on file to re-verify. The setup completes in the background, so the response is the setup intent as created, not its outcome: hand `client_secret` to the elements' `handleNextAction`, or poll Retrieve setup status. A buyer's own token holding `member:payment_methods:use` may create a setup intent for itself from a confirmation token.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateSetupIntentsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.SetupIntents.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account to save the payment method for, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**confirmationToken:** `*string` — A confirmation token describing a payment method the buyer just supplied, collected by the payment elements in setup mode. Provide this or `payment_method_id`, not both. The buyer is resolved from the token's billing email, or from `email`, and may still have a step to complete — poll Retrieve setup status for what to do next.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The currency the saved payment method will be used with, as a lowercase ISO 4217 code. Controls which currency-specific payment methods are available. Defaults to `usd`.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Overrides the buyer email carried on the confirmation token, resolving or creating the user the method belongs to. Ignored unless `confirmation_token` is provided, and when the token was created by a signed-in buyer or the caller is the buyer.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Custom metadata to attach to the setup intent. Returned on the setup intent and its webhooks.
    
</dd>
</dl>

<dl>
<dd>

**ownerID:** `*string` — Who the saved payment method belongs to. Pass `account_id` to save it on the account itself, which needs `payment:charge` on the account. Pass your own user ID, prefixed `user_`, to save it on the authenticated user. Omit it to save it on the buyer: the caller when it is the buyer, otherwise the user the confirmation token names. Not available with `payment_method_id`, which keeps its current owner, or with `purpose`.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` — An existing payment method to re-verify and save, prefixed `payt_`. Provide this or `confirmation_token`, not both. Not available to a buyer credential.
    
</dd>
</dl>

<dl>
<dd>

**purpose:** `*whopsdk.CreateSetupIntentsRequestPurpose` — What the saved payment method will pay for. Set to `ads_billing` to save a card that pays for Whop Ads on `account_id`. Whop Ads charges the card, so Whop Ads verifies it. This helps reduce security declines on ad payments. `ads_billing` requires `ad_campaign:create` on `account_id`. The buyer always completes a 3D Secure challenge. Omit it for any other payment method.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step. An absolute https URL without credentials, at most 2,048 characters.
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.CreateSetupIntentsRequestThreeDsLevel` — 3D Secure behavior for supported on-session card payments. `mandate_challenge` requires a 3DS challenge before payment processing; `mandate_if_required` mandates a challenge only when the payment processor requires it; `frictionless_if_required` uses the regular frictionless 3DS flow. Payments of $1,000 or more use `mandate_if_required` unless `mandate_challenge` is selected. Risk and authentication recovery requirements can override the preference. Applies to this setup only, and only while the buyer is present: ignored with `payment_method_id`, which re-verifies off session. Not available with `purpose: ads_billing`. Defaults to `frictionless_if_required`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SetupIntents.Retrieve(ID) -> *whopsdk.SetupIntent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a setup intent. Once its `status` is `succeeded`, charge the saved method by its `payment_method_id`. The buyer's own token may retrieve a setup intent that belongs to it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveSetupIntentsRequest{
    ID: "id",
}
client.SetupIntents.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The setup intent to retrieve, prefixed `sint_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SetupIntents.UpdateReturnURL(SetupIntentID, request) -> *whopsdk.SetupStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes where the buyer lands after completing an off-site step, up until they return. Accepts either a secret key or the setup's own `client_secret` in the body, so the surface that knows the final destination can set it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateReturnURLSetupIntentsRequest{
    SetupIntentID: "setup_intent_id",
    ReturnURL: "https://shinetime.example/checkout/thanks",
}
client.SetupIntents.UpdateReturnURL(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**setupIntentID:** `string` — The unique identifier of the setup intent.
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The setup's own `client_secret`, for a caller without a secret key.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `string` — Where the buyer continues after completing an off-site step. Must be an absolute https URL without credentials (http is allowed for localhost), at most 2,048 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SetupIntents.RetrieveStatus(SetupIntentID) -> *whopsdk.SetupStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves how far a setup has got and what the buyer must do next, if anything. Collection runs in the background, so poll this rather than reading the create response. Accepts either a secret key or the setup's own `client_secret` as a query parameter, so the surface collecting the payment method can poll it directly.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveStatusSetupIntentsRequest{
    SetupIntentID: "setup_intent_id",
}
client.SetupIntents.RetrieveStatus(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**setupIntentID:** `string` — The unique identifier of the setup intent.
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The setup's own `client_secret`, for a caller without a secret key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Shipments
<details><summary><code>client.Shipments.List() -> *whopsdk.ListShipmentsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's shipments. With `user_id` set to `me`, lists the shipments of the payments the authenticated user made instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListShipmentsRequest{
    PaymentID: []*string{
        whopsdk.String(
            "pay_xxxxxxxxxxxxxx",
        ),
    },
    MembershipID: whopsdk.String(
        "mem_xxxxxxxxxxxxxx",
    ),
    UserID: whopsdk.String(
        "me",
    ),
}
client.Shipments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to list shipments for. Defaults to the acting account. With `user_id`, only the user's shipments from this account.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListShipmentsRequestStatus` — Filter to shipments with this delivery status.
    
</dd>
</dl>

<dl>
<dd>

**paymentID:** `*string` — Only shipments fulfilling these payments, each prefixed `pay_`. Repeat the parameter to pass several, up to 100 per request — one paginated list covers all of them.
    
</dd>
</dl>

<dl>
<dd>

**membershipID:** `*string` — Only shipments for this membership's order, prefixed `mem_`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — `me` lists the shipments of the payments the authenticated user made, across all accounts, and needs a user credential. A user ID, prefixed `user_`, narrows the account's shipments to that buyer's payments.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Return shipments created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Return shipments created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListShipmentsRequestOrder` — The field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListShipmentsRequestDirection` — The sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shipments.Create(request) -> *whopsdk.Shipment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Ships one box with a carrier tracking number and starts tracking it. The box carries the named lines, such as part of an order, or a checkout and its add-ons. All lines must be on paid payments of one order: one membership, or one payment without a membership. The shipment lists each payment it carries in `payment_ids`. When the account already has a box with this tracking number on the same order, the lines join that shipment. For a line that shipment already carries, a request without `quantity` adds the units left to ship. A request with `quantity` leaves that line as it is, so a repeated request changes nothing. To change a line's units, update the shipment. Otherwise each call creates a new shipment and never replaces tracking. One tracking number can cover up to 50 orders. A line item whose `id` is `null` can't be shipped.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateShipmentsRequest{
    LineItems: []*whopsdk.CreateShipmentsRequestLineItemsItem{
        &whopsdk.CreateShipmentsRequestLineItemsItem{
            LineItemID: "li_xxxxxxxxxxxxxx",
        },
    },
    TrackingNumber: "1Z999AA10123456784",
}
client.Shipments.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*whopsdk.CreateShipmentsRequestLineItemsItem` — The payment lines this box carries. The payments come from these lines.
    
</dd>
</dl>

<dl>
<dd>

**trackingNumber:** `string` — The carrier-assigned tracking number.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shipments.Lookup(request) -> *whopsdk.ShipmentLookup</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Finds the delivery for a purchase from an account with customer tracking turned on, using exactly one order or tracking number plus the buyer's current receipt email. No authentication is required and no sign-in or session is created. Email matching ignores case and surrounding whitespace, but dots and +tags must match. Every miss returns the same 404: an unknown account, tracking turned off, a wrong number or email, an unpaid order or a purchase with nothing to ship. `shipment` is `null` while a paid physical purchase has no tracking yet, unless it has been fully refunded. Limited to 10 attempts per hour per order or tracking number within the account, and 30 attempts per five minutes per client IP and per email within the account. Responses are never cached or replayed with Idempotency-Key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.LookupShipmentsRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Email: "marcus@shinetime.example",
}
client.Shipments.Lookup(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The selling account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` — The buyer's current receipt email.
    
</dd>
</dl>

<dl>
<dd>

**orderNumber:** `*string` — The payment ID prefixed `pay_`, or the order number printed on the receipt (optional leading `#`). Supply this or `tracking_number`, not both.
    
</dd>
</dl>

<dl>
<dd>

**trackingNumber:** `*string` — The exact carrier tracking number. Supply this or `order_number`, not both.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shipments.Retrieve(ID) -> *whopsdk.Shipment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a shipment by its ID, or by the ID of the payment it fulfills.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveShipmentsRequest{
    ID: "id",
}
client.Shipments.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The shipment id (`ship_`), or the payment id (`pay_`) it fulfills.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shipments.Update(ID, request) -> *whopsdk.Shipment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a shipment's tracking number or contents. A new tracking number re-tracks the shipment with the carrier. It is refused when another shipment of the same order already has that number. One tracking number can cover up to 50 orders. Pass `line_items` to replace what the box carries.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateShipmentsRequest{
    ID: "id",
}
client.Shipments.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The shipment id (`ship_`), or the payment id (`pay_`) it fulfills.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*whopsdk.UpdateShipmentsRequestLineItemsItem` — The lines this box carries, replaced as a whole. Each line must be on a paid payment of the shipment's order.
    
</dd>
</dl>

<dl>
<dd>

**trackingNumber:** `*string` — The new carrier-assigned tracking number.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Social Accounts
<details><summary><code>client.SocialAccounts.List() -> *whopsdk.ListSocialAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. List external accounts with `GET /external_accounts` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListSocialAccountsRequest{}
client.SocialAccounts.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The Account that the external accounts are connected to. Provide either this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The User that the external accounts are connected to. Provide either this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*whopsdk.ListSocialAccountsRequestPlatform` — Only return external accounts for the platform that is specified. An `aimerce` account is returned only with this filter, which requires the `company:manage_checkout` scope instead of `social_account:read`. A `stripe` or `shopify` account is also returned only with this filter, which requires the `payout:account:update` scope.
    
</dd>
</dl>

<dl>
<dd>

**trustLevel:** `*whopsdk.ListSocialAccountsRequestTrustLevel` — Only return external accounts linked with this trust level, such as `oauth` for accounts connected through OAuth.
    
</dd>
</dl>

<dl>
<dd>

**verified:** `*bool` — Only return external accounts that are verified on the platform.
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `*whopsdk.ListSocialAccountsRequestScopesItem` — Only return external accounts that have these scopes.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListSocialAccountsRequestOrder` — The field to sort external accounts by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListSocialAccountsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SocialAccounts.Create(request) -> *whopsdk.SocialAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Create external accounts with `POST /external_accounts` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateSocialAccountsRequestBody{
    Aimerce: &whopsdk.CreateAimerceExternalAccount{
        APIKey: "api_key",
    },
}
client.SocialAccounts.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreateSocialAccountsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SocialAccounts.Connect(request) -> *whopsdk.ConnectSocialAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Connect external accounts with `POST /external_accounts/connect` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ConnectSocialAccountsRequest{
    Platform: whopsdk.ConnectSocialAccountsRequestPlatformTiktok,
    RedirectURL: "https://whop.com/dashboard/biz_xxxxxxxxxxxxxx/settings",
}
client.SocialAccounts.Connect(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The Account (biz_ identifier) to connect the external account for. An account-scoped API key may omit this to default to its own account. Omit for user profile connections.
    
</dd>
</dl>

<dl>
<dd>

**platform:** `whopsdk.ConnectSocialAccountsRequestPlatform` — The platform to connect the external account on. Use `tiktok` to connect the authenticated user’s TikTok profile, `linkedin` for their LinkedIn profile, `youtube` for their YouTube channel, or `x` for their X profile. Use `stripe` to let Whop read the past payments of the account’s Stripe account: pass `account_id`, and the user installs Whop’s app in Stripe. Use `square` to let Whop read the past payments of the account’s Square account: pass `account_id`, and the user approves Whop’s app in Square. `stripe` and `square` require the `payout:account:update` scope instead of `social_account:create`.
    
</dd>
</dl>

<dl>
<dd>

**redirectURL:** `string` — Where to send the user once they finish connecting their accounts. Must be an `https` URL on whop.com; any other host is rejected. On success, the user is redirected with an `external_account_connected` query param naming the platform; if the connection fails, with an `external_account_error` query param instead. The same values also arrive as `social_account_connected` / `social_account_error`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SocialAccounts.Delete(ID) -> *whopsdk.DeleteSocialAccountsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Disconnect external accounts with `DELETE /external_accounts/{id}` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteSocialAccountsRequest{
    ID: "id",
}
client.SocialAccounts.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the social account to disconnect.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SocialAccounts.Refresh(ID, request) -> *whopsdk.SocialAccount</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Returns the social account unchanged.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RefreshSocialAccountsRequest{
    ID: "id",
}
client.SocialAccounts.Refresh(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The social account (a sacc_ identifier) to refresh.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The Account (biz_ identifier) the external account is connected to. An account-scoped API key may omit this to default to its own account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Stats
<details><summary><code>client.Stats.List() -> *whopsdk.ListStatsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the metrics that `GET /stats/{metric}/time_series`, `GET /stats/{metric}/reports` and `GET /stats/{metric}/cohorts` read, with the unit, intervals, aggregations, properties, modes and cohort anchors of each.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Stats.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Stats.Retrieve(Metric) -> *whopsdk.RetrieveStatsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated compatibility endpoint. Retrieve a metric's time series with `GET /stats/time_series/{metric}` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveStatsRequest{
    Metric: "metric",
    From: "from",
    To: "to",
    AdCampaignIDs: []*string{
        whopsdk.String(
            "adcamp_xxxxxxxxxxxxxx",
        ),
    },
    AdGroupIDs: []*string{
        whopsdk.String(
            "adgrp_xxxxxxxxxxxxxx",
        ),
    },
    AdIDs: []*string{
        whopsdk.String(
            "ad_xxxxxxxxxxxxxx",
        ),
    },
    AccountIDs: []*string{
        whopsdk.String(
            "biz_xxxxxxxxxxxxxx",
        ),
    },
    RunnerIDs: []*string{
        whopsdk.String(
            "user_xxxxxxxxxxxxxx",
        ),
    },
}
client.Stats.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**metric:** `string` — The metric to retrieve, for example net_revenue.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account this query concerns, prefixed `biz_`, or `platform` for all of Whop.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user this query concerns, for example user_AbC123. Available on metrics that support user subjects, such as account_balance.
    
</dd>
</dl>

<dl>
<dd>

**from:** `string` — Start of the range — a date (YYYY-MM-DD), expanded to the start of that day, or an ISO 8601 timestamp (for example 2026-07-16T16:37:00Z), used exactly.
    
</dd>
</dl>

<dl>
<dd>

**to:** `string` — End of the range — a date (YYYY-MM-DD), expanded to the end of that day, or an ISO 8601 timestamp (for example 2026-07-17T16:37:00Z), used exactly. Funnel entry ranges cannot exceed 90 days.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*whopsdk.RetrieveStatsRequestInterval` — How wide each point is. Defaults to day. Snapshot metrics are day-only. Funnels support at most 2,000 first-entry cohort buckets.
    
</dd>
</dl>

<dl>
<dd>

**breakdownBy:** `*string` — Split the metric out by one of its properties — each point gets a breakdown array. For example breakdown_by=currency returns an entry for usd, an entry for eur, and so on. Funnels use a property of the first matched event, with at most 300 groups. experiment_id and variant require an exposure as step 1. For funnel source breakdowns, steps[1][source]=whop:* groups by campaign, whop:<campaign>:* by ad group, and whop:<campaign>:<group>:* by ad. See the metric catalog for supported breakdowns.
    
</dd>
</dl>

<dl>
<dd>

**convertTo:** `*string` — Display currency for money metrics — every amount is converted into this ISO currency using the exchange rate on each period's date. Defaults to usd. For the ads metrics (ad_spend, ad_delivery), pass the account's ads reporting currency to match the ad entity endpoints. On transaction metrics, it is ignored when you filter or break down by currency (those report the original transaction currency, unconverted).
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Select the source currency or asset on metrics that list currency. For transaction metrics, for example currency=eur, values are reported without conversion. For market_prices, use btc or xaut and convert_to=usd. Pair with breakdown_by=currency to split a metric by currency.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA time zone to bucket the series in, for example America/New_York. Defaults to UTC. Metrics that are UTC only, such as snapshot metrics, accept only UTC.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*string` — Filter to a single payment method, for example card or crypto. Available on metrics that list payment_method.
    
</dd>
</dl>

<dl>
<dd>

**cardNetwork:** `*string` — Filter to a single card brand, for example visa. A refinement of payment_method=card. Available on metrics that list card_network.
    
</dd>
</dl>

<dl>
<dd>

**disputeReason:** `*string` — Filter disputes to a normalized reason, for example product_not_received. Pair with breakdown_by=dispute_reason to split dispute counts by reason.
    
</dd>
</dl>

<dl>
<dd>

**source:** `*string` — Filter to a single GMV source, for example payments — or, on the traffic metrics, a visit source (whop_ads, direct, or a utm_source value). Pair with breakdown_by=source to split by source. Available on metrics that list source.
    
</dd>
</dl>

<dl>
<dd>

**hostname:** `*string` — Filter traffic metrics to one website hostname, for example shop.example.com. On the events and people metrics, comma-separated hostnames match any listed hostname. Pair with breakdown_by=hostname to split by website.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*string` — Filter traffic metrics to one page — a hostname plus normalized path, for example shop.example.com/pricing. Pair with breakdown_by=page to split by page.
    
</dd>
</dl>

<dl>
<dd>

**deviceType:** `*string` — Filter traffic metrics to one device type: desktop, mobile, tablet, or unknown. Pair with breakdown_by=device_type to split by device.
    
</dd>
</dl>

<dl>
<dd>

**countryCode:** `*string` — Filter traffic metrics to one visitor country (uppercase ISO 3166-1 alpha-2, for example US). Pair with breakdown_by=country_code to split by country.
    
</dd>
</dl>

<dl>
<dd>

**eventName:** `*string` — Filter the events metric to one tracked event name, for example pixel.page or pixel.custom. Pair with breakdown_by=event_name to split by event.
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*whopsdk.RetrieveStatsRequestEventType` — Filter the events metric to a canonical group of events: page_view (pixel page views plus whop.com store views), checkout_start (hosted and embedded checkout views), or other. Pair with breakdown_by=event_type to split by group.
    
</dd>
</dl>

<dl>
<dd>

**customName:** `*string` — Filter the events metric to one merchant-defined custom event name. Only valid alongside event_name=pixel.custom. Pair with breakdown_by=custom_name to split custom events by name.
    
</dd>
</dl>

<dl>
<dd>

**segment:** `*string` — Filter to a single wallet-balance segment, for example available. Pair with breakdown_by=segment to split the balance. Available on metrics that list segment.
    
</dd>
</dl>

<dl>
<dd>

**category:** `*string` — Filter to a single balance-activity category, for example payments. Pair with breakdown_by=category to split the activity. Available on metrics that list category.
    
</dd>
</dl>

<dl>
<dd>

**merchant:** `*string` — Filter to a single cashback merchant bucket, for example whop-ads. Pair with breakdown_by=merchant to split cashback by merchant. Available on metrics that list merchant.
    
</dd>
</dl>

<dl>
<dd>

**feeType:** `*string` — Filter to a single fee type. Pair with breakdown_by=fee_type to split fees by type. Available on metrics that list fee_type.
    
</dd>
</dl>

<dl>
<dd>

**product:** `*string` — Filter to a single product (access pass id), for example prod_AbC123. Pair with breakdown_by=product. Available on metrics that list product.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` — Filter to a single membership status. Pair with breakdown_by=status. Available on metrics that list status.
    
</dd>
</dl>

<dl>
<dd>

**accessLevel:** `*string` — Filter to a single access level. Pair with breakdown_by=access_level. Available on metrics that list access_level.
    
</dd>
</dl>

<dl>
<dd>

**mostRecentAction:** `*string` — Filter to a single most-recent member action. Pair with breakdown_by=most_recent_action. Available on metrics that list most_recent_action.
    
</dd>
</dl>

<dl>
<dd>

**referredUserID:** `*string` — Filter a referral metric to the businesses attributed to one person you referred, for example user_AbC123. Available on metrics that list referred_user_id.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignIDs:** `*string` — Ad campaign ids (adcamp_...) to scope the report to; stats are summed across them. Available on metrics that list ad_campaign_ids.
    
</dd>
</dl>

<dl>
<dd>

**adGroupIDs:** `*string` — Ad group ids (adgrp_...) to scope the report to; stats are summed across them. Available on metrics that list ad_group_ids.
    
</dd>
</dl>

<dl>
<dd>

**adIDs:** `*string` — Ad ids (ad_...) to scope the report to; stats are summed across them. Available on metrics that list ad_ids.
    
</dd>
</dl>

<dl>
<dd>

**snapshotWindow:** `*whopsdk.RetrieveStatsRequestSnapshotWindow` — Window used by a snapshot metric. Ordinary snapshots accept 30d as their trailing activity window. Cohorted dispute metrics accept 7d or 28d as the sales-transaction pool; their attribution window is fixed in the metric name. Card network program metrics accept 7d, 14d, 28d, or 56d. Each metric lists its accepted values in the catalog.
    
</dd>
</dl>

<dl>
<dd>

**event:** `*string` — Filter the events metric to one or more full event names, for example payment.completed or pixel.lead. Comma-separated names match any listed event. Use group_by=event for separate groups. Available on metrics that list event.
    
</dd>
</dl>

<dl>
<dd>

**businessType:** `*string` — Filter to one business type, for example `education`. Pair with `breakdown_by=business_type` to split by business type. Available on metrics that list `business_type`.
    
</dd>
</dl>

<dl>
<dd>

**industryType:** `*string` — Filter to one industry type, for example `options_trading`. Pair with `breakdown_by=industry_type` to split by industry type. Available on metrics that list `industry_type`.
    
</dd>
</dl>

<dl>
<dd>

**productCategory:** `*string` — Filter to one product category, for example `algo_trading_program`. Pair with `breakdown_by=product_category` to split by product category. Available on metrics that list `product_category`.
    
</dd>
</dl>

<dl>
<dd>

**accountCountry:** `*string` — Filter to accounts located in one country, as an ISO 3166-1 alpha-2 code such as `US`. Pair with `breakdown_by=account_country` to split by account country. Available on metrics that list `account_country`.
    
</dd>
</dl>

<dl>
<dd>

**issuer:** `*string` — Filter to one card-issuing bank, named as the processor reports it, for example JPMORGAN CHASE BANK N A, or unknown for payments with no reported bank. Available on metrics that list issuer.
    
</dd>
</dl>

<dl>
<dd>

**webhookID:** `*string` — The webhook to count deliveries for, for example hook_AbC123. Required by webhook_deliveries, and must belong to account_id or one of its apps.
    
</dd>
</dl>

<dl>
<dd>

**conversionWindow:** `*string` — Funnel only. Time allowed from the first event to the final event: integer minutes, hours, or days, up to 30d.
    
</dd>
</dl>

<dl>
<dd>

**matureOnly:** `*bool` — Funnel only. Include only entrants whose full conversion window has elapsed. Required for confidence intervals and comparisons.
    
</dd>
</dl>

<dl>
<dd>

**steps:** `*whopsdk.RetrieveStatsRequestSteps` — Funnel only. Required when metric=funnel. 2 to 10 ordered events per person, as consecutive one-based bracket parameters such as `steps[1][event]=pixel.page&steps[1][page]=/pricing*&steps[2][event]=payment.completed`. Values are scalar strings, never JSON. A person's first step 1 match inside `from`/`to` anchors their cohort, breakdown, and conversion window; later matches do not restart it. Other events may occur between steps, and conversions may land after `to`. For an experiment funnel, make `experiment.exposure` step 1 and pass `breakdown_by=variant`.
    
</dd>
</dl>

<dl>
<dd>

**compareTo:** `*string` — Funnel only. The breakdown value to use as baseline for whole-window final conversion. Requires breakdown_by and mature_only=true. Defaults confidence_level to 0.95. Also returns all_entrant_totals, which include entrants whose conversion window has not elapsed yet. Comparisons are left out until the baseline has mature entrants.
    
</dd>
</dl>

<dl>
<dd>

**confidenceLevel:** `*float64` — Funnel only. Confidence level for whole-window final conversion intervals, for example 0.95. Requires mature_only=true. Exposure steps must each filter one user- or visitor-randomized experiment.
    
</dd>
</dl>

<dl>
<dd>

**contactable:** `*bool` — People metric only: contactable equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasPurchased:** `*bool` — People metric only: has_purchased equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenAfter:** `*time.Time` — People metric only: first_seen_at greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenBefore:** `*time.Time` — People metric only: first_seen_at less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenAfter:** `*time.Time` — People metric only: last_seen_at greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenBefore:** `*time.Time` — People metric only: last_seen_at less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenWithinDays:** `*int` — People metric only: first_seen_at within this many days of now. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenWithinDays:** `*int` — People metric only: last_seen_at within this many days of now. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**known:** `*bool` — People metric only: known equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasEmail:** `*bool` — People metric only: has_email equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasPhone:** `*bool` — People metric only: has_phone equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvGt:** `*float64` — People metric only: ltv greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvGte:** `*float64` — People metric only: ltv greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvLt:** `*float64` — People metric only: ltv less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvLte:** `*float64` — People metric only: ltv less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovGt:** `*float64` — People metric only: aov greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovGte:** `*float64` — People metric only: aov greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovLt:** `*float64` — People metric only: aov less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovLte:** `*float64` — People metric only: aov less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGt:** `*float64` — People metric only: purchase_count greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGte:** `*float64` — People metric only: purchase_count greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLt:** `*float64` — People metric only: purchase_count less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLte:** `*float64` — People metric only: purchase_count less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGt:** `*float64` — People metric only: event_count greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGte:** `*float64` — People metric only: event_count greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLt:** `*float64` — People metric only: event_count less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLte:** `*float64` — People metric only: event_count less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**referringAccountID:** `*string` — Read a referral metric for a business instead of the caller: the referrals its team members made, past members included, for example biz_AbC123. Requires company:basic:read on that business and cannot be combined with user_id. Available on metrics that list referring_account_id.
    
</dd>
</dl>

<dl>
<dd>

**teamLeadID:** `*string` — Read a partner metric for a team lead and everyone under them in today's org chart, for example user_AbC123. Comma-separate up to 20 leads to read their teams together: a team inside another listed team counts once, and in an organization each team's earnings count at its own lead's share. Needs referring_account_id or a global query. As breakdown_by=team_lead_id, figures sit under the highest lead above the partner who earned them, so each group matches that lead's team_lead_id filter and the groups add up to the total. With team_lead_id set, or for a caller who reads only their own team, the groups are the leads under that person, who keeps the rest. Anyone with no lead is in a null group. Available on metrics that list team_lead_id.
    
</dd>
</dl>

<dl>
<dd>

**activity:** `*whopsdk.RetrieveStatsRequestActivity` — On partner_reps, all counts the period's roster, earning counts those who earned in the period, and not_earning counts the roster minus them. On the other partner metrics, earning keeps the figures of the people partner_reps counts as earning over the whole range and not_earning keeps the figures of everyone else; those need referring_account_id or a global query. Defaults to all. Available on metrics that list activity.
    
</dd>
</dl>

<dl>
<dd>

**earningPartnerID:** `*string` — User ID of one partner, prefixed `user_`. The metric keeps only the figures credited to that partner. On payout metrics, it also keeps the payouts of deals they were added to. Use it with `referring_account_id` on metrics that list both. Available on metrics that list `earning_partner_id`.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleAfter:** `*string` — Start of a range for the first paid sale of a referred business, as an ISO 8601 timestamp, for example `2026-01-01T00:00:00Z`. The metric keeps only the figures of referred businesses whose first paid sale is after this time. A paid sale counts only when its amount is above zero. Available on metrics that list `first_sale_after`.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleBefore:** `*string` — End of a range for the first paid sale of a referred business, as an ISO 8601 timestamp, for example `2026-02-01T00:00:00Z`. The metric keeps only the figures of referred businesses whose first paid sale is before this time. Available on metrics that list `first_sale_before`.
    
</dd>
</dl>

<dl>
<dd>

**incomeSource:** `*string` — Comma-separated list of income sources to keep, for example `sales,ad_spend`. The metric counts only payouts from the listed sources. Available on metrics that list `income_source`.
    
</dd>
</dl>

<dl>
<dd>

**breakdownLimit:** `*int` — With a single breakdown_by, keep this many groups with the highest whole-range values. Every other group folds into one entry named other. A rate or an average ranks its groups by the deals it divides by. The other entry is measured from the underlying rows, so a distinct count or a rate stays exact rather than being added up from groups.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*whopsdk.RetrieveStatsRequestMode` — Whose figures the metric reads, one of the modes the metric lists. `public` reads the figures of Whop that are shown in public, and takes no account_id. Without it, the metric reads the account or user named.
    
</dd>
</dl>

<dl>
<dd>

**accountIDs:** `*string` — Business ids (biz_...) to scope the series to. The series sums their figures. On a metric that lists account as a breakdown, it replaces account_id and takes at most 50 ids. On such a metric, breakdown_by=account returns an entry for each id. Available on metrics that list account_ids. With a mode other than `owner` and `public`, it is used with account_id. It keeps only these accounts inside the mode. An account that is not inside the mode adds nothing. It cannot be combined with `public`.
    
</dd>
</dl>

<dl>
<dd>

**runnerIDs:** `*string` — Runner user ids (user_...) to scope the series to; the series sums the figures of the campaigns they hold. Available on metrics that list runner_ids.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SuspensionAppeals
<details><summary><code>client.SuspensionAppeals.Create(request) -> *whopsdk.SuspensionAppeal</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Submits an appeal for one direct subaccount using a platform account API key with company:suspend_child. First retrieve the appeal context and copy its account IDs and suspension timestamps into the submission. Submitting accepts the declaration returned by the context. Provide written business answers or a private video uploaded through POST /files with the same platform account. Supporting files must also be private and uploaded by that platform. One appeal is accepted per suspension. Submission does not reinstate the account. Use Idempotency-Key to safely retry, and retrieve the context to check the decision.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateSuspensionAppealsRequest{
    SuspensionAppealSubmission: &whopsdk.CreateSuspensionAppealsRequestSuspensionAppealSubmission{
        Accounts: []*whopsdk.CreateSuspensionAppealsRequestSuspensionAppealSubmissionAccountsItem{
            &whopsdk.CreateSuspensionAppealsRequestSuspensionAppealSubmissionAccountsItem{
                ID: "biz_xxxxxxxxxxxxxx",
                SuspendedAt: "2026-01-01T12:00:00.000Z",
            },
        },
    },
}
client.SuspensionAppeals.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Direct subaccount ID, prefixed biz_. Required for platform API keys. Whop sessions may omit it for a personal appeal.
    
</dd>
</dl>

<dl>
<dd>

**suspensionAppealSubmission:** `*whopsdk.CreateSuspensionAppealsRequestSuspensionAppealSubmission` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SuspensionAppeals.Context() -> *whopsdk.SuspensionAppealContext</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns appeal eligibility, the declaration accepted on submission, and optional fulfillment evidence requests for a direct subaccount. Requires a platform account API key with company:suspend_child and account_id. Only the requested subaccount is included. After submission, use this endpoint to read the appeal status and decision.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ContextSuspensionAppealsRequest{}
client.SuspensionAppeals.Context(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Direct subaccount ID, prefixed biz_. Required for platform API keys. Whop sessions may omit it for a personal appeal.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Swaps
<details><summary><code>client.Swaps.List() -> *whopsdk.ListSwapsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the completed or pending swaps for an account or user — currently only the most recent one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListSwapsRequest{}
client.Swaps.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Business account whose swaps to list, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The caller's own user ID, prefixed `user_`, to list swaps in their personal account. Provide this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Swaps.Create(request) -> *whopsdk.CreateSwapsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Swaps one token for another in an account or user's wallet, or converts between their fiat balances. Crypto swaps finish in the background — retrieve the swap to follow its status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateSwapsRequest{
    FromToken: "usd",
    ToToken: "cad",
}
client.Swaps.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Business account that makes the swap, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*string` — Source token amount. Required for a crypto pair: a decimal amount, or `all` to swap the whole from_token balance in the account's wallet, read from the chain when the swap is created (any token but USDT). An amount above that balance is rejected when the balance can be read. For fiat pairs: the amount of from_token to convert; omit (along with to_amount) to repay the full negative to_token balance instead.
    
</dd>
</dl>

<dl>
<dd>

**fromChain:** `*whopsdk.CreateSwapsRequestFromChain` — Source chain name or chain ID. Defaults to the source token's chain when omitted.
    
</dd>
</dl>

<dl>
<dd>

**fromToken:** `string` — Source token contract address or ticker symbol, such as "USDT".
    
</dd>
</dl>

<dl>
<dd>

**slippageBps:** `*int` — Maximum slippage tolerance in basis points.
    
</dd>
</dl>

<dl>
<dd>

**toAmount:** `*string` — Fiat pairs only: sizes a partial repayment of the negative to_token balance, denominated in to_token. Must not exceed the debt. Mutually exclusive with amount.
    
</dd>
</dl>

<dl>
<dd>

**toChain:** `*whopsdk.CreateSwapsRequestToChain` — Destination chain name or chain ID. Defaults to the destination token's chain when omitted.
    
</dd>
</dl>

<dl>
<dd>

**toToken:** `string` — Destination token contract address or ticker symbol, such as "XAUT".
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The caller's own user ID, prefixed `user_`, to swap in their personal account. Provide this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Swaps.CreateQuote(request) -> *whopsdk.CreateQuoteSwapsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Previews the price of a swap before you create it. A fiat pair quotes the same rate creating the swap fills at; name the account with `account_id` or `user_id` to quote the rate for that account. No funds move, nothing is saved, and no authentication is required unless you name an account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateQuoteSwapsRequest{
    Amount: "100",
    FromToken: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
    ToToken: "0x1b64b9025eebb9a6239575df9ea4b9ac46d4d193",
}
client.Swaps.CreateQuote(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Fiat pairs only: business account to quote the swap for, prefixed `biz_`. Requires a credential with `payout:transfer_funds` on that account. Provide this, `user_id`, or neither for a public quote.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `string` — Source token amount.
    
</dd>
</dl>

<dl>
<dd>

**fromAddress:** `*string` — Source wallet address used for the quote.
    
</dd>
</dl>

<dl>
<dd>

**fromChain:** `*whopsdk.CreateQuoteSwapsRequestFromChain` — Source chain name or chain ID. Defaults to the source token's chain when omitted.
    
</dd>
</dl>

<dl>
<dd>

**fromToken:** `string` — Source token contract address or ticker symbol, such as "USDT".
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Metadata to include with the quote response.
    
</dd>
</dl>

<dl>
<dd>

**slippageBps:** `*int` — Maximum slippage tolerance in basis points.
    
</dd>
</dl>

<dl>
<dd>

**toAddress:** `*string` — Destination wallet address used for the quote.
    
</dd>
</dl>

<dl>
<dd>

**toChain:** `*whopsdk.CreateQuoteSwapsRequestToChain` — Destination chain name or chain ID. Defaults to the destination token's chain when omitted.
    
</dd>
</dl>

<dl>
<dd>

**toToken:** `string` — Destination token contract address or ticker symbol, such as "XAUT".
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Fiat pairs only: the caller's own user ID, prefixed `user_`, to quote the swap for their personal account. Provide this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Swaps.Retrieve(ID) -> *whopsdk.RetrieveSwapsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a swap and its status. Poll it after creating a crypto swap, which finishes in the background.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveSwapsRequest{
    ID: "id",
}
client.Swaps.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Swap ID returned from POST /swaps.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Team Members
<details><summary><code>client.TeamMembers.List() -> *whopsdk.ListTeamMembersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists team members, including pending invites. Pass `account_id` to list one account's team. Without it, a signed-in user can pass `user_id=me` to list their own joined memberships across accounts. The list has one for each account they can read. An API key without `account_id` lists the team of its own account. With `company:basic:read`, a user can list their own joined membership on one account. To do this, pass `status=joined` and their own `user_id` with the account ID. The `bounty:create` scope also allows listing `role=workforce` members. A signed-in Partner without `company:authorized_user:read` lists only their own joined membership and the members who report up to them. A member others report to gets the same list. Neither of them sees pending invites. Members with the view-only Partner role are listed after all other members.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListTeamMembersRequest{}
client.TeamMembers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return the team of this account, prefixed `biz_`. A signed-in user can omit it only with `user_id=me` or their own user ID. An API key that omits it gets its own account. `reports_to_id`, `direct_reports_min` and `direct_reports_max` need it.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListTeamMembersRequestStatus` — Only return members with this status: `joined` (accepted members) or `pending` (pending invites). Both are returned by default.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Only return the memberships of this user ID, prefixed `user_`. Pass `me` for the signed-in user.
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `*string` — Only return the memberships of these users, prefixed `user_`, at most 100. IDs that match no user are ignored. With `account_id=global`, a user can have one in each partner account. Can't be combined with `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**role:** `*whopsdk.ListTeamMembersRequestRole` — Only return members with this role. `custom` matches members on a dashboard-managed custom role.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Only return members whose name or username contains this text, and invites whose email contains it.
    
</dd>
</dl>

<dl>
<dd>

**reportsToID:** `*string` — Only return the direct reports of this team member, whose ID may start with `ausr_` or `mber_`. Pass the account ID, prefixed `biz_`, for the members who report to the business directly. Pending invites are excluded, and the list pages in `created_at` order without moving Partner-role members last.
    
</dd>
</dl>

<dl>
<dd>

**directReportsMin:** `*int` — Only return members with at least this many direct reports. Pending invites are excluded, and the list pages in `created_at` order without moving Partner-role members last.
    
</dd>
</dl>

<dl>
<dd>

**directReportsMax:** `*int` — Only return members with at most this many direct reports; `0` returns the people who manage no one. Pending invites are excluded, and the list pages in `created_at` order without moving Partner-role members last.
    
</dd>
</dl>

<dl>
<dd>

**teamLeadID:** `*string` — Only return this user, prefixed `user_`, and everyone under them in today's org chart: the same team the stats API's `team_lead_id` reads. With `account_id=global`, their line in every partner account where they hold a role. Pending invites are excluded, and the list pages in `created_at` order without moving Partner-role members last.
    
</dd>
</dl>

<dl>
<dd>

**hasReferredBusinesses:** `*bool` — When true, only members who referred at least one business for their account; when false, only members who referred none. Pending invites are excluded, and the list pages in `created_at` order without moving Partner-role members last.
    
</dd>
</dl>

<dl>
<dd>

**isPartner:** `*bool` — When true, only members and invites with the view-only Partner role. When false, only the ones without it.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return members added before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return members added after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListTeamMembersRequestOrder` — Field used to sort members. Members with the view-only Partner role are listed after all other members whichever way the list is sorted.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListTeamMembersRequestDirection` — Sort direction. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TeamMembers.Create(request) -> *whopsdk.TeamMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a member to an account's team with a system role. Identify them by exactly one of `user_id` or `email`. If the person has not yet accepted, or the email does not belong to a Whop account yet, an invitation is sent instead and the response is `202` with the pending team member, whose `status` is `pending` and whose id is prefixed `ausri_`. If they already have a pending invite, the request fails with a `400`. Granting the `workforce` role is also allowed with the `bounty:create` scope.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateTeamMembersRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Role: whopsdk.CreateTeamMembersRequestRoleSalesManager,
    UserID: whopsdk.String(
        "user_xxxxxxxxxxxxxx",
    ),
}
client.TeamMembers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Email address to invite. Mutually exclusive with `user_id`. If the email already belongs to a Whop account it is treated the same as passing that account's `user_id`; otherwise a pending invite is created for the email.
    
</dd>
</dl>

<dl>
<dd>

**role:** `whopsdk.CreateTeamMembersRequestRole` — The system role to grant. Custom roles cannot be granted through the API. The Partner role provides view-only access.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user to add to the team, prefixed `user_`. Mutually exclusive with `email`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TeamMembers.Retrieve(ID) -> *whopsdk.TeamMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a team member or pending invite by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveTeamMembersRequest{
    ID: "id",
}
client.TeamMembers.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Team member ID. Accepted members have an ID starting with `ausr_` or `mber_`, and pending invites one starting with `ausri_`. Treat it as opaque.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TeamMembers.Delete(ID) -> *whopsdk.DeleteTeamMembersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes a team member from the account, or revokes a pending invite when given an `ausri_` ID. A user session may delete its own membership to leave the team without the delete scope. Removing a member on the `workforce` role is also allowed with the `bounty:create` scope. The account owner cannot be removed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteTeamMembersRequest{
    ID: "id",
}
client.TeamMembers.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Team member ID. Accepted members have an ID starting with `ausr_` or `mber_`, and pending invites one starting with `ausri_`. Treat it as opaque.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TeamMembers.Update(ID, request) -> *whopsdk.TeamMember</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes a team member's system role. Requires a user session — account API keys cannot change member roles. The account owner's role cannot be changed, and you cannot change your own role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateTeamMembersRequest{
    ID: "id",
}
client.TeamMembers.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Team member ID. Accepted members have an ID starting with `ausr_` or `mber_`, and pending invites one starting with `ausri_`. Treat it as opaque.
    
</dd>
</dl>

<dl>
<dd>

**role:** `*whopsdk.UpdateTeamMembersRequestRole` — The system role to grant. Custom roles cannot be granted through the API. The Partner role provides view-only access.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Trades
<details><summary><code>client.Trades.List() -> *whopsdk.ListTradesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists trades you can access, newest first. User credentials see their own trades and those of accounts they belong to, including subaccounts; account credentials see their account and its subaccounts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListTradesRequest{}
client.Trades.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Only return trades for this account or user, prefixed `biz_` or `user_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListTradesRequestStatus` — Only return trades with this status.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*whopsdk.ListTradesRequestType` — Only return trades of this type.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListTradesRequestOrder` — Field to sort by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListTradesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Trades.Create(request) -> *whopsdk.Trade</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Places an order, closes a perpetual position, or deposits to or withdraws from the trading balance, from the Whop-managed wallet of an account or user. Answers `201` with the trade in `pending`; it runs in the background, so read it with `GET /trades/:id` until its `status` is `completed`, `failed` or `in_review`. Trades run alongside each other, except a second order on one market at a different leverage, which answers `409`. A retry with the same `Idempotency-Key` returns the same trade.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateTradesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    Type: whopsdk.CreateTradesRequestTypeClose,
}
client.Trades.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account or user whose wallet trades, prefixed `biz_` or `user_`.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*string` — Only for a deposit or withdraw, and required for both. For a deposit, the USDT0 to send from the wallet, with at most 6 decimals. For a withdraw, the USDC to send back, at least 1 with at most 6 decimals, or `all`.
    
</dd>
</dl>

<dl>
<dd>

**clientOrderID:** `*string` — Only for an order. Your own ID for the trade, 1 to 128 characters, unique for the account. Sending it again with the same order returns the same trade; with a different order it answers `409`.
    
</dd>
</dl>

<dl>
<dd>

**instrumentType:** `*whopsdk.CreateTradesRequestInstrumentType` — `perpetual` or `spot`. Required for an order. A spot order is a market order that swaps in the wallet and does not use the trading balance.
    
</dd>
</dl>

<dl>
<dd>

**leverage:** `*int` — Only for a perpetual order. The cross leverage, from 1 to the market's maximum. Required unless `reduce_only`; not accepted on a reduce-only order.
    
</dd>
</dl>

<dl>
<dd>

**market:** `*string` — The market: a perpetual such as `BTC` or `xyz:TSLA`, or for spot an asset the wallet can swap into, such as `BTC` or `XAUT`. Required for an order or close, and a close takes only a perpetual; not accepted for a deposit or withdraw.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]string` — Only for an order. Free-form string-to-string annotations: up to 50 keys of at most 40 characters, values up to 500 characters.
    
</dd>
</dl>

<dl>
<dd>

**notional:** `*string` — Only for an order. The order value in USD, as a decimal string; the size is rounded down to the market's decimals. Send exactly one of `size` or `notional`; a spot buy takes `notional`, the USDT0 to spend.
    
</dd>
</dl>

<dl>
<dd>

**orderType:** `*whopsdk.CreateTradesRequestOrderType` — `market` fills now within `slippage_bps` of the mid price, and anything unfilled is canceled; `limit` fills at `price` or better, and how long it stays on the book follows `time_in_force`. `take_profit` and `stop_loss` reduce the open perpetual position with a market order once the price crosses `trigger_price`; the trade stays `processing` until then. Required for an order.
    
</dd>
</dl>

<dl>
<dd>

**price:** `*string` — Only for an order. The limit price in USD, as a decimal string Hyperliquid accepts without rounding. Required for a limit order; not accepted for a market order.
    
</dd>
</dl>

<dl>
<dd>

**reduceOnly:** `*bool` — Only for a perpetual order. Only reduce an open position; defaults to `false`. A reduce-only order takes no `leverage`.
    
</dd>
</dl>

<dl>
<dd>

**side:** `*whopsdk.CreateTradesRequestSide` — `buy` or `sell`. Required for an order, except a `take_profit` or `stop_loss`, where it defaults to the side that reduces the position.
    
</dd>
</dl>

<dl>
<dd>

**size:** `*string` — Only for an order. The size in units of the market, as a decimal string, with at most the market's size decimals. Send exactly one of `size` or `notional`; a spot sell takes `size`. A perpetual order must be worth at least 10 USD, unless reduce-only. A `take_profit` or `stop_loss` takes `size` or nothing for the whole position, and a set `size` must be worth at least 10 USD at `trigger_price`.
    
</dd>
</dl>

<dl>
<dd>

**slippageBps:** `*int` — Only for a market order or a close. The worst price as basis points from the mid price, from 1 to 1000; defaults to 100 for a perpetual, and to the swap route's own default for spot.
    
</dd>
</dl>

<dl>
<dd>

**stopLoss:** `*whopsdk.CreateTradesRequestStopLoss` — Only for a perpetual order that opens or adds to a position. A stop-loss for the order's full size, armed once the order fills and sent with it as its own trade, whose `parent_id` is this trade.
    
</dd>
</dl>

<dl>
<dd>

**takeProfit:** `*whopsdk.CreateTradesRequestTakeProfit` — Only for a perpetual order that opens or adds to a position. A take-profit for the order's full size, armed once the order fills and sent with it as its own trade, whose `parent_id` is this trade.
    
</dd>
</dl>

<dl>
<dd>

**timeInForce:** `*whopsdk.CreateTradesRequestTimeInForce` — Only for a perpetual limit order. `good_til_canceled` rests on the book until it fills; `add_liquidity_only` is canceled instead of filling at once; `immediate_or_cancel` fills what it can now and cancels the rest. Defaults to `good_til_canceled`. The trade stays `processing` while the order rests.
    
</dd>
</dl>

<dl>
<dd>

**triggerPrice:** `*string` — Required for a `take_profit` or `stop_loss`, and only for them. The USD price, as a decimal string Hyperliquid accepts without rounding, at which it sends a market order. Closing a long, a take-profit triggers above the current price and a stop-loss below; closing a short, the reverse. It is always reduce-only, needs an open position, and takes no `price`, `notional`, `leverage`, `time_in_force` or `slippage_bps`.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `whopsdk.CreateTradesRequestType` — `order` places one order. A perpetual order trades from the trading balance, setting cross `leverage` first; when the balance is short, it bridges the USDT0 it needs from the wallet first. A spot order swaps between USDT0 and the asset in the wallet. `deposit` bridges `amount` USDT0 from the wallet to the trading balance. `withdraw` sends `amount` USDC (or `all`) from the trading balance back to the wallet. `close` closes the whole position in `market` with a market reduce-only order; when the account is then flat, a `withdraw` trade sends the trading balance back to the wallet.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Trades.Retrieve(ID) -> *whopsdk.Trade</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a trade. Read it until its `status` is `completed`, `failed` or `in_review`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveTradesRequest{
    ID: "id",
}
client.Trades.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Trade ID, prefixed `tint_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Trades.Cancel(ID) -> *whopsdk.Trade</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels the order of a trade while it rests on the book, such as a `good_til_canceled` limit order. Answers with the trade still `processing`; read it with `GET /trades/:id` until its `status` is `completed` or `failed`. A part that filled before the cancel landed stays filled, and money bridged in for an order that did not fill goes back to the wallet. Calling it again sends no second cancel. Answers `409` when the trade has no order on the book.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelTradesRequest{
    ID: "id",
}
client.Trades.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Trade ID, prefixed `tint_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Transfers
<details><summary><code>client.Transfers.List() -> *whopsdk.ListTransfersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the transfers you can see, sent or received, newest first by default. Optional account filters narrow the results.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListTransfersRequest{}
client.Transfers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**originID:** `*string` — Filter to transfers sent from this account.
    
</dd>
</dl>

<dl>
<dd>

**destinationID:** `*string` — Filter to transfers received by this account.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListTransfersRequestOrder` — Sort column. Defaults to created_at.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListTransfersRequestDirection` — Sort direction. Defaults to desc.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only transfers created strictly before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only transfers created strictly after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Transfers.Create(request) -> *whopsdk.CreateTransfersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Moves money between Whop balances or funds a claim link anyone with the URL can redeem. The `type` you send decides which object comes back.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateTransfersRequestBody{
    Balance: &whopsdk.CreateTransfersRequestBodyBalance{
        Amount: 25,
        Currency: "usd",
        DestinationID: "user_xxxxxxxxxxxxxx",
        OriginID: "biz_xxxxxxxxxxxxxx",
    },
}
client.Transfers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*whopsdk.CreateTransfersRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Transfers.ListRecipients() -> *whopsdk.ListRecipientsTransfersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the people and accounts you can send money to from a balance. Pass a result's ID as `destination_id` when creating a transfer.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListRecipientsTransfersRequest{
    OriginID: "origin_id",
}
client.Transfers.ListRecipients(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**originID:** `string` — The account sending the money: an account ID (`biz_`), or a user ID (`user_`) for that user's own personal balance.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search anyone on Whop by name or username, plus your own accounts by name or ID. An exact account ID (`biz_`), user ID (`user_`), or username returns that recipient first. An ID or an `@username` returns only that recipient. Omit it to get the team around the balance, the people you follow, and your own accounts. The list is the same whether the balance belongs to an account or to you. Searching from a `biz_` origin additionally requires the member:basic:read scope. A credential scoped to a single account is the exception to the search itself: it only ever sees that account's own people. Complete email addresses return no matches. Search results are limited to 20 recipients.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Transfers.Retrieve(ID) -> *whopsdk.RetrieveTransfersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single transfer.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveTransfersRequest{
    ID: "id",
}
client.Transfers.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The transfer ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users
<details><summary><code>client.Users.List() -> *whopsdk.ListUsersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Searches for users by name or username, ranked by social proximity to the authenticated user. Without a `query`, returns the user's most recently followed users.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListUsersRequest{}
client.Users.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**contextChannelID:** `*string` — Prioritize people relevant to this channel for mentions. Results remain global; channel access is required.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — A search term to filter users by name or username.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Me() -> *whopsdk.User</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the authenticated user. Same as `GET /users/:id` with the reserved id `me`: the self view, where self-only fields such as `email`, `balance`, and `cards` can be populated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.MeUsersRequest{}
client.Users.Me(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeTrading:** `*bool` — Also return the trading account under `trading`: its address, a snapshot of its margin and open positions, and its Hyperliquid WebSocket subscriptions. Only honored on the self view (me) with crypto_wallet:trade:read, crypto_wallet:trade, or crypto_wallet:manage permission and an Ethereum wallet.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — When set, returns your account-specific profile overrides for this account.
    
</dd>
</dl>

<dl>
<dd>

**includeBalance:** `*bool` — Compute live wallet and owned-account balances (default true). Set false for identity-only reads. Ignored for callers without balance-read scope.
    
</dd>
</dl>

<dl>
<dd>

**includeBalanceHistory:** `*bool` — Also compute your balance history (opt-in; runs a heavier query). Ignored for callers without balance-read scope.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Balance-history window start, ISO 8601 date or datetime. Defaults to 30 days ago. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — Balance-history window end, ISO 8601 date or datetime. Defaults to now. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*whopsdk.MeUsersRequestInterval` — Balance-history point granularity. Defaults to `day`. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA time zone the balance-history points are bucketed in. Defaults to `UTC`. Only used with `include_balance_history`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.UpdateMe(request) -> *whopsdk.User</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the authenticated user's global profile, or their profile override for an account when `account_id` is given. Not available to API keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateMeUsersRequest{}
client.Users.UpdateMe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — When set, updates the authenticated user's profile override for this account instead of their global profile.
    
</dd>
</dl>

<dl>
<dd>

**banner:** `*whopsdk.UpdateMeUsersRequestBanner` 
    
</dd>
</dl>

<dl>
<dd>

**bio:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**dateOfBirth:** `*time.Time` — The user's date of birth as an ISO 8601 date, like `1998-04-23`. The user must be at least 13. Global profile only; refused with `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**profilePicture:** `*whopsdk.UpdateMeUsersRequestProfilePicture` 
    
</dd>
</dl>

<dl>
<dd>

**username:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Retrieve(ID) -> *whopsdk.User</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a user by `user_` tag or username, or the authenticated user with the reserved id `me`. Self-only fields such as `email`, `balance`, and `earnings_usd` are populated only when the id is `me`, and are always `null` when addressing a user by tag or username.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveUsersRequest{
    ID: "id",
}
client.Users.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — User ID (prefixed `user_`), username, or `me` for the authenticated user.
    
</dd>
</dl>

<dl>
<dd>

**includeTrading:** `*bool` — Also return the trading account under `trading`: its address, a snapshot of its margin and open positions, and its Hyperliquid WebSocket subscriptions. Only honored on the self view (me) with crypto_wallet:trade:read, crypto_wallet:trade, or crypto_wallet:manage permission and an Ethereum wallet.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — When set, returns the user's account-specific profile overrides for this account.
    
</dd>
</dl>

<dl>
<dd>

**includeBalance:** `*bool` — Compute live wallet and owned-account balances on the self view (default true). Set false for identity-only reads. Ignored when the id is not `me` or the caller lacks balance-read scope.
    
</dd>
</dl>

<dl>
<dd>

**includeBalanceHistory:** `*bool` — Also compute your balance history (opt-in; runs a heavier query). Only applies when the id is `me`; ignored for callers without balance-read scope.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Balance-history window start, ISO 8601 date or datetime. Defaults to 30 days ago. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — Balance-history window end, ISO 8601 date or datetime. Defaults to now. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*whopsdk.RetrieveUsersRequestInterval` — Balance-history point granularity. Defaults to `day`. Only used with `include_balance_history`.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA time zone the balance-history points are bucketed in. Defaults to `UTC`. Only used with `include_balance_history`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Update(ID, request) -> *whopsdk.User</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a user, addressed by `user_` tag, username, or the reserved id `me` for the authenticated user. A user token updates their own global profile; an API key updates the user's profile override for the account in `account_id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateUsersRequest{
    ID: "id",
}
client.Users.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — User ID (prefixed `user_`), username, or `me` for the authenticated user.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — The account whose profile override to update. Required for API key callers.
    
</dd>
</dl>

<dl>
<dd>

**banner:** `*whopsdk.UpdateUsersRequestBanner` 
    
</dd>
</dl>

<dl>
<dd>

**bio:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**dateOfBirth:** `*time.Time` — The user's date of birth as an ISO 8601 date, like `1998-04-23`. The user must be at least 13. Global profile only; refused with `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**profilePicture:** `*whopsdk.UpdateUsersRequestProfilePicture` 
    
</dd>
</dl>

<dl>
<dd>

**username:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.CheckAccess(ID, ResourceID) -> *whopsdk.CheckAccessUsersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Checks whether a user has access to an account, product, or experience the caller can reach.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CheckAccessUsersRequest{
    ID: "id",
    ResourceID: "resource_id",
}
client.Users.CheckAccess(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The user_ tag or username to check access for.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `string` — An account (biz_), product (prod_), or experience (exp_) ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.RecommendActions(ID) -> *whopsdk.RecommendActionsUsersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the recommended actions computed for the authenticated user, such as starting a business. You can only list your own recommended actions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RecommendActionsUsersRequest{
    ID: "id",
}
client.Users.RecommendActions(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — `me`, or the authenticated user's own `user_` tag or username.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Variants
<details><summary><code>client.Variants.List() -> *whopsdk.ListVariantsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists an account's variants, leaving out variants generated for a legacy invoice; retrieve one of those by ID. To list a product's public, buyable variants without authentication, omit `account_id` and pass `product_ids`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListVariantsRequest{
    ReleaseMethods: []*string{
        whopsdk.String(
            "buy_now",
        ),
    },
    Visibilities: []*string{
        whopsdk.String(
            "visible",
        ),
    },
    BillingTypes: []*string{
        whopsdk.String(
            "renewal",
        ),
    },
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxxx",
        ),
    },
    Sku: whopsdk.String(
        "TEE-LARGE-BLUE",
    ),
    PresentmentCurrency: whopsdk.String(
        "auto",
    ),
    IPAddress: whopsdk.String(
        "203.0.113.7",
    ),
    PresentmentCountry: whopsdk.String(
        "JP",
    ),
}
client.Variants.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account to list variants for. Required unless `product_ids` is provided for a public product-variant read.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListVariantsRequestDirection` — The sort direction for results. Defaults to descending.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListVariantsRequestOrder` — The field to sort results by. Defaults to created_at.
    
</dd>
</dl>

<dl>
<dd>

**releaseMethods:** `*string` — Filter to only variants matching these release methods.
    
</dd>
</dl>

<dl>
<dd>

**visibilities:** `*string` — Filter to only variants matching these visibility states.
    
</dd>
</dl>

<dl>
<dd>

**billingTypes:** `*string` — Filter to only variants matching these billing types.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Filter to only variants belonging to these product identifiers. When `account_id` is omitted, this is required and the response is publicly readable: only visible, non-invoice variants are returned.
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` — Filter to only variants with this stock keeping unit. The match is on the full value and is not case-sensitive.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return variants created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return variants created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCurrency:** `*string` — The currency to state each variant's prices in. Omit it, or send null, for each variant's own currency. `auto` states them in the currency of the country Whop places the buyer in: by `ip_address` when your server sends one, and by the request's own IP address otherwise. To choose that country instead, send `presentment_country` in place of this. A three-letter ISO 4217 code, such as `eur`, states them in that currency. A variant converts only where a payment quote for it would be priced in that currency, and stays in its own currency otherwise: a renewing variant, one with adaptive pricing off, a currency no payment method can collect, or `auto` for a buyer Whop cannot place in a country. Converted prices are an estimate at the current exchange rate. Nothing is held: the payment quote the buyer pays from fixes the rate.
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` — The buyer's IP address, when your server reads on their behalf. Needs an API key; any other caller is placed by its own request. Where `presentment_currency` `auto` finds the buyer's local currency, and where a payment method must be able to collect it.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCountry:** `*string` — The country to state each variant's prices for, as an ISO 3166-1 alpha-2 code such as `JP`, when the buyer chose one: a store's country picker. States them in the currency `auto` would for a buyer in that country, so send it instead of `presentment_currency`, never with it. Whether a payment method can collect that currency is still judged where the buyer is: by `ip_address`, else by the request's own IP address. A country Whop has no currency for is ignored, and the prices are stated as `auto` would state them.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Variants.Create(request) -> *whopsdk.Variant</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a pricing variant for a product, defining the billing interval, price, and availability customers buy it with.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateVariantsRequest{}
client.Variants.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account to create this variant for. Required when authenticating as a user; an account API key supplies its own account.
    
</dd>
</dl>

<dl>
<dd>

**adaptivePricingEnabled:** `*bool` — Whether this variant accepts local currency payments via adaptive pricing.
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleQuantity:** `*bool` — Whether more than one unit can be purchased in an order. Renewal variants cannot enable it. When `false`, checkouts, carts, and invoices reject a quantity above 1.
    
</dd>
</dl>

<dl>
<dd>

**attributes:** `map[string]any` — Attribute values that make this variant one variant of its product, as a map of attribute name to value, e.g. `{"size": "Large", "color": "Blue"}`. Names are normalized to snake_case identifiers (`Ring Size` becomes `ring_size`) and come back in alphabetical order. Every variant on a product must carry the same attribute names and a distinct set of values. Send `null` to make the variant an ordinary pricing option again.
    
</dd>
</dl>

<dl>
<dd>

**billingPeriod:** `*int` — Recurring billing interval in days, such as 30 for monthly or 365 for annual.
    
</dd>
</dl>

<dl>
<dd>

**billingType:** `*string` — Variant billing type, such as `one_time` or `renewal`.
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountIntervals:** `*int` — How long the retention discount lasts: `0` forever, `1` the next payment only, or a number of calendar months from when the customer accepts it. Required when `offer_cancel_discount` is true.
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountPercentage:** `*int` — Percentage taken off each discounted renewal, as a whole number from 1 to 100. Required when `offer_cancel_discount` is true.
    
</dd>
</dl>

<dl>
<dd>

**checkoutStyling:** `map[string]any` — Checkout styling overrides for this variant.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The three-letter ISO currency code for the variant's pricing. Defaults to USD.
    
</dd>
</dl>

<dl>
<dd>

**customFields:** `[]*whopsdk.CreateVariantsRequestCustomFieldsItem` — An array of custom field definitions to collect from customers at checkout. On update, omitting this field leaves existing custom fields unchanged. Send an empty array to clear them.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A text description of the variant displayed to customers on the product page.
    
</dd>
</dl>

<dl>
<dd>

**expirationDays:** `*int` — Access duration in days before the membership expires.
    
</dd>
</dl>

<dl>
<dd>

**image:** `*whopsdk.CreateVariantsRequestImage` — An image displayed on the product page to represent this variant.
    
</dd>
</dl>

<dl>
<dd>

**initialPrice:** `*float64` — Initial amount charged in the variant's currency, e.g. 10.43 for $10.43. A paid fiat variant charges at least 1.00 in its currency; use 0 for free.
    
</dd>
</dl>

<dl>
<dd>

**internalNotes:** `*string` — Private notes visible only to the account owner. Not shown to customers.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value pairs to store on the variant. Included in webhook payloads for payment and membership events. Max 50 keys, 100 chars per key, 500 chars per string value. The reserved keys `custom_cta` (a checkout call-to-action button label — one of the product custom CTA values, e.g. `subscribe`, `get_offer`) and `custom_cta_url` (a URL the button links to; web or `tel:`) override the product's call to action for this variant and are validated on save.
    
</dd>
</dl>

<dl>
<dd>

**offerCancelDiscount:** `*bool` — Whether to offer a retention discount when a customer attempts to cancel.
    
</dd>
</dl>

<dl>
<dd>

**overrideTaxType:** `*string` — Override the default tax classification for this specific variant.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.CreateVariantsRequestPaymentMethodConfiguration` — Explicit payment method configuration for the variant. When not provided, the account's defaults apply. Send at least one of `enabled` or `disabled`; an omitted one is empty.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — The unique identifier of the product to attach this variant to.
    
</dd>
</dl>

<dl>
<dd>

**releaseMethod:** `*string` — Sales method for this variant.
    
</dd>
</dl>

<dl>
<dd>

**renewalPrice:** `*float64` — The amount charged each billing period for recurring variants, in the variant's currency. A paid fiat variant charges at least 1.00 in its currency.
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` — Stock keeping unit for this variant. Maximum 100 characters. Free text, not enforced unique.
    
</dd>
</dl>

<dl>
<dd>

**splitPayRequiredPayments:** `*int` — Installment payments required before the subscription pauses, from 2 to 115. Only valid on `renewal` variants.
    
</dd>
</dl>

<dl>
<dd>

**stock:** `*int` — The maximum number of units available for purchase. Ignored when unlimited_stock is true.
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.CreateVariantsRequestThreeDsLevel` — 3D Secure behavior for supported on-session card payments. `mandate_challenge` requires a 3DS challenge before payment processing; `mandate_if_required` mandates a challenge only when the payment processor requires it; `frictionless_if_required` uses the regular frictionless 3DS flow. Payments of $1,000 or more use `mandate_if_required` unless `mandate_challenge` is selected. Risk and authentication recovery requirements can override the preference. Send `null` to inherit the account default.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the variant shown to customers on the product page. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**trialPeriodDays:** `*int` — Free trial duration before the first recurring charge.
    
</dd>
</dl>

<dl>
<dd>

**unlimitedStock:** `*bool` — Whether the variant has unlimited stock. When true, the stock field is ignored.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` — Whether the variant is visible to customers or hidden from public view.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Variants.Retrieve(ID) -> *whopsdk.Variant</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a variant. Requires no authentication; fields that need a permission are `null` for callers without it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveVariantsRequest{
    ID: "id",
    PresentmentCurrency: whopsdk.String(
        "auto",
    ),
    IPAddress: whopsdk.String(
        "203.0.113.7",
    ),
    PresentmentCountry: whopsdk.String(
        "JP",
    ),
}
client.Variants.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCurrency:** `*string` — The currency to state each variant's prices in. Omit it, or send null, for each variant's own currency. `auto` states them in the currency of the country Whop places the buyer in: by `ip_address` when your server sends one, and by the request's own IP address otherwise. To choose that country instead, send `presentment_country` in place of this. A three-letter ISO 4217 code, such as `eur`, states them in that currency. A variant converts only where a payment quote for it would be priced in that currency, and stays in its own currency otherwise: a renewing variant, one with adaptive pricing off, a currency no payment method can collect, or `auto` for a buyer Whop cannot place in a country. Converted prices are an estimate at the current exchange rate. Nothing is held: the payment quote the buyer pays from fixes the rate.
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` — The buyer's IP address, when your server reads on their behalf. Needs an API key; any other caller is placed by its own request. Where `presentment_currency` `auto` finds the buyer's local currency, and where a payment method must be able to collect it.
    
</dd>
</dl>

<dl>
<dd>

**presentmentCountry:** `*string` — The country to state each variant's prices for, as an ISO 3166-1 alpha-2 code such as `JP`, when the buyer chose one: a store's country picker. States them in the currency `auto` would for a buyer in that country, so send it instead of `presentment_currency`, never with it. Whether a payment method can collect that currency is still judged where the buyer is: by `ip_address`, else by the request's own IP address. A country Whop has no currency for is ignored, and the prices are stated as `auto` would state them.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Variants.Delete(ID) -> *whopsdk.DeleteVariantsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a variant from a product. It stops selling immediately; existing memberships on it are unaffected.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteVariantsRequest{
    ID: "id",
}
client.Variants.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Variants.Update(ID, request) -> *whopsdk.Variant</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a variant's pricing, billing interval, visibility, stock, and other settings. While `unpaid_invoice_count` is above `0`, a change to the prices, billing period, trial, number of payments, currency or billing type returns a `400`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateVariantsRequest{
    ID: "id",
}
client.Variants.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**adaptivePricingEnabled:** `*bool` — Whether this variant accepts local currency payments via adaptive pricing.
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleQuantity:** `*bool` — Whether more than one unit can be purchased in an order. Renewal variants cannot enable it. When `false`, checkouts, carts, and invoices reject a quantity above 1.
    
</dd>
</dl>

<dl>
<dd>

**attributes:** `map[string]any` — Attribute values that make this variant one variant of its product, as a map of attribute name to value, e.g. `{"size": "Large", "color": "Blue"}`. Names are normalized to snake_case identifiers (`Ring Size` becomes `ring_size`) and come back in alphabetical order. Every variant on a product must carry the same attribute names and a distinct set of values. Send `null` to make the variant an ordinary pricing option again.
    
</dd>
</dl>

<dl>
<dd>

**billingPeriod:** `*int` — Recurring billing interval in days, such as 30 for monthly or 365 for annual.
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountIntervals:** `*int` — How long the retention discount lasts: `0` forever, `1` the next payment only, or a number of calendar months from when the customer accepts it. Required when `offer_cancel_discount` is true.
    
</dd>
</dl>

<dl>
<dd>

**cancelDiscountPercentage:** `*int` — Percentage taken off each discounted renewal, as a whole number from 1 to 100. Required when `offer_cancel_discount` is true.
    
</dd>
</dl>

<dl>
<dd>

**checkoutStyling:** `map[string]any` — Checkout styling overrides for this variant.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The three-letter ISO currency code for the variant's pricing. Defaults to USD.
    
</dd>
</dl>

<dl>
<dd>

**customFields:** `[]*whopsdk.UpdateVariantsRequestCustomFieldsItem` — An array of custom field definitions to collect from customers at checkout. On update, omitting this field leaves existing custom fields unchanged. Send an empty array to clear them.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A text description of the variant displayed to customers on the product page.
    
</dd>
</dl>

<dl>
<dd>

**expirationDays:** `*int` — Access duration in days before the membership expires.
    
</dd>
</dl>

<dl>
<dd>

**image:** `*whopsdk.UpdateVariantsRequestImage` — An image displayed on the product page to represent this variant.
    
</dd>
</dl>

<dl>
<dd>

**initialPrice:** `*float64` — Initial amount charged in the variant's currency, e.g. 10.43 for $10.43. A paid fiat variant charges at least 1.00 in its currency; use 0 for free.
    
</dd>
</dl>

<dl>
<dd>

**internalNotes:** `*string` — Private notes visible only to the account owner. Not shown to customers.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value pairs to store on the variant. Included in webhook payloads for payment and membership events. Max 50 keys, 100 chars per key, 500 chars per string value. The reserved keys `custom_cta` (a checkout call-to-action button label — one of the product custom CTA values, e.g. `subscribe`, `get_offer`) and `custom_cta_url` (a URL the button links to; web or `tel:`) override the product's call to action for this variant and are validated on save.
    
</dd>
</dl>

<dl>
<dd>

**offerCancelDiscount:** `*bool` — Whether to offer a retention discount when a customer attempts to cancel.
    
</dd>
</dl>

<dl>
<dd>

**overrideTaxType:** `*string` — Override the default tax classification for this specific variant.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodConfiguration:** `*whopsdk.UpdateVariantsRequestPaymentMethodConfiguration` — Explicit payment method configuration for the variant. When not provided, the account's defaults apply. Send at least one of `enabled` or `disabled`; an omitted one is empty.
    
</dd>
</dl>

<dl>
<dd>

**releaseMethod:** `*string` — Sales method for this variant.
    
</dd>
</dl>

<dl>
<dd>

**renewalPrice:** `*float64` — The amount charged each billing period for recurring variants, in the variant's currency. A paid fiat variant charges at least 1.00 in its currency.
    
</dd>
</dl>

<dl>
<dd>

**sku:** `*string` — Stock keeping unit for this variant. Maximum 100 characters. Free text, not enforced unique.
    
</dd>
</dl>

<dl>
<dd>

**splitPayRequiredPayments:** `*int` — Installment payments required before the subscription pauses, from 2 to 115. Only valid on `renewal` variants.
    
</dd>
</dl>

<dl>
<dd>

**stock:** `*int` — The maximum number of units available for purchase. Ignored when unlimited_stock is true.
    
</dd>
</dl>

<dl>
<dd>

**stockAdjustment:** `*int` — The number of units to add to the current stock. Use a negative number to remove units. The change applies after the other changes in this request, to the stock at that time. This keeps a sale made at the same time. Do not send 0, and do not send it with `stock`. A variant with unlimited stock, or a change that takes the stock below 0, returns a `409`.
    
</dd>
</dl>

<dl>
<dd>

**strikeThroughInitialPrice:** `*float64` — A comparison price displayed with a strikethrough for the initial price.
    
</dd>
</dl>

<dl>
<dd>

**strikeThroughRenewalPrice:** `*float64` — A comparison price displayed with a strikethrough for the renewal price.
    
</dd>
</dl>

<dl>
<dd>

**threeDsLevel:** `*whopsdk.UpdateVariantsRequestThreeDsLevel` — 3D Secure behavior for supported on-session card payments. `mandate_challenge` requires a 3DS challenge before payment processing; `mandate_if_required` mandates a challenge only when the payment processor requires it; `frictionless_if_required` uses the regular frictionless 3DS flow. Payments of $1,000 or more use `mandate_if_required` unless `mandate_challenge` is selected. Risk and authentication recovery requirements can override the preference. Send `null` to inherit the account default.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — The display name of the variant shown to customers on the product page. Maximum 80 characters.
    
</dd>
</dl>

<dl>
<dd>

**trialPeriodDays:** `*int` — Free trial duration before the first recurring charge.
    
</dd>
</dl>

<dl>
<dd>

**unlimitedStock:** `*bool` — Whether the variant has unlimited stock. When true, the stock field is ignored.
    
</dd>
</dl>

<dl>
<dd>

**visibility:** `*string` — Whether the variant is visible to customers or hidden from public view.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Variants.CalculateTax(ID, request) -> *whopsdk.CalculateTaxVariantsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deprecated. Quote tax with `POST /payment_quotes` instead. Previews tax for a variant before checkout, based on the buyer's location.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CalculateTaxVariantsRequest{
    ID: "id",
    Address: &whopsdk.CalculateTaxVariantsRequestAddress{
        Country: "DE",
        PostalCode: whopsdk.String(
            "10115",
        ),
    },
}
client.Variants.CalculateTax(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Variant ID, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**address:** `*whopsdk.CalculateTaxVariantsRequestAddress` — Buyer billing address used for tax calculation. Provide either `address.country` or `ip_address`; include state and postal code when available for more accurate results.
    
</dd>
</dl>

<dl>
<dd>

**ipAddress:** `*string` — Buyer IP address used to infer location when no billing address is provided.
    
</dd>
</dl>

<dl>
<dd>

**taxIDs:** `[]*whopsdk.CalculateTaxVariantsRequestTaxIDsItem` — Optional buyer tax ID for B2B exemptions. At most one entry is supported.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Verifications
<details><summary><code>client.Verifications.List() -> *whopsdk.ListVerificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the verifications for an account or user, including their status and any required actions. Platforms list their own and every subaccount's verifications at once with `include_subaccounts`; each one's `account_ids` names its account, and a verification shared by several accounts appears once for each.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListVerificationsRequest{}
client.Verifications.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Business account whose verifications you want to list, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The caller's own user ID, prefixed `user_`, to list personal verifications. Provide this or `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**includeSubaccounts:** `*bool` — Also cover the account's subaccounts. Requires `account_id`, and is a 400 without it. Lists the verifications of the account and every subaccount in account order, oldest account first, paging forward; `status`, `order`, `direction`, `last` and `before` are a 400. Leaves out removed subaccounts and ones you can't read verifications on. A page can hold fewer than `first` verifications while `has_next_page` is `true`; keep following `end_cursor`. On a subaccount, lists only that account's verifications.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListVerificationsRequestOrder` — Field used to sort returned verifications.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListVerificationsRequestDirection` — Sort direction for returned verifications.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Verifications.Create(request) -> *whopsdk.CreateVerificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts a hosted verification session for an account or user, or returns the active session when one already exists; any fields you send prefill it. To skip the hosted session, send `documents` to verify the person from files in this request, `share_token` to reuse a verification another Sumsub account completed, or `verification_id` to reuse one the signed-in user completed on Whop. For a business, `documents` and `owners` add company formation documents and owners to the verification, and once everything is in this call sends the business for review — call it again after Update Verification to send it. Until then it stays `pending` and the hosted session collects anything left out. Once the account has an `approved` verification, every mode except `verification_id` is rejected — unlink it first to start a new one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateVerificationsRequest{
    Body: &whopsdk.CreateVerificationsRequestBody{
        Individual: &whopsdk.CreateVerificationsRequestBodyIndividual{},
    },
}
client.Verifications.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Business account whose identity you want to verify, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The caller's own user ID, prefixed `user_`, for a personal verification. Provide this or `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*whopsdk.CreateVerificationsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Verifications.Retrieve(ID) -> *whopsdk.RetrieveVerificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a verification by ID, including its status and any information or documents still required.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveVerificationsRequest{
    ID: "id",
}
client.Verifications.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Verification profile ID, prefixed `idpf_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Verifications.Delete(ID) -> *whopsdk.DeleteVerificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unlinks a verification from the accounts where you have write access. The verification and its provider records stay on file. You can unlink a verification when its `available_actions` include `unlink`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteVerificationsRequest{
    ID: "id",
}
client.Verifications.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Verification profile ID, prefixed `idpf_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account ID, prefixed `biz_`. Pass it to unlink the verification from this account only.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Verifications.Update(ID, request) -> *whopsdk.UpdateVerificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates profile details or submits answers for items returned in `requested_information`. Approved verifications from a supported provider can update names, birth date, phone, country, address, business name, business structure, and tax IDs. The verification returns to review without creating a new verification. Owners, documents, and registration details remain locked after approval. Business verifications can update details, `documents`, and `owners` while still collecting information. Call Create Verification again after completing the details to send the business for review. During review, `registration_number`, `incorporation_date`, `place_of_incorporation`, and `documents` are refused. Owners can still be added, changed, or removed while the review waits on them. Otherwise, only missing owner documents can be sent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateVerificationsRequest{
    ID: "id",
    Body: &whopsdk.UpdateVerificationsRequestBody{
        UpdateVerificationsRequestBodyPersonalAddress: &whopsdk.UpdateVerificationsRequestBodyPersonalAddress{},
    },
}
client.Verifications.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Verification profile ID, prefixed `idpf_`.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*whopsdk.UpdateVerificationsRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Waitlist Entries
<details><summary><code>client.WaitlistEntries.List() -> *whopsdk.ListWaitlistEntriesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the waitlist signups you can see. `waitlist_entry:read` returns your own signups, and `plan:waitlist:read` returns signups to the seller accounts you are authorized on; with both, you get both sets. Signups submitted on behalf of an account are not in this list; pass `buyer_account_id` to list them instead, which needs `waitlist_entry:read` on that account. Account credentials see the signups submitted to their own account, and pass their own account as `buyer_account_id` to see the ones it submitted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListWaitlistEntriesRequest{
    ProductIDs: []*string{
        whopsdk.String(
            "prod_xxxxxxxxxxxxx",
        ),
    },
}
client.WaitlistEntries.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Only return signups for this variant, prefixed `plan_`.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only return signups submitted to this seller account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` — Only return signups for variants on this product, prefixed `prod_`.
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` — Only return signups for variants on any of these products, prefixed `prod_`. Unknown IDs match nothing.
    
</dd>
</dl>

<dl>
<dd>

**buyerAccountID:** `*string` — List the signups submitted on behalf of this account, prefixed `biz_`, instead of your own and seller signups. Requires `waitlist_entry:read` on the account. The other filters still apply.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListWaitlistEntriesRequestStatus` — Only return signups in this state. Canceled signups are returned only when `status` is `canceled`.
    
</dd>
</dl>

<dl>
<dd>

**query:** `*string` — Search signups by the user's name or username, or the name of the account they were submitted on behalf of. An account ID, prefixed `biz_`, matches signups submitted on behalf of that account, and a user ID, prefixed `user_`, or an exact email address matches that user's signups.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*time.Time` — Only return signups submitted at or before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*time.Time` — Only return signups submitted at or after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*whopsdk.ListWaitlistEntriesRequestOrder` — The field to sort results by. Defaults to `created_at`.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*whopsdk.ListWaitlistEntriesRequestDirection` — The sort direction for results. Defaults to descending.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.Create(request) -> *whopsdk.WaitlistEntry</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Joins a free waitlist variant as the authenticated user, or on behalf of an account with `buyer_account_id`. Requires `waitlist_entry:create`, on that account when one is given. Joining again returns the existing pending signup, or the approved one while its membership is valid. Paid variants are rejected; joining collects no payment method and grants no membership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateWaitlistEntriesRequest{
    VariantID: "plan_xxxxxxxxxxxxxx",
}
client.WaitlistEntries.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**buyerAccountID:** `*string` — The account to join on behalf of, prefixed `biz_`. Leave it out to join as yourself. Required with an account credential, which passes its own account and records the account's owner as the user who joined.
    
</dd>
</dl>

<dl>
<dd>

**customFieldResponses:** `[]*whopsdk.CreateWaitlistEntriesRequestCustomFieldResponsesItem` — Answers to the variant's checkout questions. Every required question must be answered.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Custom key-value pairs to store on the signup. Max 50 keys, 100 chars per key, 500 chars per string value. Ignored when the request returns an existing signup.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `string` — The free waitlist variant to join, prefixed `plan_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.ApproveAll(request) -> *whopsdk.ApproveAllWaitlistEntriesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues approval of every pending signup for an account, optionally narrowed to a variant. Requires `plan:waitlist:manage`. Paid signups may charge saved payment methods. Approval runs asynchronously: list signups with `status` set to `pending` to follow progress, and retrieve a signup to read its outcome. Signups created after this request are excluded.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ApproveAllWaitlistEntriesRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
}
client.WaitlistEntries.ApproveAll(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The seller account whose pending signups to approve, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**variantID:** `*string` — Only approve signups for this variant, prefixed `plan_`. Omit to include every waitlist variant on the account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.Retrieve(ID) -> *whopsdk.WaitlistEntry</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves your own signup or one submitted on behalf of an account you hold `waitlist_entry:read` on, or one submitted to an account you can read, with `plan:waitlist:read`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveWaitlistEntriesRequest{
    ID: "id",
}
client.WaitlistEntries.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Waitlist signup ID, prefixed `entry_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.Approve(ID) -> *whopsdk.WaitlistEntry</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues approval of a pending signup. Requires `plan:waitlist:manage` on its seller account. Paid signups may charge their saved payment method. Returns the signup's current state; retrieve it to read `status` and `approval_failure_reason` after processing.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ApproveWaitlistEntriesRequest{
    ID: "id",
}
client.WaitlistEntries.Approve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Waitlist signup ID, prefixed `entry_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.Cancel(ID) -> *whopsdk.WaitlistEntry</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Withdraws a pending signup: your own, or one submitted on behalf of an account you hold `waitlist_entry:cancel` on. Requires `waitlist_entry:cancel`, on that account for an account's signup. Does not cancel an approved membership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CancelWaitlistEntriesRequest{
    ID: "id",
}
client.WaitlistEntries.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Waitlist signup ID, prefixed `entry_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WaitlistEntries.Deny(ID) -> *whopsdk.WaitlistEntry</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Denies a pending signup. Requires `plan:waitlist:manage` on its seller account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DenyWaitlistEntriesRequest{
    ID: "id",
}
client.WaitlistEntries.Deny(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Waitlist signup ID, prefixed `entry_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Webhooks
<details><summary><code>client.Webhooks.List() -> *whopsdk.ListWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of webhook endpoints configured for an account, ordered by most recently created.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListWebhooksRequest{}
client.Webhooks.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The unique identifier of the account to list webhooks for.
    
</dd>
</dl>

<dl>
<dd>

**appID:** `*string` — Only return webhooks attached to this app. Omit to list the account's own webhooks.
    
</dd>
</dl>

<dl>
<dd>

**includeAppWebhooks:** `*bool` — Also return webhooks attached to the account's apps, not just the account's own. Cannot be combined with `app_id`.
    
</dd>
</dl>

<dl>
<dd>

**hasFailures:** `*bool` — Only return webhooks whose endpoint is currently failing — every delivery since the current failure streak began has been rejected. Clears as soon as a delivery succeeds.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Create(request) -> *whopsdk.Webhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a webhook endpoint that receives event notifications via HTTP POST.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.CreateWebhooksRequest{
    URL: "https://example.com/hooks",
}
client.Webhooks.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**apiVersionDate:** `*string` — The dated API version (Api-Version-Date) to pin this webhook's payloads to. Omit to leave the webhook unpinned, tracking the current payload shape.
    
</dd>
</dl>

<dl>
<dd>

**childResourceEvents:** `*bool` — Whether to send events for child resources. For example, if the webhook is created for an account, enabling this sends events only from its subaccounts.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether or not the webhook is enabled. Defaults to `true`.
    
</dd>
</dl>

<dl>
<dd>

**events:** `[]whopsdk.CreateWebhooksRequestEventsItem` — The events to send the webhook for, in dot form (for example `payment.succeeded`).
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `*string` — The account or app to create the webhook for. Defaults to the current account.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — A label for the webhook, shown in the dashboard. Up to 255 characters.
    
</dd>
</dl>

<dl>
<dd>

**url:** `string` — The URL to send the webhook to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Retrieve(ID) -> *whopsdk.Webhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of an existing webhook.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.RetrieveWebhooksRequest{
    ID: "id",
}
client.Webhooks.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Delete(ID) -> *whopsdk.DeleteWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently deletes a webhook endpoint. To stop deliveries without deleting it, set `enabled` to `false` with `PATCH /webhooks/:id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.DeleteWebhooksRequest{
    ID: "id",
}
client.Webhooks.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Update(ID, request) -> *whopsdk.Webhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a webhook endpoint's URL, subscribed events, pinned payload version, or enabled state.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.UpdateWebhooksRequest{
    ID: "id",
}
client.Webhooks.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>

<dl>
<dd>

**apiVersionDate:** `*string` — The dated API version (Api-Version-Date) to pin this webhook's payloads to. Only valid for `v1` webhooks. Omit to leave the current pin unchanged, or pass `null` to unpin and track the current payload shape.
    
</dd>
</dl>

<dl>
<dd>

**childResourceEvents:** `*bool` — Whether or not to send events for child resources.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether or not the webhook is enabled.
    
</dd>
</dl>

<dl>
<dd>

**events:** `[]whopsdk.UpdateWebhooksRequestEventsItem` — The events to send the webhook for, in dot form (for example `payment.succeeded`).
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — A label for the webhook, shown in the dashboard. Up to 255 characters. Pass `null` or an empty string to remove it.
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — The URL to send the webhook to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.ListDeliveries(ID) -> *whopsdk.ListDeliveriesWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of delivery attempts for a webhook, ordered by most recent first. Includes the request payload, response body, response code, and timing for each attempt. Filtered queries use a bounded read budget, so a page may be partial or empty. Continue with `page_info.end_cursor` while `page_info.has_next_page` is `true`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ListDeliveriesWebhooksRequest{
    ID: "id",
    ResourceID: whopsdk.String(
        "pay_xxxxxxxxxxxxx",
    ),
}
client.Webhooks.ListDeliveries(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**sentAfter:** `*time.Time` — Only deliveries sent at or after this ISO 8601 timestamp. Deliveries are retained for 30 days.
    
</dd>
</dl>

<dl>
<dd>

**sentBefore:** `*time.Time` — Only deliveries sent at or before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**events:** `*whopsdk.ListDeliveriesWebhooksRequestEventsItem` — Only deliveries of these event types. Repeat the parameter to pass several.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*whopsdk.ListDeliveriesWebhooksRequestStatus` — Only deliveries with this outcome: `success` for a 2xx response, `error` otherwise.
    
</dd>
</dl>

<dl>
<dd>

**resourceID:** `*string` — Only deliveries triggered by this resource.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.ReplayDelivery(ID, DeliveryID, request) -> *whopsdk.ReplayDeliveryWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Re-sends the exact payload of a past delivery to the webhook's current URL and returns the delivery result. The replay keeps the original `webhook-id` unless you pass `regenerate_id`, so consumers that deduplicate on it can drop events they already processed. Only available for enabled webhooks on API version `v1`; deliveries are retained for 30 days.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReplayDeliveryWebhooksRequest{
    ID: "id",
    DeliveryID: "delivery_id",
}
client.Webhooks.ReplayDelivery(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>

<dl>
<dd>

**deliveryID:** `string` — Delivery ID, prefixed `whdel_`, from the List Deliveries endpoint.
    
</dd>
</dl>

<dl>
<dd>

**regenerateID:** `*bool` — Re-send the delivery under a freshly generated `webhook-id` (in both the envelope and the signed headers) instead of the original one. Defaults to false. Use this when your endpoint deduplicates on `webhook-id` and you want it to process the replay as a new message.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Replay(ID, request) -> *whopsdk.ReplayWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Re-sends the webhook's past deliveries within a time window, optionally limited to specific events or to failed deliveries. Use it to recover events your endpoint missed. The replay runs asynchronously and nothing about it is stored: each re-send appears as a new entry in the webhook's delivery log. Each matching message is re-sent once, with its original `webhook-id` unless you pass `regenerate_ids`. Only available for enabled webhooks on API version `v1`; deliveries are retained for 30 days.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.ReplayWebhooksRequest{
    ID: "id",
    SentAfter: "2026-01-01T12:00:00.000Z",
}
client.Webhooks.Replay(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>

<dl>
<dd>

**events:** `[]string` — Only replay these event types, in dot form (for example `payment.succeeded`). Omit to include every event.
    
</dd>
</dl>

<dl>
<dd>

**failedOnly:** `*bool` — Only replay messages whose most recent delivery attempt in the window failed. Defaults to false. Best-effort: a message whose attempts span processing batches can still be re-sent — replays keep the original `webhook-id` by default, so consumers that deduplicate are unaffected.
    
</dd>
</dl>

<dl>
<dd>

**regenerateIDs:** `*bool` — Re-send each replayed message under a freshly generated `webhook-id` (in both the envelope and the signed headers) instead of its original one. Defaults to false. Use this when your endpoint deduplicates on `webhook-id` and you want it to process the replays as new messages.
    
</dd>
</dl>

<dl>
<dd>

**sentAfter:** `string` — Start of the delivery window to replay, as an ISO 8601 timestamp. Clamped to the 30-day delivery retention.
    
</dd>
</dl>

<dl>
<dd>

**sentBefore:** `*string` — End of the delivery window to replay, as an ISO 8601 timestamp. Defaults to now.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Test(ID, request) -> *whopsdk.TestWebhooksResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a sample payload for the given event to the webhook's URL and returns the delivery result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &whopsdk.TestWebhooksRequest{
    ID: "id",
    Event: "payment.succeeded",
}
client.Webhooks.Test(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Webhook ID, prefixed `hook_`.
    
</dd>
</dl>

<dl>
<dd>

**event:** `string` — The event to test the webhook for, in dot form (for example `payment.succeeded`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts AffiliateProgram
<details><summary><code>client.Accounts.AffiliateProgram.Retrieve(AccountID) -> *whopsdk.AccountAffiliateProgram</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the account's affiliate program. It holds the instructions for its affiliates, its affiliate application and the product it features for affiliates. This endpoint needs no authentication. To change the program, update the `affiliate_program` key of the account's preferences. To turn affiliates on or off, set `global_affiliate_status` and `member_affiliate_status` on each product.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.RetrieveAffiliateProgramRequest{
    AccountID: "account_id",
}
client.Accounts.AffiliateProgram.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts CustomerTracking
<details><summary><code>client.Accounts.CustomerTracking.Retrieve(AccountID) -> *whopsdk.AccountCustomerTracking</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the branding and support contacts the account's hosted customer tracking page and tracking Element display. Public by design, so no authentication is required. Returns 404 unless the account has turned customer tracking on in its preferences. Responses are never cached.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.RetrieveCustomerTrackingRequest{
    AccountID: "account_id",
}
client.Accounts.CustomerTracking.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts Fees
<details><summary><code>client.Accounts.Fees.Retrieve(AccountID) -> *whopsdk.AccountFees</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the account's fees as a single document keyed by fee, with any markups its platform adds. Subaccounts see the rates in effect for them. `adjustable` on each fee says what you may change with Update Account Fees.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.RetrieveFeesRequest{
    AccountID: "account_id",
}
client.Accounts.Fees.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Fees.Update(AccountID, request) -> *whopsdk.AccountFees</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the account's fees. Each key present in the body is replaced; omitted keys are left untouched. Only fees that Retrieve Account Fees reports as `adjustable` can be changed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.UpdateFeesRequest{
    AccountID: "account_id",
}
client.Accounts.Fees.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**achDispute:** `*accounts.UpdateFeesRequestAchDispute` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**achReturn:** `*accounts.UpdateFeesRequestAchReturn` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**bankDeposit:** `*accounts.UpdateFeesRequestBankDeposit` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**billing:** `*accounts.UpdateFeesRequestBilling` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**buyer:** `*accounts.UpdateFeesRequestBuyer` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**cardProcessing:** `*accounts.UpdateFeesRequestCardProcessing` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**childMarkups:** `*accounts.UpdateFeesRequestChildMarkups` — Default markups for subaccounts. Available on accounts without a parent, even before any accounts connect.
    
</dd>
</dl>

<dl>
<dd>

**coveredPayoutFees:** `*accounts.UpdateFeesRequestCoveredPayoutFees` — Changes to the payout fees this account covers for subaccounts. Send either all or individual category keys. Omitted categories stay unchanged; category changes have no effect while all is true.
    
</dd>
</dl>

<dl>
<dd>

**crossBorder:** `*accounts.UpdateFeesRequestCrossBorder` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**dispute:** `*accounts.UpdateFeesRequestDispute` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlert:** `*accounts.UpdateFeesRequestDisputeAlert` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertCdrn:** `*accounts.UpdateFeesRequestDisputeAlertCdrn` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertEthoca:** `*accounts.UpdateFeesRequestDisputeAlertEthoca` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertRdr:** `*accounts.UpdateFeesRequestDisputeAlertRdr` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**disputeRepresentment:** `*accounts.UpdateFeesRequestDisputeRepresentment` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**foreignExchange:** `*accounts.UpdateFeesRequestForeignExchange` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**fraudScreening:** `*accounts.UpdateFeesRequestFraudScreening` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**highRisk:** `*accounts.UpdateFeesRequestHighRisk` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**marketplace:** `*accounts.UpdateFeesRequestMarketplace` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**markups:** `*accounts.UpdateFeesRequestMarkups` — Markups on this subaccount, set by the platform it is connected to.
    
</dd>
</dl>

<dl>
<dd>

**notes:** `*string` — Why the fees are changing, recorded with the change. Required when a Whop Verified Partner edits the fee schedule; ignored for markups.
    
</dd>
</dl>

<dl>
<dd>

**orchestration:** `*accounts.UpdateFeesRequestOrchestration` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethods:** `map[string]*accounts.UpdateFeesRequestPaymentMethodsValue` — Changes to non-card payment method fees, keyed by payment method type.
    
</dd>
</dl>

<dl>
<dd>

**payouts:** `map[string]*accounts.UpdateFeesRequestPayoutsValue` — Changes to withdrawal fees, keyed by payout method.
    
</dd>
</dl>

<dl>
<dd>

**pendingAutoTopup:** `*accounts.UpdateFeesRequestPendingAutoTopup` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**platformProcessing:** `*accounts.UpdateFeesRequestPlatformProcessing` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**poolPayout:** `*accounts.UpdateFeesRequestPoolPayout` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**revshare:** `*accounts.UpdateFeesRequestRevshare` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**sepaDispute:** `*accounts.UpdateFeesRequestSepaDispute` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**sepaReturn:** `*accounts.UpdateFeesRequestSepaReturn` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**subaccountFeeMode:** `*accounts.UpdateFeesRequestSubaccountFeeMode` — Changes how this account charges its subaccounts. Only an account without a parent account can set it. An account can change `inherit` to either other mode. It can change `subaccount_rates_collect_difference` to `subaccount_rates`. Whop must make other changes.
    
</dd>
</dl>

<dl>
<dd>

**taxCalculation:** `*accounts.UpdateFeesRequestTaxCalculation` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**taxService:** `*accounts.UpdateFeesRequestTaxService` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**threeDs:** `*accounts.UpdateFeesRequestThreeDs` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>

<dl>
<dd>

**transfers:** `*accounts.UpdateFeesRequestTransfers` — The fields of a fee the caller may change. Only the keys sent are replaced.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts FinancingProviders
<details><summary><code>client.Accounts.FinancingProviders.List(AccountID) -> *accounts.ListFinancingProvidersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists every financing provider and where it stands for an account: whether checkout offers it, what the merchant can do to turn it on, and why it is off.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.ListFinancingProvidersRequest{
    AccountID: "account_id",
}
client.Accounts.FinancingProviders.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The ID of the account, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*accounts.ListFinancingProvidersRequestStatus` — Only providers with this status.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts Preferences
<details><summary><code>client.Accounts.Preferences.Retrieve(AccountID) -> *accounts.RetrievePreferencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the account's preferences: a singleton settings document keyed by preference name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.RetrievePreferencesRequest{
    AccountID: "account_id",
}
client.Accounts.Preferences.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Preferences.Update(AccountID, request) -> *accounts.UpdatePreferencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the account's preferences. Keys left out keep their current values. In `affiliate_program` and `ads_triple_whale_integration`, only the fields you send change. `customer_tracking`, `card_surcharge` and `ads_payment_methods` replace their stored value as a whole.

The required scope depends on which preferences you update.

- `ad_campaign:create`: `ads_payment_methods`, `ads_reporting_currency`, `ads_scheduling_timezone`, `ads_triple_whale_integration`, `ads_certifications`.
- `payout:account:update`: `cards_auto_top_up`, `cards_notifications`, `covers_subaccount_negative_balances`, `merchant_of_record`, `card_present_enabled`.
- `payment:manage`: `off_session_payment_rules`.
- `payment:dispute`: `dispute_fighter_enabled`, `dispute_insurance`, `dispute_alert_auto_refund_threshold_usd`.
- `company:update`: `economic_intelligence_duration_key`, `economic_intelligence_auto_renew`, `review_request_emails`, `cancellation_emails`, `renewal_reminder_emails`, `failed_payment_emails`, `subaccount_notifications`, `subaccount_team_view_only`, `card_surcharge`, `apple_iap_fee_payer`.
- `company:manage_checkout`: `feedback_options`, `customer_tracking`, `pos_receipt`.
- `affiliate:update`: `affiliate_program`.

To update keys under more than one scope, the API key needs all of those scopes.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.UpdatePreferencesRequest{
    AccountID: "account_id",
}
client.Accounts.Preferences.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**adsCertifications:** `map[string]*accounts.UpdatePreferencesRequestAdsCertificationsValue` — Opens an advertising certification application, keyed by certification type (`prescription_drug_ads`). Set the entry's `status` to `pending_information` to start, then answer the requested fields with `PATCH /verifications/{id}`. The application is approved when every field is answered. Only one application per type can be open at a time. Requires the `ad_campaign:create` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**adsPaymentMethods:** `*accounts.UpdatePreferencesRequestAdsPaymentMethods` — How the account pays for Whop Ads spend. Requires `primary`; `backup` is optional and covers the charge when the primary fails. Requires the `ad_campaign:create` scope on your API key. Configuring a `card` requires a user token; account API keys can configure only `platform_balance` sources.
    
</dd>
</dl>

<dl>
<dd>

**adsReportingCurrency:** `*string` — Lowercase ISO currency code, such as `usd` or `eur`, used to display ad spend and stats. Defaults to `usd`. Requires the `ad_campaign:create` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**adsSchedulingTimezone:** `*string` — IANA timezone (e.g. `America/New_York`) used to interpret campaign start/end times and to bucket reports. Cannot be cleared once set — pass a new value to change it. Requires the `ad_campaign:create` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**adsTripleWhaleIntegration:** `*accounts.UpdatePreferencesRequestAdsTripleWhaleIntegration` — Connects or disconnects the Triple Whale integration, or changes the shop it reports to. Requires the `ad_campaign:create` scope on your API key. Connecting requires a `shop_domain` to report spend against.
    
</dd>
</dl>

<dl>
<dd>

**affiliateProgram:** `*accounts.UpdatePreferencesRequestAffiliateProgram` — The account's affiliate program. Only the fields you send change, and fields left out keep their current values. To clear a field, set it to `null`. To turn affiliates on or off, set `global_affiliate_status` and `member_affiliate_status` on each product with `PATCH /products/{id}`. Requires the `affiliate:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**appleIapFeePayer:** `*accounts.UpdatePreferencesRequestAppleIapFeePayer` — Who pays Apple's 30% fee on one-time purchases made in the Whop iOS app. Set it to `company` to sell at the product's own price and pay the fee from the sale. Set it to `buyer` to add about 43% to the iOS price, so the buyer pays the fee. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**cancellationEmails:** `*bool` — Whether Whop emails members when their membership is canceled or terminated. Set it to `false` to stop these emails while keeping the account's other customer emails. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**cardPresentEnabled:** `*bool` — Set it to `true` to turn on Tap to Pay for the account. Whop first checks the payment account that the account collects on, and returns an error when the account cannot take in-person payments. Sending `true` again refreshes a `pending` account. Setting it to `false` is not supported and returns a `400`. Requires the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**cardSurcharge:** `*accounts.UpdatePreferencesRequestCardSurcharge` — The card surcharge a point of sale adds to credit card payments, replaced as a whole. You can always turn it off. You can turn it on only when `card_surcharge.maximum_percentage` is not null. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**cardsAutoTopUp:** `*bool` — Whether incoming funds are automatically moved to the account's cards balance. Requires a cards balance on the account and the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**cardsNotifications:** `*bool` — Whether Whop Card notifications reach this account's team. Set it to `false` to stop every card email and push notification for the account — application status, verification and action-required alerts, card-ready alerts, declines, large charges, and cashback summaries. Cardholder onboarding invitations still send, because they carry the only link an invited cardholder can onboard with. Requesting a card is rejected while notifications are off, since the request reaches nobody. Cards on personal accounts are unaffected. Requires a cards balance on the account and the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**coversSubaccountNegativeBalances:** `*bool` — Whether this account covers its subaccounts' negative balances. When a subaccount's balance is below zero (from refunds, disputes, or fees), the same amount in USD is held as a reserve on this account. The reserve is released back to this account when the subaccount's balance is back to zero. A reserve still held 180 days later is paid to the subaccount and never comes back to this account. The 180 days start when the subaccount went negative or when this was turned on, whichever is later. Once it is on, only Whop can turn it off. Only accounts with subaccounts can set it. Requires the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**customerTracking:** `*accounts.UpdatePreferencesRequestCustomerTracking` — Customer tracking settings for the hosted tracking page and Element, replaced as a whole: fields left out are reset to their defaults. Pass null to clear them, which turns tracking off. Requires the `company:manage_checkout` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**disputeAlertAutoRefundThresholdUsd:** `*int` — Whop refunds dispute alerts on payments under this amount in USD automatically, before they become chargebacks. A whole number of dollars, no lower than `dispute_alert_auto_refund_minimum_usd`. Returns a `403` when Whop has locked it. Requires the `payment:dispute` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**disputeFighterEnabled:** `*bool` — Whether Whop assembles and files the evidence response when this account's payments are disputed. Off by default; enabling it also opts the account into the success fee charged only on disputes it wins. Requires the `payment:dispute` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**disputeInsurance:** `*accounts.UpdatePreferencesRequestDisputeInsurance` — The account's dispute insurance. Not available to all accounts yet. Requires the `payment:dispute` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**economicIntelligenceAutoRenew:** `*bool` — `false` stops renewing: Economic Intelligence stays on until the end of the current period, and the fee is charged until then. `true` keeps it renewing again before then, or turns it on like the `3_days` offer. Can't be combined with `economic_intelligence_duration_key`. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**economicIntelligenceDurationKey:** `*accounts.UpdatePreferencesRequestEconomicIntelligenceDurationKey` — Turns on Economic Intelligence with the offer that has this `key` in `economic_intelligence_offers`, at that offer's fee. Only `3_days`, the auto-renew offer, is accepted. Any other key is rejected. Returns `403` for an account Economic Intelligence is not offered to. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**failedPaymentEmails:** `*bool` — Whether Whop emails members when a renewal payment fails or needs them to verify it. Set it to `false` to stop these emails while keeping the account's other customer emails. Subscriptions billed by invoice still get their invoice emails. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**feedbackOptions:** `[]*accounts.UpdatePreferencesRequestFeedbackOptionsItem` — Replaces the account's own cancel reasons, shown to members in this order when they cancel. Pass an option's `id` to keep it, for example when renaming it. Options without an `id` are added, and options left out are removed. Pass an empty array to go back to Whop's default reasons. Members who already picked an option keep the label they saw. Requires the `company:manage_checkout` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**merchantOfRecord:** `*accounts.UpdatePreferencesRequestMerchantOfRecord` — Set it to `account` to make the account the merchant of record. Only some business categories can switch. A subaccount can also switch when Whop has approved its platform. Its business category must not be prohibited. The business must be verified and registered in the United States. The switch cannot be undone. The response shows `pending` until approval. Checkout takes no payments until then. After the switch, the account accepts only card, Apple Pay, Google Pay and crypto payments. PayPal, buy now pay later and local payment methods stop. Requires the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**offSessionPaymentRules:** `*bool` — Whether this account's active payment rules apply to future off-session charges, including renewals. Off by default. Requires the payment:manage scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**posReceipt:** `*accounts.UpdatePreferencesRequestPosReceipt` — Receipt that every register of the account's point of sale prints. Requires the `company:manage_checkout` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**preferredSettlementCurrency:** `*accounts.UpdatePreferencesRequestPreferredSettlementCurrency` — Settle every new sale into this currency, regardless of the plan's currency or what the buyer paid in; sales converted this way carry an additional 0.5% FX fee. Pass `null` to go back to settling each sale in its plan's currency. Changing it never converts money already in your balances, and it can change at most once a day (see `preferred_settlement_currency_changeable_at`). Requires the `payout:account:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**renewalReminderEmails:** `*bool` — Whether Whop emails members the day before their membership renews or their free trial converts. Set it to `false` to stop that reminder. Members still get the reminders card networks require. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**reviewRequestEmails:** `*bool` — Whether Whop emails customers after a purchase asking them to leave a review. Set it to `false` to stop these emails, including ones already scheduled. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**subaccountNotifications:** `*bool` — Whether Whop emails and notifies the teams of this account's subaccounts. Set it to `false` to stop Whop's emails, push, and in-app notifications to them. These include payout, verification, dispute, and card alerts about their accounts. Only accounts with subaccounts can set it. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**subaccountTeamViewOnly:** `*bool` — Whether this account's subaccounts are view-only for their own team members. Set it to `true` to refuse every change a subaccount's team tries to make while still letting them see what their role allows. Only accounts with subaccounts can set it. Requires the `company:update` scope on your API key.
    
</dd>
</dl>

<dl>
<dd>

**subscriptionFailureBehavior:** `*accounts.UpdatePreferencesRequestSubscriptionFailureBehavior` — What happens to a subscription once every retry of a renewal payment has failed. `cancel` (the default) cancels it. `none` leaves it past due and keeps billing it each period; access follows the account's past-due access setting. Requires company:manage_checkout permission.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Accounts Reserves
<details><summary><code>client.Accounts.Reserves.List(AccountID) -> *accounts.ListReservesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists what the account's held balance is made of, one entry per currency: the total held, why each part is held, and the days it unlocks.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &accounts.ListReservesRequest{
    AccountID: "account_id",
}
client.Accounts.Reserves.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — Account ID, prefixed `biz_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Affiliates Overrides
<details><summary><code>client.Affiliates.Overrides.List(ID) -> *affiliates.ListOverridesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a paginated list of overrides for an affiliate.

Required permissions:
 - `affiliate:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &affiliates.ListOverridesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
    First: whopsdk.Int(
        42,
    ),
    Last: whopsdk.Int(
        42,
    ),
}
client.Affiliates.Overrides.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The affiliate ID.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Returns the elements in the list that come after the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Returns the elements in the list that come before the specified cursor.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Returns the first _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Returns the last _n_ elements from the list.
    
</dd>
</dl>

<dl>
<dd>

**overrideType:** `*whopsdk.AffiliateOverrideRoles` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Overrides.Create(ID, request) -> *affiliates.CreateOverridesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a commission override for an affiliate.

Required permissions:
 - `affiliate:create`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &affiliates.CreateOverridesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
    Body: &affiliates.CreateOverridesRequestBody{
        Standard: &affiliates.CreateOverridesRequestBodyStandard{
            CommissionValue: 6.9,
            ID: "id",
            PlanID: "plan_xxxxxxxxxxxxx",
        },
    },
}
client.Affiliates.Overrides.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The affiliate ID.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*affiliates.CreateOverridesRequestBody` — Parameters for CreateAffiliateOverride
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Overrides.Retrieve(ID, OverrideID) -> *affiliates.RetrieveOverridesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the details of a specific affiliate override.

Required permissions:
 - `affiliate:basic:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &affiliates.RetrieveOverridesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
    OverrideID: "override_id",
}
client.Affiliates.Overrides.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The affiliate ID.
    
</dd>
</dl>

<dl>
<dd>

**overrideID:** `string` — The override ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Overrides.Delete(ID, OverrideID) -> bool</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an affiliate override.

Required permissions:
 - `affiliate:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &affiliates.DeleteOverridesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
    OverrideID: "override_id",
}
client.Affiliates.Overrides.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The affiliate ID.
    
</dd>
</dl>

<dl>
<dd>

**overrideID:** `string` — The override ID.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Affiliates.Overrides.Update(ID, OverrideID, request) -> *affiliates.UpdateOverridesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an existing affiliate override.

Required permissions:
 - `affiliate:update`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &affiliates.UpdateOverridesRequest{
    ID: "aff_xxxxxxxxxxxxxx",
    OverrideID: "override_id",
}
client.Affiliates.Overrides.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The affiliate ID.
    
</dd>
</dl>

<dl>
<dd>

**overrideID:** `string` — The override ID.
    
</dd>
</dl>

<dl>
<dd>

**appliesToPayments:** `*whopsdk.AffiliateAppliesToPayments` — Whether commission applies to first payment or all payments (standard only).
    
</dd>
</dl>

<dl>
<dd>

**commissionType:** `*whopsdk.AffiliatePayoutTypes` — The commission type (percentage or flat_fee).
    
</dd>
</dl>

<dl>
<dd>

**commissionValue:** `*float64` — The commission value (percentage 1-100 or flat fee in dollars).
    
</dd>
</dl>

<dl>
<dd>

**revenueBasis:** `*whopsdk.AffiliateRevenueBases` — The revenue calculation basis (rev-share only).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Apps Categories
<details><summary><code>client.Apps.Categories.List() -> *apps.ListCategoriesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the App Store's categories. Pass `app_type` for one store's categories in the order that store shows them; without it, every category either store shows is listed. Use a business category's ID as an app's `category_id`, or any category's `route` to filter apps. This endpoint is public and does not require authentication.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &apps.ListCategoriesRequest{}
client.Apps.Categories.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**appType:** `*apps.ListCategoriesRequestAppType` — Only return the categories of this app type's store, in that store's order: `b2b_app` for the business App Store, `b2c_app` for the community App Store.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Bounties Submissions
<details><summary><code>client.Bounties.Submissions.List(BountyID) -> *bounties.ListSubmissionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists a bounty's publicly visible work — submitted, approved, and denied submissions in the reduced public shape. Authentication is optional; a bounty that is not publicly visible returns `404`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &bounties.ListSubmissionsRequest{
    BountyID: "bounty_id",
}
client.Bounties.Submissions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bountyID:** `string` — The bounty whose public submissions to list (`bnty_` tag).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*bounties.ListSubmissionsRequestStatus` — Filter by lifecycle state.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only submissions created after this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only submissions created before this ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*bounties.ListSubmissionsRequestOrder` — Sort field.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*bounties.ListSubmissionsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Bounties.Submissions.Retrieve(BountyID, ID) -> *whopsdk.PublicBountySubmission</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves one of a bounty's publicly visible submissions in the reduced public shape — the read behind a shared proof link, whose submission is usually outside the bounty page's capped preview. Authentication is optional; a bounty that is not publicly visible, and a submission that is not publicly visible work on it, both return `404`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &bounties.RetrieveSubmissionsRequest{
    BountyID: "bounty_id",
    ID: "id",
}
client.Bounties.Submissions.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bountyID:** `string` — The bounty the submission belongs to (`bnty_` tag).
    
</dd>
</dl>

<dl>
<dd>

**id:** `string` — The submission to retrieve (`btys_` tag).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## FinancialReports Breakdown
<details><summary><code>client.FinancialReports.Breakdown.Retrieve() -> *financialreports.RetrieveBreakdownResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Breaks one bucket of a financial report, such as payments received or card spend, into the customers, accounts, merchants, or campaigns that contributed most, with the rest summed as a remainder. Use it to explain a total from `GET /financial_reports`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &financialreports.RetrieveBreakdownRequest{
    AccountID: "account_id",
    Bucket: financialreports.RetrieveBreakdownRequestBucketTransfers,
    Direction: financialreports.RetrieveBreakdownRequestDirectionMoneyIn,
    Currency: "currency",
    From: whopsdk.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    To: whopsdk.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
client.FinancialReports.Breakdown.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The owning account ID (a biz_ identifier).
    
</dd>
</dl>

<dl>
<dd>

**bucket:** `financialreports.RetrieveBreakdownRequestBucket` — The high-level report bucket to explain.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `financialreports.RetrieveBreakdownRequestDirection` — Whether to explain money received or money sent.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `string` — The report currency to explain.
    
</dd>
</dl>

<dl>
<dd>

**from:** `time.Time` — Start of the report window as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**to:** `time.Time` — Exclusive end of the report window as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**groupBy:** `*financialreports.RetrieveBreakdownRequestGroupBy` — Period grouping used by the parent report.
    
</dd>
</dl>

<dl>
<dd>

**timezone:** `*string` — IANA timezone used by the parent report to bucket periods. Defaults to UTC.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Invoices Sends
<details><summary><code>client.Invoices.Sends.List(ID) -> *invoices.ListSendsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists recorded invoice emails, most recent first. Each entry is a send, send again, scheduled send, reminder, or payment link after a failed charge. Each entry includes the addresses it went to and who sent it. Issuing without sending adds nothing. Entries appear after queuing. Addresses need `member:email:read`, and the sender needs `company:authorized_user:read`. History starts when recording is enabled and does not confirm inbox delivery.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &invoices.ListSendsRequest{
    ID: "id",
}
client.Invoices.Sends.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The invoice's pay_ ID.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Members Logs
<details><summary><code>client.Members.Logs.List(ID) -> *members.ListLogsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists activity for a member and all of their memberships that are not `drafted`, most recent first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &members.ListLogsRequest{
    ID: "id",
}
client.Members.Logs.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Member ID (`mber_` tag).
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Members Notes
<details><summary><code>client.Members.Notes.List(MemberID) -> *members.ListNotesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists a member's notes, newest first. Notes are visible to the account's team.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &members.ListNotesRequest{
    MemberID: "member_id",
}
client.Members.Notes.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**memberID:** `string` — The member the notes are about, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Notes.Create(MemberID, request) -> *whopsdk.MemberNote</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds a note to a member. Notes are visible to the account's team.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &members.CreateNotesRequest{
    MemberID: "member_id",
    Content: "Wants a call next week.",
}
client.Members.Notes.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**memberID:** `string` — The member the notes are about, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**content:** `string` — The note text.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Members.Notes.Delete(MemberID, ID) -> *members.DeleteNotesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a note from a member, whoever wrote it. A deleted note's ID returns a `404`. Deleting can't be undone.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &members.DeleteNotesRequest{
    MemberID: "member_id",
    ID: "id",
}
client.Members.Notes.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**memberID:** `string` — The member the note is about, prefixed `mber_`.
    
</dd>
</dl>

<dl>
<dd>

**id:** `string` — The ID of the note to delete, prefixed `note_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Notifications Topics
<details><summary><code>client.Notifications.Topics.List() -> *notifications.ListTopicsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the platform's visible notification topics — the categories users can set notification preferences on. App-created topics are not returned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &notifications.ListTopicsRequest{}
client.Notifications.Topics.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**topicType:** `*notifications.ListTopicsRequestTopicType` — Only return topics of this scope: `user` (member notifications) or `account_team` (team notifications).
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Partners Businesses
<details><summary><code>client.Partners.Businesses.List() -> *partners.ListBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the businesses the authenticated user referred onto Whop, most recent first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.ListBusinessesRequest{}
client.Partners.Businesses.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**referringAccountID:** `*string` — List the referrals this business's team members made, past members included, instead of the authenticated user's own. Requires company:basic:read on that business, which every team member holds, and cannot be combined with user_id. The owner role and the business's account API keys read every referral. Anyone else reads only their own referrals and those of the people under them in the org chart.
    
</dd>
</dl>

<dl>
<dd>

**advanceStatus:** `*partners.ListBusinessesRequestAdvanceStatus` — Filter the authenticated partner's CPA offers by status, or with referring_account_id, the CPA terms of the reps the caller manages. Use offered for every state after qualification.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*partners.ListBusinessesRequestStatus` — Filter by referral status.
    
</dd>
</dl>

<dl>
<dd>

**hasEarnings:** `*bool` — When true, only businesses with pending or completed earnings paid to the caller.
    
</dd>
</dl>

<dl>
<dd>

**countedInNetworkVolume:** `*bool` — When true, only the referrals that the `partner_network_volume` series count today. A referral whose window has ended is left out. Requires `referring_account_id`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotalCount:** `*bool` — Set to `true` to return the number of matching results in `page_info.total_count`. Send `first=0` as well to return the count without any results.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*partners.ListBusinessesRequestOrder` — The field to sort partner businesses by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*partners.ListBusinessesRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return partner businesses created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return partner businesses created after this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleBefore:** `*string` — Only return partner businesses whose first paid sale above zero happened before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleAfter:** `*string` — Only return partner businesses whose first paid sale above zero happened after this timestamp. Combined with first_sale_before, this is the net new set: businesses that processed their first $1 inside the window.
    
</dd>
</dl>

<dl>
<dd>

**referredUserID:** `*string` — Filter to referrals attributed to this user. For first-tier referrals, this is the referred account owner; for second-tier referrals, this is the partner you recruited.
    
</dd>
</dl>

<dl>
<dd>

**referredUsername:** `*string` — Filter by the referred user's exact username. Ignored when `referred_user_id` is present.
    
</dd>
</dl>

<dl>
<dd>

**tier:** `*partners.ListBusinessesRequestTier` — Filter to referrals from a single tier: first, second, or blueprint.
    
</dd>
</dl>

<dl>
<dd>

**businessPrefixQuery:** `*string` — Case-insensitive business-name prefix, or an exact `biz_` account ID. Surrounding whitespace is ignored; blank values apply no filter.
    
</dd>
</dl>

<dl>
<dd>

**earningPartnerID:** `*string` — Only the referrals this team member made, plus the ones they were added to as a deal participant. User ID, prefixed `user_`. Requires `referring_account_id`.
    
</dd>
</dl>

<dl>
<dd>

**earningPartnerIDs:** `*string` — Only the referrals these team members made, plus the ones they were added to as deal participants. User IDs, prefixed `user_`. Repeat the parameter for each one. Combines with `earning_partner_id`, up to 20 in all. With more than one, each referral's earnings read at the caller's own share, not a team member's cut. Requires `referring_account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Businesses.Retrieve(ID) -> *partners.RetrieveBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single referred business and its referral terms. The original referrer or a caller with company:basic:read on the business credited for the referral can read it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.RetrieveBusinessesRequest{
    ID: "id",
}
client.Partners.Businesses.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The partner business ID (a coma_ identifier).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Businesses.Delete(ID) -> *partners.DeleteBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Ends the authenticated partner's attribution on a referred business. The partner business stays readable with `status` `removed`. The partner earns no commission on activity after the removal. Whop cancels commissions that have not settled. When the partner is first tier, the call also removes the second-tier partner business for the same account. The call also removes the fees the partner set for the account. When the partner business came from a lead offer, the call also deletes that offer. The call fails while the partner business has an active commission advance. The call also fails while those fees apply to sales that have not settled.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.DeleteBusinessesRequest{
    ID: "id",
}
client.Partners.Businesses.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The partner business ID (a coma_ identifier).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Businesses.Update(ID, request) -> *partners.UpdateBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Save annual payment projections for a business referred by the authenticated partner. Unaccepted projections can be replaced with updated annual card and BNPL payment volume. To qualify, payment volume over the last 30 days must reach 5% of the annual payment projection. Ads are excluded from CPA; ordinary ad commissions continue. Pass withdraw_projections: true without projection amounts to remove unaccepted projections. Accepted projections are immutable. Public API access requires a partner OAuth token; business API keys are not supported.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.UpdateBusinessesRequest{
    ID: "id",
}
client.Partners.Businesses.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The partner business ID (a coma_ identifier).
    
</dd>
</dl>

<dl>
<dd>

**annualProcessingUsd:** `*string` — Annual projected card and BNPL processing combined, in USD.
    
</dd>
</dl>

<dl>
<dd>

**dealClosedReason:** `*string` — How the partner closed this business. Send it on its own to save it; the response is then the business ID and the saved reason.
    
</dd>
</dl>

<dl>
<dd>

**withdrawProjections:** `*bool` — Remove unaccepted projections and invalidate the offer. The original CPA term is retained if projections are later added again.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Businesses.AcceptCommissionAdvance(ID, request) -> *partners.AcceptCommissionAdvanceBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Accept the authenticated partner's CPA offer with the reviewed terms and signed offer token. Public API access requires a partner OAuth token; business API keys are not supported.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.AcceptCommissionAdvanceBusinessesRequest{
    ID: "id",
    Acknowledgments: []partners.AcceptCommissionAdvanceBusinessesRequestAcknowledgmentsItem{
        partners.AcceptCommissionAdvanceBusinessesRequestAcknowledgmentsItemCommissionReplacement,
        partners.AcceptCommissionAdvanceBusinessesRequestAcknowledgmentsItemClawback,
        partners.AcceptCommissionAdvanceBusinessesRequestAcknowledgmentsItemTerm,
    },
    ExpectedAmountUsd: "1079.99",
    OfferToken: "eyJfcmFpbHMiOnsiZGF0YSI6MSwicHVyIjoiYmxvYl9pZCJ9fQ==--xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
    TermsVersion: "2026-01-01",
}
client.Partners.Businesses.AcceptCommissionAdvance(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The referred business relationship ID.
    
</dd>
</dl>

<dl>
<dd>

**acknowledgments:** `[]partners.AcceptCommissionAdvanceBusinessesRequestAcknowledgmentsItem` 
    
</dd>
</dl>

<dl>
<dd>

**expectedAmountUsd:** `string` — Reviewed payment amount in USD.
    
</dd>
</dl>

<dl>
<dd>

**offerToken:** `string` — Signed offer token returned by the partner business response. Requires partner:commission_advance:accept permission to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**termsVersion:** `string` — Reviewed CPA terms version.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Partners.Businesses.ResendInvite(ID, request) -> *partners.ResendInviteBusinessesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Re-emails an outstanding invite to claim ownership of a referred business. Find the invite in the business's `pending_owner_invites`. Only the first-tier partner can resend, from a whop.com session or the Whop CLI or MCP with `partner:handoff`. Rate limited to one resend per invite every five minutes.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &partners.ResendInviteBusinessesRequest{
    ID: "id",
    InviteID: "ausri_xxxxxxxxxxxxxx",
}
client.Partners.Businesses.ResendInvite(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The partner business ID (a coma_ identifier).
    
</dd>
</dl>

<dl>
<dd>

**inviteID:** `string` — The outstanding invite to resend (an ausri_ identifier from `pending_owner_invites`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Partners Businesses Earnings
<details><summary><code>client.Partners.Businesses.Earnings.List(ID) -> *businesses.ListEarningsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the earnings Whop pays out for one referred business's activity, most recent first. The original referrer or a caller with company:basic:read on the business credited for the referral can read them.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &businesses.ListEarningsRequest{
    ID: "id",
}
client.Partners.Businesses.Earnings.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The partner business ID (a coma_ identifier).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*businesses.ListEarningsRequestStatus` — Filter by earning status.
    
</dd>
</dl>

<dl>
<dd>

**incomeSource:** `*businesses.ListEarningsRequestIncomeSourceItem` — Filter to earnings from these income sources. Repeat the parameter for each one (income_source=sales&income_source=ad_spend).
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*businesses.ListEarningsRequestOrder` — The field to sort earnings by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*businesses.ListEarningsRequestDirection` — Sort direction.
    
</dd>
</dl>

<dl>
<dd>

**createdBefore:** `*string` — Only return earnings created before this timestamp.
    
</dd>
</dl>

<dl>
<dd>

**createdAfter:** `*string` — Only return earnings created after this timestamp.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payments Direct
<details><summary><code>client.Payments.Direct.Create(request) -> *whopsdk.Payment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Charges a buyer for a variant from card details you hold yourself, for integrators whose own systems are PCI compliant. Card details are accepted only on the vault host, which tokenizes the card before it reaches Whop; the official SDKs route this operation there, and raw card details sent to the regular host are refused. Collection runs in the background, so the response is the payment as created, not its outcome: poll Retrieve payment status for how far it has got and what the buyer must still do, such as 3D Secure.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payments.CreateDirectRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    BillingDetails: &payments.CreateDirectRequestBillingDetails{
        Address: &payments.CreateDirectRequestBillingDetailsAddress{
            Country: "US",
            PostalCode: "94105",
        },
        Email: "dana@shinetime.example",
        Name: "Dana Whitfield",
    },
    PaymentMethod: &payments.CreateDirectRequestPaymentMethod{
        Type: payments.CreateDirectRequestPaymentMethodTypeCard,
    },
}
client.Payments.Direct.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**affiliateCode:** `*string` — The code an affiliate link carries, which is the affiliate's username. The affiliate is credited for this payment as on a checkout session. A code naming no one eligible to earn on the product is ignored, and the payment goes ahead. A promo code with its own affiliate takes precedence. No affiliate is credited on a variant without a product or on a purchase of several variants. At most 255 characters.
    
</dd>
</dl>

<dl>
<dd>

**autoCaptureAfterMinutes:** `*int` — Minutes after authorization at which Whop captures the hold automatically unless it has been voided. Requires `capture: false`. Between 5 and 5760 (4 days).
    
</dd>
</dl>

<dl>
<dd>

**billingDetails:** `*payments.CreateDirectRequestBillingDetails` — The buyer's billing details.
    
</dd>
</dl>

<dl>
<dd>

**capture:** `*bool` — Whether to capture the payment immediately. Defaults to true. Pass false to place an authorization hold that must be captured in full within five days via the capture endpoint, or automatically after `auto_capture_after_minutes`.
    
</dd>
</dl>

<dl>
<dd>

**lineItems:** `[]*payments.CreateDirectRequestLineItemsItem` — What the buyer is purchasing. Each entry names an existing variant by `variant_id`. Several entries form a cart, which requires every variant to be compatible, belong to this account, and use the same currency.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The member to charge, prefixed `mber_`. When omitted the buyer is resolved from `billing_details.email`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Custom metadata to attach to the payment.
    
</dd>
</dl>

<dl>
<dd>

**offSession:** `*bool` — Whether the charge is merchant-initiated, with the buyer not present. Defaults to false. When true, `payment_method.card.network_transaction_id` is required: a merchant-initiated charge on a card Whop has not charged before carries the id of the card's prior customer-initiated transaction. No 3D Secure step is offered: an issuer that requires the buyer to authenticate declines the charge, and the payment fails with that reason so the card can be charged again with the buyer present. A declined card is not saved.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*payments.CreateDirectRequestPaymentMethod` — The payment method to charge, as the raw details the caller holds. Raw details are accepted only on the vault host, where Whop's vault tokenizes them in transit; the official SDKs route this operation there. Whop's own clients, which tokenize with the Basis Theory SDK, send the resulting token intent id to the regular host.
    
</dd>
</dl>

<dl>
<dd>

**plan:** `*payments.CreateDirectRequestPlan` — Deprecated: send `variant`, which takes `billing_type` in place of `plan_type`. Accepted only from callers pinned to an API version before 2026-10-27-2.
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Deprecated: send `variant_id`. Accepted only from callers pinned to an API version before 2026-10-27-2.
    
</dd>
</dl>

<dl>
<dd>

**quoteID:** `*string` — A payment quote from `POST /payment_quotes`, prefixed `pq_`. The payment charges exactly the quote: its purchase (its variants and quantities, or the `variant` it priced), which this body may then omit, its promo code, and its tax, the quote's `tax_amount` rather than a figure calculated now. Omit it, or send null, to have tax calculated when the payment is charged. The quote must belong to `account_id`. A purchase field you omit or send as null takes the quote's value; the buyer's email, the addresses and the payment method are this request's own, never the quote's. Whatever you do send must describe the quoted purchase: the same variants, quantities and promo code. A quote that priced `variant` takes only the same `variant` you sent to `POST /payment_quotes` (or omit the purchase to take the quoted one), never `variant_id` or `line_items`, and a quote that priced variants by id never takes `variant`. Unless the quote located no buyer (`located_by` is null), the address the payment carries (its shipping address, else its billing address) must put the buyer where the quote priced tax, by country, state and postal code; otherwise the payment is refused with 400 before the payment method is used. A quote located by IP address or by the country the buyer chose (`located_by` is `ip_address` or `presentment_country`) is a preview and cannot be paid. A `card_present` payment takes only a quote priced with a `card_present` `payment_method`, and its `discount` and `line_items[].discount` must be the ones the quote priced. Any other payment refuses such a quote. A quote is consumed by one payment: a declined payment keeps it and can be retried; a new payment needs a new quote. A quote cannot be charged by a processor that doesn't take quotes, such as a seller's own connected PayPal account; such a payment is refused before the payment method is used. A quote priced in a `presentment_currency` is charged in that currency at the quote's `exchange_rate`. A payment refused over its quote carries an error `code`. `quote_expired`: the quote has expired; quote again. `quote_tax_unavailable`: the quote could not price tax; quote again, or omit `quote_id`. `quote_preview_only`: the quote was located by IP address or by the country the buyer chose; quote again with the buyer's address. `quote_in_use` (409): another payment holds the quote. `quote_mismatch`: the purchase or the buyer's address is not the one quoted. `quote_rate_expired`: the exchange rate the quote was priced at has moved too far to charge; quote again. `payment_method_currency_unsupported`: the payment method cannot pay in the quote's currency; use another method, or quote again in another currency. `quote_processor_unsupported`: the payment would be processed by a processor that doesn't take quotes, such as a seller's own connected PayPal account; use another method, or omit `quote_id` to have tax calculated when the payment is charged.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step such as 3D Secure. An absolute https URL without credentials, at most 2,048 characters.
    
</dd>
</dl>

<dl>
<dd>

**setupFutureUsage:** `*payments.CreateDirectRequestSetupFutureUsage` — Attests that the buyer was told the card will be saved for later charges. `off_session` for merchant-initiated charges, `on_session` for buyer-present ones.
    
</dd>
</dl>

<dl>
<dd>

**statementDescriptor:** `*string` — Overrides the text on the buyer's card statement for this payment only. Must start with `WHOP*`, be 5-22 characters, contain at least one letter, and use only Latin letters, numbers, spaces, underscores, hyphens, or asterisks.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payments LevelsRebate
<details><summary><code>client.Payments.LevelsRebate.Retrieve(PaymentID) -> *whopsdk.PaymentLevelsRebate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the part of its account's monthly Whop Levels rebate a card payment earned: the processing fee above its level's rate, once the month its fee posted in has closed. The rebate is paid to the account as one sum each month, so the payment's own amounts and fees never change.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payments.RetrieveLevelsRebateRequest{
    PaymentID: "payment_id",
}
client.Payments.LevelsRebate.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**paymentID:** `string` — The payment whose rebate to retrieve, prefixed `pay_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payouts Methods
<details><summary><code>client.Payouts.Methods.List() -> *payouts.ListMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the bank accounts, wallets, and crypto addresses an account or user can pay out to, newest first.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.ListMethodsRequest{}
client.Payouts.Methods.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID (a biz_ identifier). Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*payouts.ListMethodsRequestStatus` — Optional status filter. `created` means saved but unused, `active` means a payout through it succeeded, `broken` means the last payout failed and the method needs fixing.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*float64` — Optional payout amount in whole currency units, for example `250.00`. When provided, each method includes a quote with the estimated fee, amount received, and delivery date for that amount.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Currency code of the amount, for example `usd`. Only meaningful with amount or include_limits.
    
</dd>
</dl>

<dl>
<dd>

**includeRecipients:** `*bool` — When true, also includes bill-pay recipient methods tied to this funding account. Defaults to false, returning only the account's own payout methods.
    
</dd>
</dl>

<dl>
<dd>

**includeLimits:** `*bool` — When true, the response also carries limits — the live per-speed payout caps the account's payout requests are validated against, in the requested currency. Requires the payout:withdrawal:read scope.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Methods.Create(request) -> *payouts.CreateMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Saves a bank account, wallet, or crypto address an account or user can pay out to, from a method listed by `GET /payouts/supported_methods`. Sensitive details are vaulted in transit and never stored raw. Without `recipient`, the destination must belong to the verified payout account holder. Withdrawing to a third-party account can trigger a compliance hold. Pass `recipient` to save a bank method for a third party.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.CreateMethodsRequest{
    SupportedPayoutMethodID: "podst_xxxxxxxxxxxxxx",
}
client.Payouts.Methods.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account to add the payout method for, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**destinationCurrency:** `*string` — Currency the supported payout method delivers payouts in.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `map[string]string` — The supported payout method's required field values, keyed by field id. List them with `GET /payouts/supported_methods?supported_payout_method_id=...`. Field ids are stable `fld_` identifiers you may hardcode. They never change for a given field. Card-number fields require a Basis Theory token id. Other fields retain their documented required-field formats. For a U.S. bank routing-number field, a raw nine-digit value must also pass the ABA checksum. A validation failure returns the method's full required_fields schema alongside the error. Required whenever the account details are supplied directly. For bank accounts without `recipient`, `fld_bank_account_name` must match the verified account holder or business name.
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` — Whether to make this the account's default payout method.
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `*string` — A label for the payout method, unique per destination.
    
</dd>
</dl>

<dl>
<dd>

**paypalLinkToken:** `*string` — The token your `return_url` received after a Log in with PayPal session started with `POST /payouts/paypal_link_sessions`. Use it for a PayPal supported payout method instead of `fields`. Sending `fields` or `plaid_public_token` alongside it is rejected, and `nickname` is ignored because Whop names the method after the PayPal email. The PayPal holder's name must match the name on the account's payout setup, and the PayPal email address must be confirmed. An account PayPal reports as unverified is saved and flagged on the method's log rather than refused. Single use. Expires 15 minutes after the login.
    
</dd>
</dl>

<dl>
<dd>

**recipient:** `*payouts.CreateMethodsRequestRecipient` — Creates a recipient payout account linked to the funding ledger as a non-default account, then saves the bank method on it. No Whop user, Whop account, or recipient ledger is created. A valid recipient email is required. Recipient methods cannot be default or recurring methods and cannot use Plaid.
    
</dd>
</dl>

<dl>
<dd>

**supportedPayoutMethodID:** `string` — The supported payout method to save (a podst_ identifier from a previous listing).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user to add the payout method for, prefixed `user_`. Provide this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Methods.Delete(ID) -> *payouts.DeleteMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a saved payout method so it can no longer receive payouts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.DeleteMethodsRequest{
    ID: "id",
}
client.Payouts.Methods.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Payout method ID, prefixed `potk_`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Payouts.Methods.Update(ID, request) -> *payouts.UpdateMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Changes the label used to identify a saved payout method, makes it the account's default payout method, or updates the payout address on file for it. Send `address` on its own: it cannot be combined with `nickname` or `is_default`. Address updates require the `payout:account:update` scope as well, on the same account, and are supported only for bank and wallet payout methods, not recipient payout methods.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.UpdateMethodsRequest{
    ID: "id",
}
client.Payouts.Methods.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Payout method ID, prefixed `potk_`.
    
</dd>
</dl>

<dl>
<dd>

**address:** `*payouts.UpdateMethodsRequestAddress` — The payout address to keep on file for this payout method. Only the fields you send are changed; blank fields are ignored.
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` — Set to `true` to make this the account's default payout method. `false` is not accepted.
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `*string` — New label for the payout method, with at least one non-whitespace character and a maximum of 100 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payouts PaypalLinkSessions
<details><summary><code>client.Payouts.PaypalLinkSessions.Create(request) -> *payouts.CreatePaypalLinkSessionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Starts a Log in with PayPal session so PayPal itself can confirm the account holder owns a verified PayPal account. Send the holder to `authorize_url`. After they log in, PayPal returns them to Whop, and Whop redirects the browser to your `return_url`. The redirect adds a `paypal_link_token` query parameter to pass to `POST /payouts/methods`. If the login fails or is canceled, `return_url` receives an `error` query parameter (`paypal_login_canceled` or `paypal_login_failed`) instead. The payout method saved this way pays the email on the PayPal account. Its holder name must match the name on the account's payout setup.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.CreatePaypalLinkSessionsRequest{
    ReturnURL: "https://example.com/settings/payouts",
    SupportedPayoutMethodID: "podst_xxxxxxxxxxxxxx",
}
client.Payouts.PaypalLinkSessions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The account that will own the PayPal payout method, prefixed `biz_`. Provide this or `user_id`.
    
</dd>
</dl>

<dl>
<dd>

**destinationCurrency:** `*string` — Currency the PayPal payout method will deliver payouts in.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `string` — Where to send the holder once the PayPal login finishes. Must be an `https` URL whose host is a domain added to the account, or to its platform, with `POST /domains` and `verification: {}`; the domain doesn't need to finish verifying. Whop's own pages and `https://localhost` are also accepted; they're the only options for a `user_id` session. It receives `paypal_link_token` on success or `error` on failure.
    
</dd>
</dl>

<dl>
<dd>

**supportedPayoutMethodID:** `string` — The PayPal supported payout method to connect (a `podst_` identifier whose `supports_paypal_login` is true).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user who will own the PayPal payout method, prefixed `user_`. Provide this or `account_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Payouts SupportedMethods
<details><summary><code>client.Payouts.SupportedMethods.List() -> *payouts.ListSupportedMethodsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the payout methods an account or user is eligible to add. Pass a result's ID as `supported_payout_method_id` to `POST /payouts/methods` to save one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &payouts.ListSupportedMethodsRequest{}
client.Payouts.SupportedMethods.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — The owning account ID (a biz_ identifier). Provide this or user_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The owning user ID (a user_ identifier). Provide this or account_id.
    
</dd>
</dl>

<dl>
<dd>

**country:** `*string` — ISO 3166-1 alpha-2 country code for the bank account or wallet, such as `US`. Defaults to the country of supported_payout_method_id when one is given, otherwise the payout account's country.
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*float64` — Optional payout amount in whole currency units, for example `250.00`. When provided, each destination includes per-currency fee and delivery quotes.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Currency code of the amount, for example `usd`. Only meaningful with amount.
    
</dd>
</dl>

<dl>
<dd>

**supportedPayoutMethodID:** `*string` — Narrows the list to one supported payout method (a podst_ identifier) and includes the required_fields needed to save it as a payout method.
    
</dd>
</dl>

<dl>
<dd>

**destinationCurrency:** `*string` — Currency the supported payout method would deliver payouts in. Only meaningful with supported_payout_method_id; required fields vary by destination currency.
    
</dd>
</dl>

<dl>
<dd>

**partyType:** `*payouts.ListSupportedMethodsRequestPartyType` — Who will own the payout method. `first_party` is the account itself. `third_party` is a recipient the account pays, saved with `recipient` on `POST /payouts/methods`, which needs no identity fields. Only meaningful with supported_payout_method_id.
    
</dd>
</dl>

<dl>
<dd>

**includeIndividualBanks:** `*bool` — Whether to list each bank as its own payout method in countries where people choose a bank by name. Each bank has `parent_id` set to the bank deposit method that lists it. When `false`, these countries list one bank deposit method instead.
    
</dd>
</dl>

<dl>
<dd>

**genericOnly:** `*bool` — In countries that list methods by payout route, only list one generic method per route and receiving currency. Each is the method that costs least for the amount, and has `category` and `rail` set. Returns an empty list there when no generic method is available. Other countries list as without this parameter.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SetupIntents Direct
<details><summary><code>client.SetupIntents.Direct.Create(request) -> *whopsdk.SetupIntent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Saves a card for later charges from card details you hold yourself, for integrators whose own systems are PCI compliant. Send this operation to the vault host, which tokenizes the card before it reaches Whop; the official SDKs route it there, and raw card details sent to the regular host are refused. The setup runs in the background: poll Retrieve setup status for its outcome and for anything the buyer must still do, such as 3D Secure. Once it succeeds, the saved payment method arrives on the `setup_intent.succeeded` webhook and in List payment methods for the member.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &setupintents.CreateDirectRequest{
    AccountID: "biz_xxxxxxxxxxxxxx",
    BillingDetails: &setupintents.CreateDirectRequestBillingDetails{
        Address: &setupintents.CreateDirectRequestBillingDetailsAddress{
            Country: "US",
            PostalCode: "94105",
        },
        Email: "dana@shinetime.example",
        Name: "Dana Whitfield",
    },
    PaymentMethod: &setupintents.CreateDirectRequestPaymentMethod{
        Type: setupintents.CreateDirectRequestPaymentMethodTypeCard,
    },
}
client.SetupIntents.Direct.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `string` — The account the card is saved for, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**billingDetails:** `*setupintents.CreateDirectRequestBillingDetails` — The buyer's billing details.
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — The currency the card will be charged in, as a three-letter code. Defaults to usd.
    
</dd>
</dl>

<dl>
<dd>

**memberID:** `*string` — The member the card belongs to, prefixed `mber_`. When omitted the buyer is resolved from `billing_details.email`.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]*string` — Custom metadata to attach to the setup.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*setupintents.CreateDirectRequestPaymentMethod` — The payment method to save, as the raw details the caller holds. Raw details are accepted only on the vault host, where Whop's vault tokenizes them in transit; the official SDKs route this operation there. Whop's own clients, which tokenize with the Basis Theory SDK, send the resulting token intent id to the regular host.
    
</dd>
</dl>

<dl>
<dd>

**returnURL:** `*string` — Where the buyer continues after completing an off-site step such as 3D Secure. An absolute https URL without credentials, at most 2,048 characters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Stats Reports
<details><summary><code>client.Stats.Reports.PartnerRevenueLines() -> *stats.PartnerRevenueLinesReportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The revenue lines charged to the businesses that the team of a partner business referred. Each row shows the commission paid to the partner business on that line. Lines that share an income source show the whole commission of that source. A team member who is not an owner sees only the referrals of their own team. While a day of the window is still being read, `commission` and `paid` are `null` on every row. A line may be missing. The days fill within minutes, so read the report again.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.PartnerRevenueLinesReportsRequest{
    ReferringAccountID: "referring_account_id",
}
client.Stats.Reports.PartnerRevenueLines(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**referringAccountID:** `string` — Partner business to report on, prefixed `biz_`.
    
</dd>
</dl>

<dl>
<dd>

**breakdownBy:** `*stats.PartnerRevenueLinesReportsRequestBreakdownBy` — `revenue_line` for one row per revenue line. Omit it for one row per window with the total commission.
    
</dd>
</dl>

<dl>
<dd>

**columns:** `*string` — Comma-separated columns to return on each row. Defaults to `commission,paid`. `income_source` is available on `revenue_line` rows.
    
</dd>
</dl>

<dl>
<dd>

**windows:** `*string` — Comma-separated windows of at most 366 days, at most four, in the syntax every report accepts. Each window covers whole days, through the end of its last day. A `prev:` window covers as many days and ends where the window it precedes starts. Defaults to `30d`.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA zone that the days of each window fall in. Defaults to `Etc/UTC`.
    
</dd>
</dl>

<dl>
<dd>

**revenueLine:** `*string` — Comma-separated revenue lines to keep.
    
</dd>
</dl>

<dl>
<dd>

**incomeSource:** `*string` — Comma-separated income sources to keep.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*stats.PartnerRevenueLinesReportsRequestOrder` — The requested metric that ranks rows, by its value in the first window. Defaults to the first requested metric.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*stats.PartnerRevenueLinesReportsRequestDirection` — Ranking direction. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**convertTo:** `*string` — Currency code to return money in. Defaults to `usd`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.PartnerRevenueLinesReportsRequestMode` — Whose figures the report reads, one of the modes the report has.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Stats.Reports.PlatformTrends() -> *stats.PlatformTrendsReportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves payments across all of Whop for up to four windows at once. Pass `breakdown_by` to split them by business type, industry type, product category, account country, or customer country. The report covers the whole platform, so it takes no `account_id`. Public mode requires no authentication.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.PlatformTrendsReportsRequest{}
client.Stats.Reports.PlatformTrends(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**breakdownBy:** `*stats.PlatformTrendsReportsRequestBreakdownBy` — What each row is. Omit it for one row per window, holding the window's total.
    
</dd>
</dl>

<dl>
<dd>

**columns:** `*string` — Comma-separated properties and metrics to return on each row. `business_type` can ride along on `industry_type` rows. Defaults to `gross_revenue,businesses`.
    
</dd>
</dl>

<dl>
<dd>

**windows:** `*string` — Comma-separated windows, at most four: `1d`, `7d`, `30d`, `90d`, `365d`, `mtd`, `qtd`, `ytd`, `all_time`, an explicit `2026-09-01..2026-10-01`, any of these prefixed `prev:` for the equal-length period before, or suffixed `@2026-09-01` to end earlier. Defaults to `30d`.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA zone that day, month, quarter and year boundaries fall in. Defaults to `Etc/UTC`.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*stats.PlatformTrendsReportsRequestOrder` — The requested metric that ranks rows, by its value in the first window. Defaults to the first requested metric.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*stats.PlatformTrendsReportsRequestDirection` — Ranking direction. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**convertTo:** `*string` — Currency every money metric is converted into. Defaults to `usd`.
    
</dd>
</dl>

<dl>
<dd>

**businessType:** `*string` — Only counts payments to businesses of these comma-separated business types, such as `education`.
    
</dd>
</dl>

<dl>
<dd>

**industryType:** `*string` — Only counts payments to businesses in these comma-separated industry types, such as `options_trading`.
    
</dd>
</dl>

<dl>
<dd>

**productCategory:** `*string` — Only counts payments for products in these comma-separated product categories, such as `algo_trading_program`.
    
</dd>
</dl>

<dl>
<dd>

**accountCountry:** `*string` — Only counts payments to accounts located in these comma-separated countries, as ISO 3166-1 alpha-2 codes such as `US`.
    
</dd>
</dl>

<dl>
<dd>

**customerCountry:** `*string` — Only counts payments from customers in these comma-separated countries, as ISO 3166-1 alpha-2 codes such as `US`.
    
</dd>
</dl>

<dl>
<dd>

**blueprint:** `*string` — Only counts payments to businesses with an app created from one of these comma-separated blueprint app IDs, such as `app_xxxxxxxxxxxxxx`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.PlatformTrendsReportsRequestMode` — Whose figures the report reads, one of the modes the report has.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Stats.Reports.Build(Metric) -> *stats.BuildReportsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Builds a report of the metric in the path and any `additional_metrics`, with one value for each metric over the period. With `breakdown_by`, each period has one row for each value of the property, ranked by `order`. Filtering by one cohort, as `{anchor}_{interval}={start date}`, and breaking down by `account` lists that cohort's members. To get a value for each interval, use `GET /stats/{metric}/time_series`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.BuildReportsRequest{
    Metric: "metric",
}
client.Stats.Reports.Build(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**metric:** `string` 

Key of the primary metric to read. List the metrics with `GET /stats`.

| Metric | Description |
| --- | --- |
| `ad_spend_usd` | Ad spend in US dollars, as each business is charged it. With mode=global, across Whop. |
| `fees_usd` | Fees in US dollars, by ledger posting date. For an account, fees Whop charges that account. With mode=platforms, total fees Whop charges the platform's businesses. With mode=global, Whop's processor and payment fee costs. Costs without a linked payment remain unattributed and are included in global totals. |
| `gmv_usd` | Gross merchandise value in US dollars, from the ledger. It counts payments into the balance of a business and passthrough GMV, less reversals. With mode=global or mode=public, across Whop. Without a mode, of the account named. |
| `gross_profit_usd` | Whop's gross profit in US dollars, from the ledger. It is Whop's income less its costs, without FX gains and losses. A cost counts when its payment settles, so the last few days are too high until their costs count. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `income_usd` | Whop's own income in US dollars, from the ledger. It is the signed sum of the ledger lines that Whop books as income. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `member_count` | Number of members of the account, without drafted members. By `metadata_key`, the number of the account's newest 50,000 members that have each metadata key, for at most 500 keys. Filtered by `metadata_key`, the number of those newest members that have at least one of the keys. |
| `network_volume_usd` | Network volume in US dollars. With mode=global, across Whop. With mode=platforms and account_id, of the connected accounts of that platform. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. Without a mode, of the account named. |
| `partners_payouts_usd` | What partners are paid on businesses' sales and other income, in US dollars, at the time each payout was created. A payout counts at its projected amount until it settles, then at the amount paid. It counts first tier, second tier, blueprint and deal participant payouts that are awaiting settlement, pending or completed, commission advances included. With mode=global, across Whop. With mode=partners and account_id, the payouts credited to that partner organization, each under the business it was earned on or that business's parent. |
    
</dd>
</dl>

<dl>
<dd>

**additionalMetrics:** `*string` — Comma-separated keys of additional metrics to read alongside `metric`. A request can read at most 10 metrics in total, including `metric`.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.BuildReportsRequestMode` — Whose figures to read. Each metric must have the mode. Defaults to `owner`, the account or user named.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account to read, prefixed `biz_`. Defaults to the account of your credential.
    
</dd>
</dl>

<dl>
<dd>

**accountIDs:** `*string` — Comma-separated accounts to read together, 1 to 50, each prefixed `biz_`. Use it in place of `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — User to read, prefixed `user_`, for a metric that measures a user. Use it in place of `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**period:** `*string` — Period to read, up to now. Use a number of days such as `30d`, or `mtd`, `qtd` or `ytd`. Defaults to `30d`.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Start of the period, as an ISO 8601 date or timestamp. Use it with `to` in place of `period`.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — End of the period, as an ISO 8601 date or timestamp. The period stops before this time.
    
</dd>
</dl>

<dl>
<dd>

**compareTo:** `*stats.BuildReportsRequestCompareTo` — Adds a second period. `previous_period` is the period of the same length before. `previous_year` is the same period one year before.
    
</dd>
</dl>

<dl>
<dd>

**breakdownBy:** `*string` 

Property that splits the answer into one row for each value, such as `source`. Each metric must have the property. A property also filters the answer: pass its key with a comma-separated list of values.

| Property | Description |
| --- | --- |
| `account` | Business that the figures came from, prefixed `biz_`. Figures of users, and figures that came from no business, have no account. |
| `account_country` | Country of the account. |
| `business_type` | Business type of the account, such as `education`. |
| `card_brand` | Card brand used for the payment, such as visa or amex. |
| `card_funding` | Card funding type, such as credit, debit or prepaid. |
| `card_segment` | Card segment reported by the provider, such as consumer or commercial. |
| `category` | Category of the ledger line, such as `application_fee`. |
| `customer_country` | Country of the customer who paid. |
| `daily_budget_band` | Band of the daily budget of the ad campaign that spent, in US dollars, such as `100_250` or `no_daily_budget`. |
| `industry_type` | Industry type of the account. Each industry type is in one business type. |
| `member` | Member of the team of a partner organization, prefixed `mber_`. |
| `metadata_key` | Key in the metadata of the records that a metric counts, such as members. |
| `payment_attribution` | Whether a cost is linked to a payment (direct) or has no linked payment (unattributed). |
| `product` | Product that was sold. |
| `product_category` | Category of the product that was sold. |
| `psp` | Processor account associated with the payment or fee. |
| `source` | Kind of money movement, such as `payments`, `withdrawals` or `card_spend`. |
| `status` | Status of the records a metric counts, such as `pending` or `completed`. |
| `tier` | Partner tier of a payout: `first`, `second`, `blueprint` or `deal_participants`. |
    
</dd>
</dl>

<dl>
<dd>

**breakdownLimit:** `*int` — With `breakdown_by`, how many values keep a row of their own: the largest by the metric over the period, from 1 to 500. The rest are summed into one more row, whose property has a `null` `id`. Takes one metric and no `compare_to`.
    
</dd>
</dl>

<dl>
<dd>

**window:** `*string` — Trailing span that each value includes, such as `30d`. Each metric must have the window.
    
</dd>
</dl>

<dl>
<dd>

**aggregation:** `*stats.BuildReportsRequestAggregation` — How each metric becomes one value over the period. Defaults to the first aggregation of each metric.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*string` — Interval that `aggregation=average` divides by, such as `day`. Required with `average`. Not used with other aggregations.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*string` — Metric that ranks the rows, by its value in the first period. Defaults to the path metric.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*stats.BuildReportsRequestDirection` — Direction of the ranking. Defaults to `desc`.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Stats TimeSeries
<details><summary><code>client.Stats.TimeSeries.Retrieve(Metric) -> *stats.RetrieveTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a metric as a series of points over a time range for an account or user. For an aggregate that is not bucketed over time, use a report from `GET /stats/reports`. The `market_prices` metric and `mode=public` reads are public and require no authentication. Each metric takes its own scope: most need `stats:read`, the earnings, markup revenue and `platform_markup_amount` metrics need `company:balance:read`, `markup_earning_estimate` needs `company:update_child_fees`, `ad_delivery`, `ad_campaign_score`, `people` and `events` also accept `ad_campaign:read`, and `cashback` and `cashback_qualified_spend` also accept `payout:account:read`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.RetrieveTimeSeriesRequest{
    Metric: "metric",
    From: "from",
    To: "to",
    AdCampaignIDs: []*string{
        whopsdk.String(
            "adcamp_xxxxxxxxxxxxxx",
        ),
    },
    AdGroupIDs: []*string{
        whopsdk.String(
            "adgrp_xxxxxxxxxxxxxx",
        ),
    },
    AdIDs: []*string{
        whopsdk.String(
            "ad_xxxxxxxxxxxxxx",
        ),
    },
    AccountIDs: []*string{
        whopsdk.String(
            "biz_xxxxxxxxxxxxxx",
        ),
    },
    RunnerIDs: []*string{
        whopsdk.String(
            "user_xxxxxxxxxxxxxx",
        ),
    },
}
client.Stats.TimeSeries.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**metric:** `string` — The metric to retrieve, for example `net_revenue`. The Stats overview lists every metric key. The metric sets the unit and the properties you can filter or break down by.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account this query concerns, prefixed `biz_`, or `platform` for all of Whop.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user this query concerns, for example user_AbC123. Available on metrics that support user subjects, such as account_balance.
    
</dd>
</dl>

<dl>
<dd>

**from:** `string` — Start of the range — a date (YYYY-MM-DD), expanded to the start of that day, or an ISO 8601 timestamp (for example 2026-07-16T16:37:00Z), used exactly.
    
</dd>
</dl>

<dl>
<dd>

**to:** `string` — End of the range — a date (YYYY-MM-DD), expanded to the end of that day, or an ISO 8601 timestamp (for example 2026-07-17T16:37:00Z), used exactly. Funnel entry ranges cannot exceed 90 days.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*stats.RetrieveTimeSeriesRequestInterval` — How wide each point is. Defaults to day. Snapshot metrics are day-only. Funnels support at most 2,000 first-entry cohort buckets.
    
</dd>
</dl>

<dl>
<dd>

**breakdownBy:** `*string` — Split the metric out by one of its properties — each point gets a breakdown array. For example breakdown_by=currency returns an entry for usd, an entry for eur, and so on. Funnels use a property of the first matched event, with at most 300 groups. experiment_id and variant require an exposure as step 1. For funnel source breakdowns, steps[1][source]=whop:* groups by campaign, whop:<campaign>:* by ad group, and whop:<campaign>:<group>:* by ad. See the metric catalog for supported breakdowns.
    
</dd>
</dl>

<dl>
<dd>

**convertTo:** `*string` — Display currency for money metrics — every amount is converted into this ISO currency using the exchange rate on each period's date. Defaults to usd. For the ads metrics (ad_spend, ad_delivery), pass the account's ads reporting currency to match the ad entity endpoints. On transaction metrics, it is ignored when you filter or break down by currency (those report the original transaction currency, unconverted).
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*string` — Select the source currency or asset on metrics that list currency. For transaction metrics, for example currency=eur, values are reported without conversion. For market_prices, use btc or xaut and convert_to=usd. Pair with breakdown_by=currency to split a metric by currency.
    
</dd>
</dl>

<dl>
<dd>

**timeZone:** `*string` — IANA time zone to bucket the series in, for example America/New_York. Defaults to UTC. Metrics that are UTC only, such as snapshot metrics, accept only UTC.
    
</dd>
</dl>

<dl>
<dd>

**paymentMethod:** `*string` — Filter to a single payment method, for example card or crypto. Available on metrics that list payment_method.
    
</dd>
</dl>

<dl>
<dd>

**cardNetwork:** `*string` — Filter to a single card brand, for example visa. A refinement of payment_method=card. Available on metrics that list card_network.
    
</dd>
</dl>

<dl>
<dd>

**disputeReason:** `*string` — Filter disputes to a normalized reason, for example product_not_received. Pair with breakdown_by=dispute_reason to split dispute counts by reason.
    
</dd>
</dl>

<dl>
<dd>

**source:** `*string` — Filter to a single GMV source, for example payments — or, on the traffic metrics, a visit source (whop_ads, direct, or a utm_source value). Pair with breakdown_by=source to split by source. Available on metrics that list source.
    
</dd>
</dl>

<dl>
<dd>

**hostname:** `*string` — Filter traffic metrics to one website hostname, for example shop.example.com. On the events and people metrics, comma-separated hostnames match any listed hostname. Pair with breakdown_by=hostname to split by website.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*string` — Filter traffic metrics to one page — a hostname plus normalized path, for example shop.example.com/pricing. Pair with breakdown_by=page to split by page.
    
</dd>
</dl>

<dl>
<dd>

**deviceType:** `*string` — Filter traffic metrics to one device type: desktop, mobile, tablet, or unknown. Pair with breakdown_by=device_type to split by device.
    
</dd>
</dl>

<dl>
<dd>

**countryCode:** `*string` — Filter traffic metrics to one visitor country (uppercase ISO 3166-1 alpha-2, for example US). Pair with breakdown_by=country_code to split by country.
    
</dd>
</dl>

<dl>
<dd>

**eventName:** `*string` — Filter the events metric to one tracked event name, for example pixel.page or pixel.custom. Pair with breakdown_by=event_name to split by event.
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*stats.RetrieveTimeSeriesRequestEventType` — Filter the events metric to a canonical group of events: page_view (pixel page views plus whop.com store views), checkout_start (hosted and embedded checkout views), or other. Pair with breakdown_by=event_type to split by group.
    
</dd>
</dl>

<dl>
<dd>

**customName:** `*string` — Filter the events metric to one merchant-defined custom event name. Only valid alongside event_name=pixel.custom. Pair with breakdown_by=custom_name to split custom events by name.
    
</dd>
</dl>

<dl>
<dd>

**segment:** `*string` — Filter to a single wallet-balance segment, for example available. Pair with breakdown_by=segment to split the balance. Available on metrics that list segment.
    
</dd>
</dl>

<dl>
<dd>

**category:** `*string` — Filter to a single balance-activity category, for example payments. Pair with breakdown_by=category to split the activity. Available on metrics that list category.
    
</dd>
</dl>

<dl>
<dd>

**merchant:** `*string` — Filter to a single cashback merchant bucket, for example whop-ads. Pair with breakdown_by=merchant to split cashback by merchant. Available on metrics that list merchant.
    
</dd>
</dl>

<dl>
<dd>

**feeType:** `*string` — Filter to a single fee type. Pair with breakdown_by=fee_type to split fees by type. Available on metrics that list fee_type.
    
</dd>
</dl>

<dl>
<dd>

**product:** `*string` — Filter to a single product (access pass id), for example prod_AbC123. Pair with breakdown_by=product. Available on metrics that list product.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` — Filter to a single membership status. Pair with breakdown_by=status. Available on metrics that list status.
    
</dd>
</dl>

<dl>
<dd>

**accessLevel:** `*string` — Filter to a single access level. Pair with breakdown_by=access_level. Available on metrics that list access_level.
    
</dd>
</dl>

<dl>
<dd>

**mostRecentAction:** `*string` — Filter to a single most-recent member action. Pair with breakdown_by=most_recent_action. Available on metrics that list most_recent_action.
    
</dd>
</dl>

<dl>
<dd>

**referredUserID:** `*string` — Filter a referral metric to the businesses attributed to one person you referred, for example user_AbC123. Available on metrics that list referred_user_id.
    
</dd>
</dl>

<dl>
<dd>

**adCampaignIDs:** `*string` — Ad campaign ids (adcamp_...) to scope the report to; stats are summed across them. Available on metrics that list ad_campaign_ids.
    
</dd>
</dl>

<dl>
<dd>

**adGroupIDs:** `*string` — Ad group ids (adgrp_...) to scope the report to; stats are summed across them. Available on metrics that list ad_group_ids.
    
</dd>
</dl>

<dl>
<dd>

**adIDs:** `*string` — Ad ids (ad_...) to scope the report to; stats are summed across them. Available on metrics that list ad_ids.
    
</dd>
</dl>

<dl>
<dd>

**snapshotWindow:** `*stats.RetrieveTimeSeriesRequestSnapshotWindow` — Window used by a snapshot metric. Ordinary snapshots accept 30d as their trailing activity window. Cohorted dispute metrics accept 7d or 28d as the sales-transaction pool; their attribution window is fixed in the metric name. Card network program metrics accept 7d, 14d, 28d, or 56d. Each metric lists its accepted values in the catalog.
    
</dd>
</dl>

<dl>
<dd>

**event:** `*string` — Filter the events metric to one or more full event names, for example payment.completed or pixel.lead. Comma-separated names match any listed event. Use group_by=event for separate groups. Available on metrics that list event.
    
</dd>
</dl>

<dl>
<dd>

**businessType:** `*string` — Filter to one business type, for example `education`. Pair with `breakdown_by=business_type` to split by business type. Available on metrics that list `business_type`.
    
</dd>
</dl>

<dl>
<dd>

**industryType:** `*string` — Filter to one industry type, for example `options_trading`. Pair with `breakdown_by=industry_type` to split by industry type. Available on metrics that list `industry_type`.
    
</dd>
</dl>

<dl>
<dd>

**productCategory:** `*string` — Filter to one product category, for example `algo_trading_program`. Pair with `breakdown_by=product_category` to split by product category. Available on metrics that list `product_category`.
    
</dd>
</dl>

<dl>
<dd>

**accountCountry:** `*string` — Filter to accounts located in one country, as an ISO 3166-1 alpha-2 code such as `US`. Pair with `breakdown_by=account_country` to split by account country. Available on metrics that list `account_country`.
    
</dd>
</dl>

<dl>
<dd>

**issuer:** `*string` — Filter to one card-issuing bank, named as the processor reports it, for example JPMORGAN CHASE BANK N A, or unknown for payments with no reported bank. Available on metrics that list issuer.
    
</dd>
</dl>

<dl>
<dd>

**webhookID:** `*string` — The webhook to count deliveries for, for example hook_AbC123. Required by webhook_deliveries, and must belong to account_id or one of its apps.
    
</dd>
</dl>

<dl>
<dd>

**conversionWindow:** `*string` — Funnel only. Time allowed from the first event to the final event: integer minutes, hours, or days, up to 30d.
    
</dd>
</dl>

<dl>
<dd>

**matureOnly:** `*bool` — Funnel only. Include only entrants whose full conversion window has elapsed. Required for confidence intervals and comparisons.
    
</dd>
</dl>

<dl>
<dd>

**steps:** `*whopsdk.RetrieveTimeSeriesRequestSteps` — Funnel only. Required when metric=funnel. 2 to 10 ordered events per person, as consecutive one-based bracket parameters such as `steps[1][event]=pixel.page&steps[1][page]=/pricing*&steps[2][event]=payment.completed`. Values are scalar strings, never JSON. A person's first step 1 match inside `from`/`to` anchors their cohort, breakdown, and conversion window; later matches do not restart it. Other events may occur between steps, and conversions may land after `to`. For an experiment funnel, make `experiment.exposure` step 1 and pass `breakdown_by=variant`.
    
</dd>
</dl>

<dl>
<dd>

**compareTo:** `*string` — Funnel only. The breakdown value to use as baseline for whole-window final conversion. Requires breakdown_by and mature_only=true. Defaults confidence_level to 0.95. Also returns all_entrant_totals, which include entrants whose conversion window has not elapsed yet. Comparisons are left out until the baseline has mature entrants.
    
</dd>
</dl>

<dl>
<dd>

**confidenceLevel:** `*float64` — Funnel only. Confidence level for whole-window final conversion intervals, for example 0.95. Requires mature_only=true. Exposure steps must each filter one user- or visitor-randomized experiment.
    
</dd>
</dl>

<dl>
<dd>

**contactable:** `*bool` — People metric only: contactable equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasPurchased:** `*bool` — People metric only: has_purchased equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenAfter:** `*time.Time` — People metric only: first_seen_at greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenBefore:** `*time.Time` — People metric only: first_seen_at less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenAfter:** `*time.Time` — People metric only: last_seen_at greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenBefore:** `*time.Time` — People metric only: last_seen_at less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**firstSeenWithinDays:** `*int` — People metric only: first_seen_at within this many days of now. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**lastSeenWithinDays:** `*int` — People metric only: last_seen_at within this many days of now. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**known:** `*bool` — People metric only: known equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasEmail:** `*bool` — People metric only: has_email equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**hasPhone:** `*bool` — People metric only: has_phone equals this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvGt:** `*float64` — People metric only: ltv greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvGte:** `*float64` — People metric only: ltv greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvLt:** `*float64` — People metric only: ltv less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**ltvLte:** `*float64` — People metric only: ltv less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovGt:** `*float64` — People metric only: aov greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovGte:** `*float64` — People metric only: aov greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovLt:** `*float64` — People metric only: aov less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**aovLte:** `*float64` — People metric only: aov less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGt:** `*float64` — People metric only: purchase_count greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountGte:** `*float64` — People metric only: purchase_count greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLt:** `*float64` — People metric only: purchase_count less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**purchaseCountLte:** `*float64` — People metric only: purchase_count less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGt:** `*float64` — People metric only: event_count greater than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountGte:** `*float64` — People metric only: event_count greater than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLt:** `*float64` — People metric only: event_count less than this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**eventCountLte:** `*float64` — People metric only: event_count less than or equal this value. Applies to the current person profile for every time bucket. LTV and AOV are in USD. Not accepted by the Events metric.
    
</dd>
</dl>

<dl>
<dd>

**referringAccountID:** `*string` — Read a referral metric for a business instead of the caller: the referrals its team members made, past members included, for example biz_AbC123. Requires company:basic:read on that business and cannot be combined with user_id. Available on metrics that list referring_account_id.
    
</dd>
</dl>

<dl>
<dd>

**teamLeadID:** `*string` — Read a partner metric for a team lead and everyone under them in today's org chart, for example user_AbC123. Comma-separate up to 20 leads to read their teams together: a team inside another listed team counts once, and in an organization each team's earnings count at its own lead's share. Needs referring_account_id or a global query. As breakdown_by=team_lead_id, figures sit under the highest lead above the partner who earned them, so each group matches that lead's team_lead_id filter and the groups add up to the total. With team_lead_id set, or for a caller who reads only their own team, the groups are the leads under that person, who keeps the rest. Anyone with no lead is in a null group. Available on metrics that list team_lead_id.
    
</dd>
</dl>

<dl>
<dd>

**activity:** `*stats.RetrieveTimeSeriesRequestActivity` — On partner_reps, all counts the period's roster, earning counts those who earned in the period, and not_earning counts the roster minus them. On the other partner metrics, earning keeps the figures of the people partner_reps counts as earning over the whole range and not_earning keeps the figures of everyone else; those need referring_account_id or a global query. Defaults to all. Available on metrics that list activity.
    
</dd>
</dl>

<dl>
<dd>

**earningPartnerID:** `*string` — User ID of one partner, prefixed `user_`. The metric keeps only the figures credited to that partner. On payout metrics, it also keeps the payouts of deals they were added to. Use it with `referring_account_id` on metrics that list both. Available on metrics that list `earning_partner_id`.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleAfter:** `*string` — Start of a range for the first paid sale of a referred business, as an ISO 8601 timestamp, for example `2026-01-01T00:00:00Z`. The metric keeps only the figures of referred businesses whose first paid sale is after this time. A paid sale counts only when its amount is above zero. Available on metrics that list `first_sale_after`.
    
</dd>
</dl>

<dl>
<dd>

**firstSaleBefore:** `*string` — End of a range for the first paid sale of a referred business, as an ISO 8601 timestamp, for example `2026-02-01T00:00:00Z`. The metric keeps only the figures of referred businesses whose first paid sale is before this time. Available on metrics that list `first_sale_before`.
    
</dd>
</dl>

<dl>
<dd>

**incomeSource:** `*string` — Comma-separated list of income sources to keep, for example `sales,ad_spend`. The metric counts only payouts from the listed sources. Available on metrics that list `income_source`.
    
</dd>
</dl>

<dl>
<dd>

**breakdownLimit:** `*int` — With a single breakdown_by, keep this many groups with the highest whole-range values. Every other group folds into one entry named other. A rate or an average ranks its groups by the deals it divides by. The other entry is measured from the underlying rows, so a distinct count or a rate stays exact rather than being added up from groups.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.RetrieveTimeSeriesRequestMode` — Whose figures the metric reads, one of the modes the metric lists. `public` reads the figures of Whop that are shown in public, and takes no account_id. Without it, the metric reads the account or user named.
    
</dd>
</dl>

<dl>
<dd>

**accountIDs:** `*string` — Business ids (biz_...) to scope the series to. The series sums their figures. On a metric that lists account as a breakdown, it replaces account_id and takes at most 50 ids. On such a metric, breakdown_by=account returns an entry for each id. Available on metrics that list account_ids. With a mode other than `owner` and `public`, it is used with account_id. It keeps only these accounts inside the mode. An account that is not inside the mode adds nothing. It cannot be combined with `public`.
    
</dd>
</dl>

<dl>
<dd>

**runnerIDs:** `*string` — Runner user ids (user_...) to scope the series to; the series sums the figures of the campaigns they hold. Available on metrics that list runner_ids.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Stats.TimeSeries.Build(Metric) -> *stats.BuildTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Builds a time series of the metric in the path and any `additional_metrics`. Each period has one row for each interval. With `breakdown_by`, each period has one row for each interval and value of the property. To get one value for each metric over the period, use `GET /stats/{metric}/reports`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.BuildTimeSeriesRequest{
    Metric: "metric",
    Interval: stats.BuildTimeSeriesRequestIntervalHour,
}
client.Stats.TimeSeries.Build(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**metric:** `string` 

Key of the primary metric to read. List the metrics with `GET /stats`.

| Metric | Description |
| --- | --- |
| `ad_spend_usd` | Ad spend in US dollars, as each business is charged it. With mode=global, across Whop. |
| `fees_usd` | Fees in US dollars, by ledger posting date. For an account, fees Whop charges that account. With mode=platforms, total fees Whop charges the platform's businesses. With mode=global, Whop's processor and payment fee costs. Costs without a linked payment remain unattributed and are included in global totals. |
| `gmv_usd` | Gross merchandise value in US dollars, from the ledger. It counts payments into the balance of a business and passthrough GMV, less reversals. With mode=global or mode=public, across Whop. Without a mode, of the account named. |
| `gross_profit_usd` | Whop's gross profit in US dollars, from the ledger. It is Whop's income less its costs, without FX gains and losses. A cost counts when its payment settles, so the last few days are too high until their costs count. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `income_usd` | Whop's own income in US dollars, from the ledger. It is the signed sum of the ledger lines that Whop books as income. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `member_count` | Number of members of the account, without drafted members. By `metadata_key`, the number of the account's newest 50,000 members that have each metadata key, for at most 500 keys. Filtered by `metadata_key`, the number of those newest members that have at least one of the keys. |
| `network_volume_usd` | Network volume in US dollars. With mode=global, across Whop. With mode=platforms and account_id, of the connected accounts of that platform. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. Without a mode, of the account named. |
| `partners_payouts_usd` | What partners are paid on businesses' sales and other income, in US dollars, at the time each payout was created. A payout counts at its projected amount until it settles, then at the amount paid. It counts first tier, second tier, blueprint and deal participant payouts that are awaiting settlement, pending or completed, commission advances included. With mode=global, across Whop. With mode=partners and account_id, the payouts credited to that partner organization, each under the business it was earned on or that business's parent. |
    
</dd>
</dl>

<dl>
<dd>

**additionalMetrics:** `*string` — Comma-separated keys of additional metrics to read alongside `metric`. A request can read at most 10 metrics in total, including `metric`.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.BuildTimeSeriesRequestMode` — Whose figures to read. Each metric must have the mode. Defaults to `owner`, the account or user named.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account to read, prefixed `biz_`. Defaults to the account of your credential.
    
</dd>
</dl>

<dl>
<dd>

**accountIDs:** `*string` — Comma-separated accounts to read together, 1 to 50, each prefixed `biz_`. Use it in place of `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — User to read, prefixed `user_`, for a metric that measures a user. Use it in place of `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**period:** `*string` — Period to read, up to now. Use a number of days such as `30d`, or `mtd`, `qtd` or `ytd`. Defaults to `30d`.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Start of the period, as an ISO 8601 date or timestamp. Use it with `to` in place of `period`.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — End of the period, as an ISO 8601 date or timestamp. The period stops before this time.
    
</dd>
</dl>

<dl>
<dd>

**compareTo:** `*stats.BuildTimeSeriesRequestCompareTo` — Adds a second period. `previous_period` is the period of the same length before. `previous_year` is the same period one year before.
    
</dd>
</dl>

<dl>
<dd>

**breakdownBy:** `*string` 

Property that splits the answer into one row for each value, such as `source`. Each metric must have the property. A property also filters the answer: pass its key with a comma-separated list of values.

| Property | Description |
| --- | --- |
| `account` | Business that the figures came from, prefixed `biz_`. Figures of users, and figures that came from no business, have no account. |
| `account_country` | Country of the account. |
| `business_type` | Business type of the account, such as `education`. |
| `card_brand` | Card brand used for the payment, such as visa or amex. |
| `card_funding` | Card funding type, such as credit, debit or prepaid. |
| `card_segment` | Card segment reported by the provider, such as consumer or commercial. |
| `category` | Category of the ledger line, such as `application_fee`. |
| `customer_country` | Country of the customer who paid. |
| `daily_budget_band` | Band of the daily budget of the ad campaign that spent, in US dollars, such as `100_250` or `no_daily_budget`. |
| `industry_type` | Industry type of the account. Each industry type is in one business type. |
| `member` | Member of the team of a partner organization, prefixed `mber_`. |
| `metadata_key` | Key in the metadata of the records that a metric counts, such as members. |
| `payment_attribution` | Whether a cost is linked to a payment (direct) or has no linked payment (unattributed). |
| `product` | Product that was sold. |
| `product_category` | Category of the product that was sold. |
| `psp` | Processor account associated with the payment or fee. |
| `source` | Kind of money movement, such as `payments`, `withdrawals` or `card_spend`. |
| `status` | Status of the records a metric counts, such as `pending` or `completed`. |
| `tier` | Partner tier of a payout: `first`, `second`, `blueprint` or `deal_participants`. |
    
</dd>
</dl>

<dl>
<dd>

**breakdownLimit:** `*int` — With `breakdown_by`, how many values keep a row of their own: the largest by the metric over the period, from 1 to 500. The rest are summed into one more row, whose property has a `null` `id`. Takes one metric and no `compare_to`.
    
</dd>
</dl>

<dl>
<dd>

**window:** `*string` — Trailing span that each value includes, such as `30d`. Each metric must have the window.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `stats.BuildTimeSeriesRequestInterval` — Length of each row of the series. Each metric must have the interval.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Stats Cohorts
<details><summary><code>client.Stats.Cohorts.Build(Metric) -> *stats.BuildCohortsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Builds cohorts of the metric in the path and any `additional_metrics`. A cohort is the owners whose anchor falls in the same interval. Each point is the value of the cohort at one age. An age is a whole interval since the start of the cohort. List the anchors and intervals of each metric with `GET /stats`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &stats.BuildCohortsRequest{
    Metric: "metric",
    Anchor: "first_network_volume_usd",
    Interval: stats.BuildCohortsRequestIntervalDay,
    Ages: whopsdk.String(
        "0,1,2,3,6",
    ),
}
client.Stats.Cohorts.Build(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**metric:** `string` 

Key of the primary metric to read. List the metrics with `GET /stats`.

| Metric | Description |
| --- | --- |
| `ad_spend_usd` | Ad spend in US dollars, as each business is charged it. With mode=global, across Whop. |
| `fees_usd` | Fees in US dollars, by ledger posting date. For an account, fees Whop charges that account. With mode=platforms, total fees Whop charges the platform's businesses. With mode=global, Whop's processor and payment fee costs. Costs without a linked payment remain unattributed and are included in global totals. |
| `gmv_usd` | Gross merchandise value in US dollars, from the ledger. It counts payments into the balance of a business and passthrough GMV, less reversals. With mode=global or mode=public, across Whop. Without a mode, of the account named. |
| `gross_profit_usd` | Whop's gross profit in US dollars, from the ledger. It is Whop's income less its costs, without FX gains and losses. A cost counts when its payment settles, so the last few days are too high until their costs count. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `income_usd` | Whop's own income in US dollars, from the ledger. It is the signed sum of the ledger lines that Whop books as income. With mode=global, across Whop. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. |
| `member_count` | Number of members of the account, without drafted members. By `metadata_key`, the number of the account's newest 50,000 members that have each metadata key, for at most 500 keys. Filtered by `metadata_key`, the number of those newest members that have at least one of the keys. |
| `network_volume_usd` | Network volume in US dollars. With mode=global, across Whop. With mode=platforms and account_id, of the connected accounts of that platform. With mode=partners and account_id, of the businesses that the team of that partner organization referred. It counts each referred business from the UTC day the organization first referred it, also after the referral expires. Without a mode, of the account named. |
| `partners_payouts_usd` | What partners are paid on businesses' sales and other income, in US dollars, at the time each payout was created. A payout counts at its projected amount until it settles, then at the amount paid. It counts first tier, second tier, blueprint and deal participant payouts that are awaiting settlement, pending or completed, commission advances included. With mode=global, across Whop. With mode=partners and account_id, the payouts credited to that partner organization, each under the business it was earned on or that business's parent. |
    
</dd>
</dl>

<dl>
<dd>

**additionalMetrics:** `*string` — Comma-separated keys of additional metrics to read alongside `metric`. A request can read at most 10 metrics in total, including `metric`.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*stats.BuildCohortsRequestMode` — Whose figures to read. Each metric must have the mode. Defaults to `owner`, the account or user named.
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Account to read, prefixed `biz_`. Defaults to the account of your credential.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — User to read, prefixed `user_`, for a metric that measures a user. Use it in place of `account_id`.
    
</dd>
</dl>

<dl>
<dd>

**period:** `*string` — Period to read, up to now. Use a number of days such as `30d`, or `mtd`, `qtd` or `ytd`. Defaults to `30d`.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Start of the period, as an ISO 8601 date or timestamp. Use it with `to` in place of `period`.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — End of the period, as an ISO 8601 date or timestamp. The period stops before this time.
    
</dd>
</dl>

<dl>
<dd>

**anchor:** `string` — Event that puts an owner in a cohort, such as `first_network_volume_usd`. Each metric must have the anchor in `cohort_anchors`.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `stats.BuildCohortsRequestInterval` — Length of each cohort and of each age. Each metric must have the interval for the anchor.
    
</dd>
</dl>

<dl>
<dd>

**ages:** `*string` — Comma-separated ages to return, 1 to 120 whole numbers that increase, such as `0,1,2,3,6`. Defaults to every age the cohorts have reached.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Trades Candles
<details><summary><code>client.Trades.Candles.List() -> *trades.ListCandlesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns price candles for a tokenized stock, oldest first.

- **Intervals:** `1h`, `2h`, `4h`, `6h` and `12h` candles cover the last 30 days. `1d` and `1w` candles cover the full history.
- **Weeks** start on Monday at 00:00 UTC.

This endpoint is public: no API key is needed, and each IP address can make up to 60 requests a minute.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &trades.ListCandlesRequest{
    Market: "market",
    Interval: trades.ListCandlesRequestIntervalOneH,
    From: whopsdk.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
client.Trades.Candles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**market:** `string` — The tokenized stock's ticker, such as `NVDA`. This is the `id` of a spot market from List Markets.
    
</dd>
</dl>

<dl>
<dd>

**interval:** `trades.ListCandlesRequestInterval` — How much time each candle covers.
    
</dd>
</dl>

<dl>
<dd>

**from:** `time.Time` — Return candles that start at or after this time, as an ISO 8601 timestamp.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*time.Time` — Return candles that start before this time, as an ISO 8601 timestamp. Defaults to now.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Trades Markets
<details><summary><code>client.Trades.Markets.List() -> *trades.ListMarketsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns every market you can trade on Whop.

- **Spot:** listed by symbol: `BTC`, `SOL` and `XAUT` (gold), and tokenized stocks by ticker, such as `AAPL`, with their 24-hour change and logo. Spot markets also carry `volume_24h`, the value traded across exchanges over the last 24 hours.
- **Perpetuals:** such as `BTC`, and stock and commodity perpetuals from Hyperliquid's `xyz` exchange, such as `xyz:TSLA`. Send the `id` as `market` when you create a trade.

The same symbol can appear twice, once as a perpetual and once as spot, so use `id` together with `instrument_type` to tell them apart. Results are sorted by `id`, then `instrument_type`.

This endpoint is public: no API key is needed, and each IP address can make up to 60 requests a minute.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &trades.ListMarketsRequest{}
client.Trades.Markets.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**instrumentType:** `*trades.ListMarketsRequestInstrumentType` — Only return perpetuals or only spot markets.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users OauthGrants
<details><summary><code>client.Users.OauthGrants.List() -> *users.ListOauthGrantsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's own OAuth grants: one per app they have authorized, per account they authorized it for. You cannot read another user's grants. Requires a user session: an API key or an OAuth token is refused, so an app can never enumerate the other apps a user has authorized.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.ListOauthGrantsRequest{}
client.Users.OauthGrants.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**appID:** `*string` — Only return grants for this app, prefixed `app_`. An app the user has never authorized returns an empty list.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*users.ListOauthGrantsRequestOrder` — The field to sort grants by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*users.ListOauthGrantsRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.OauthGrants.Create(request) -> *whopsdk.OauthGrant</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Completes the OAuth authorization step for the authenticated user: records their consent to the scopes an app asked for and mints an authorization code. Returns the grant plus a `redirect_url` carrying the code, which is returned only this once; the app exchanges it at `POST /oauth/token`. Requires a user session, because consent has to come from the account holder: an API key or an OAuth token is refused, so an app can never authorize itself. Send an `Idempotency-Key` so a retry returns the original `redirect_url` and code instead of issuing a second one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.CreateOauthGrantsRequest{
    ClientID: "app_xxxxxxxxxxxxxx",
    RedirectURI: "https://Booking.Shinetime.example:8443/oauth/Callback/",
    RequestedScopes: []string{
        "openid",
    },
}
client.Users.OauthGrants.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountID:** `*string` — Authorize the app for one of the user's accounts rather than for the user alone, prefixed `biz_`. The user must have access to it.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `string` — The app being authorized, prefixed `app_`.
    
</dd>
</dl>

<dl>
<dd>

**codeChallenge:** `*string` — The PKCE code challenge: the base64url-encoded SHA-256 of your code verifier, without padding. Required unless the app is confidential; a confidential app that leaves it out redeems the code with its secret instead of a verifier.
    
</dd>
</dl>

<dl>
<dd>

**codeChallengeMethod:** `*users.CreateOauthGrantsRequestCodeChallengeMethod` — How `code_challenge` was derived. Only `S256` is accepted. Required with `code_challenge`.
    
</dd>
</dl>

<dl>
<dd>

**consentShown:** `*bool` — Whether the consent UI listed these scopes for the user. Sending `false` succeeds only when the user has already granted every scope requested, or when the app is one of Whop's own with the consent skip switched on and asks for `openid` alone.
    
</dd>
</dl>

<dl>
<dd>

**mcpClient:** `*users.CreateOauthGrantsRequestMcpClient` — The downstream MCP client displayed on the consent screen. Requires explicit consent even when the upstream app already has a grant. Bound to the authorization code and returned on token exchange so the MCP server can verify the approved client.
    
</dd>
</dl>

<dl>
<dd>

**nonce:** `*string` — OIDC nonce, echoed into the resulting ID token. Required when `requested_scopes` includes `openid`.
    
</dd>
</dl>

<dl>
<dd>

**redirectURI:** `string` — Where to send the user once they have consented. Must match one of the app's registered redirect URIs exactly — it is compared as a string, not normalized.
    
</dd>
</dl>

<dl>
<dd>

**requestedScopes:** `[]string` — The permissions the app is asking for, for example `member:basic:read`. `GET /api_keys/permissions` names and describes each one. Granting adds to whatever the user already granted this app rather than replacing it.
    
</dd>
</dl>

<dl>
<dd>

**responseType:** `*users.CreateOauthGrantsRequestResponseType` — The OAuth response type. Only `code` is accepted; defaults to `code`.
    
</dd>
</dl>

<dl>
<dd>

**state:** `*string` — Opaque value appended to `redirect_url` unchanged, for the client to correlate the response with its request.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Passkeys
<details><summary><code>client.Users.Passkeys.List() -> *users.ListPasskeysResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's own passkeys, newest first. You cannot read another user's passkeys. Requires a user session: an API key or an OAuth token is refused, because a passkey confirms the account holder before a sensitive action and no app may enumerate one.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.ListPasskeysRequest{}
client.Users.Passkeys.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>

<dl>
<dd>

**last:** `*int` — Number of results to return from the end of the range.
    
</dd>
</dl>

<dl>
<dd>

**before:** `*string` — Return results before this cursor. Use `page_info.start_cursor` from the previous response to fetch the previous page.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*users.ListPasskeysRequestOrder` — The field to sort passkeys by.
    
</dd>
</dl>

<dl>
<dd>

**direction:** `*users.ListPasskeysRequestDirection` — Sort direction.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Passkeys.Create(request) -> *whopsdk.Passkey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Registers a passkey for the authenticated user from the attestation a browser produced for a `registration` challenge. Mint that challenge first with `POST /users/me/passkeys/challenge` and run the ceremony with its `creation_options`; it is single-use and expires 5 minutes after it is issued. Send back the `user_handle` the options carried; a registration without it is refused. Registering replaces the account's passkeys made before Whop issued options, which can only be deleted. Requires a user session that has completed step-up verification.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.CreatePasskeysRequest{
    AttestationObject: "YXR0ZXN0YXRpb24",
    ClientDataJSON: "Y2xpZW50LWRhdGE",
    CredentialID: "bmV3LWNyZWRlbnRpYWw",
    Nickname: "Work laptop",
    UserHandle: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
}
client.Users.Passkeys.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**attestationObject:** `string` — The `attestationObject` from the WebAuthn attestation response, base64url-encoded.
    
</dd>
</dl>

<dl>
<dd>

**clientDataJSON:** `string` — The `clientDataJSON` from the WebAuthn attestation response, base64url-encoded.
    
</dd>
</dl>

<dl>
<dd>

**credentialID:** `string` — The WebAuthn credential ID the authenticator returned, base64url-encoded.
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `string` — A name for this passkey, usually the device it lives on. 255 characters or fewer.
    
</dd>
</dl>

<dl>
<dd>

**transports:** `[]string` — The `getTransports()` result from the registration response. Values Whop does not recognize are dropped.
    
</dd>
</dl>

<dl>
<dd>

**userHandle:** `string` — The `creation_options.user.id` the passkey was created with. Must match the challenge's options.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Passkeys.Challenge(request) -> *whopsdk.PasskeyChallenge</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Mints the challenge and WebAuthn options a browser needs to run a ceremony against the authenticated user's own passkeys. A `registration` challenge enrolls a new passkey; a `deletion` challenge is bound to the one passkey named by `passkey_id` and proves the user still holds it. The options are in wire snake_case: convert the keys to camelCase before passing them to the browser. Challenges are single-use and expire 5 minutes after they are issued, so send a fresh `Idempotency-Key` per ceremony — a replayed key returns the original challenge, which may already have expired. Requires a user session. A `registration` challenge also requires step-up verification, so the user completes it before the browser ceremony.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.ChallengePasskeysRequest{
    ChallengeType: users.ChallengePasskeysRequestChallengeTypeRegistration,
}
client.Users.Passkeys.Challenge(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**challengeType:** `users.ChallengePasskeysRequestChallengeType` — The ceremony this challenge is for.
    
</dd>
</dl>

<dl>
<dd>

**passkeyID:** `*string` — The passkey the ceremony targets, prefixed `wcred_`. Required when `challenge_type` is `deletion`, ignored otherwise.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Passkeys.Delete(ID, request) -> *users.DeletePasskeysResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes one of the authenticated user's own passkeys. The request body carries a WebAuthn assertion from the passkey being deleted, so possession of the credential is proven before it is removed: mint a `deletion` challenge for it first, run the ceremony with that passkey, and send the result here. Deleting the user's last passkey is allowed — their other step-up factors remain. Requires a user session.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.DeletePasskeysRequest{
    ID: "id",
    AuthenticatorData: "YXV0aGVudGljYXRvci1kYXRh",
    ClientDataJSON: "Y2xpZW50LWRhdGE",
    Signature: "c2lnbmF0dXJl",
}
client.Users.Passkeys.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Passkey ID, prefixed `wcred_`.
    
</dd>
</dl>

<dl>
<dd>

**authenticatorData:** `string` — The `authenticatorData` from the WebAuthn assertion, base64url-encoded.
    
</dd>
</dl>

<dl>
<dd>

**clientDataJSON:** `string` — The `clientDataJSON` from the WebAuthn assertion, base64url-encoded.
    
</dd>
</dl>

<dl>
<dd>

**signature:** `string` — The `signature` from the WebAuthn assertion, base64url-encoded.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Preferences
<details><summary><code>client.Users.Preferences.Retrieve() -> *whopsdk.UserPreferences</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the authenticated user's settings document.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Preferences.Retrieve(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Preferences.Update(request) -> *whopsdk.UserPreferences</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the authenticated user's settings document. Replaces the top-level keys it is given and leaves the rest untouched.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.UpdatePreferencesRequest{}
client.Users.Preferences.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bountyWorkerOnboardingDismissed:** `*bool` — Whether the user has dismissed the first-time bounty worker onboarding. Set to `false` to show it again.
    
</dd>
</dl>

<dl>
<dd>

**cardsAutoTopUp:** `*bool` — Whether incoming funds, including pending balance, are automatically moved to the user's personal cards balance. Requires a cards balance and the `payout:account:update` permission.
    
</dd>
</dl>

<dl>
<dd>

**showJoinedWhops:** `*bool` — Whether to show the whops the user joined on their profile.
    
</dd>
</dl>

<dl>
<dd>

**showLevel:** `*bool` — Whether other people can see the user's Whop Level. Set to `false` to hide it.
    
</dd>
</dl>

<dl>
<dd>

**showLocation:** `*bool` — Whether to show the user's location on their profile.
    
</dd>
</dl>

<dl>
<dd>

**showOwnedWhops:** `*bool` — Whether to show the whops the user owns on their profile.
    
</dd>
</dl>

<dl>
<dd>

**showUserRanking:** `*bool` — Whether to show the user's ranking on their profile.
    
</dd>
</dl>

<dl>
<dd>

**termsAccepted:** `*bool` — Records the user's acceptance of Whop's terms and policies. Only `true` is accepted — the server stamps `terms_accepted_at` and acceptance cannot be withdrawn here.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Fees
<details><summary><code>client.Users.Fees.Retrieve(UserID) -> *whopsdk.UserFees</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the fees charged when the user moves money with their personal balance: withdrawals, transfers, bank deposits, and funding cards from pending balance. Each fee has the same shape as in Retrieve Account Fees. You can only retrieve your own fees, and they are read-only.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &users.RetrieveFeesRequest{
    UserID: "user_id",
}
client.Users.Fees.Retrieve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — `me`, or the authenticated user's own `user_` tag or username.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Preferences Notifications
<details><summary><code>client.Users.Preferences.Notifications.Set(request) -> *preferences.SetNotificationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sets the authenticated user's notification preferences, each addressed by `scope` rather than by ID. The batch is applied in one transaction: if any entry is rejected, none are written. Experience levels are applied before topic overrides, because setting a level replaces every topic preference for that experience, so an override sent alongside a level wins. The response reports what each scope now resolves to, in the order the entries were sent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &preferences.SetNotificationsRequest{
    Preferences: []*preferences.SetNotificationsRequestPreferencesItem{
        &preferences.SetNotificationsRequestPreferencesItem{
            Scope: &preferences.SetNotificationsRequestPreferencesItemScope{},
        },
    },
}
client.Users.Preferences.Notifications.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**preferences:** `[]*preferences.SetNotificationsRequestPreferencesItem` — The preferences to set, at most 100 per request.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Preferences Notifications Experiences
<details><summary><code>client.Users.Preferences.Notifications.Experiences.List() -> *notifications.ListExperiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's per-experience notification levels. Experiences the user never set a level for are omitted — their effective level is `all`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &notifications.ListExperiencesRequest{}
client.Users.Preferences.Notifications.Experiences.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Preferences Notifications Topics
<details><summary><code>client.Users.Preferences.Notifications.Topics.List() -> *notifications.ListTopicsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the authenticated user's topic-scoped notification preferences, plus user-agnostic platform defaults. Per-experience levels are listed separately, by `GET /users/me/preferences/notifications/experiences`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &notifications.ListTopicsRequest{}
client.Users.Preferences.Notifications.Topics.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**channel:** `*notifications.ListTopicsRequestChannel` — Only return preferences for this delivery channel (or not narrowed to a channel).
    
</dd>
</dl>

<dl>
<dd>

**accountID:** `*string` — Only return preferences scoped to this account's member notifications (`biz_` tag), or not narrowed to an account.
    
</dd>
</dl>

<dl>
<dd>

**teamAccountID:** `*string` — Only return preferences scoped to this account's team notifications (`biz_` tag), or not narrowed to a team account.
    
</dd>
</dl>

<dl>
<dd>

**experienceID:** `*string` — Only return preferences scoped to this experience (`exp_` tag), or not narrowed to an experience.
    
</dd>
</dl>

<dl>
<dd>

**topicID:** `*string` — Only return preferences scoped to this notification topic (`topic_` tag), or not narrowed to a topic.
    
</dd>
</dl>

<dl>
<dd>

**first:** `*int` — Number of results to return from the start of the range.
    
</dd>
</dl>

<dl>
<dd>

**after:** `*string` — Return results after this cursor. Use `page_info.end_cursor` from the previous response to fetch the next page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

