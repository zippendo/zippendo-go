# CreateShippingRuleRequestProductConditionsInnerOneOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Condition type discriminator | 
**Match** | **string** | &#x60;containsAny&#x60;: at least one cart item matches a listed SKU. &#x60;containsAll&#x60;: every listed SKU is in the cart. &#x60;containsNone&#x60;: no cart item matches a listed SKU. &#x60;containsOnly&#x60;: every cart item matches a listed SKU. | 
**Skus** | **[]string** | The SKUs the condition looks for | 
**ShippingPrice** | **float32** | Shipping price when the condition matches | 
**Currency** | **string** | ISO 4217 currency code | 

## Methods

### NewCreateShippingRuleRequestProductConditionsInnerOneOf

`func NewCreateShippingRuleRequestProductConditionsInnerOneOf(type_ string, match string, skus []string, shippingPrice float32, currency string, ) *CreateShippingRuleRequestProductConditionsInnerOneOf`

NewCreateShippingRuleRequestProductConditionsInnerOneOf instantiates a new CreateShippingRuleRequestProductConditionsInnerOneOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateShippingRuleRequestProductConditionsInnerOneOfWithDefaults

`func NewCreateShippingRuleRequestProductConditionsInnerOneOfWithDefaults() *CreateShippingRuleRequestProductConditionsInnerOneOf`

NewCreateShippingRuleRequestProductConditionsInnerOneOfWithDefaults instantiates a new CreateShippingRuleRequestProductConditionsInnerOneOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetSkus

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetSkus() []string`

GetSkus returns the Skus field if non-nil, zero value otherwise.

### GetSkusOk

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetSkusOk() (*[]string, bool)`

GetSkusOk returns a tuple with the Skus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkus

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) SetSkus(v []string)`

SetSkus sets Skus field to given value.


### GetShippingPrice

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetShippingPrice() float32`

GetShippingPrice returns the ShippingPrice field if non-nil, zero value otherwise.

### GetShippingPriceOk

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetShippingPriceOk() (*float32, bool)`

GetShippingPriceOk returns a tuple with the ShippingPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShippingPrice

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) SetShippingPrice(v float32)`

SetShippingPrice sets ShippingPrice field to given value.


### GetCurrency

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *CreateShippingRuleRequestProductConditionsInnerOneOf) SetCurrency(v string)`

SetCurrency sets Currency field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


