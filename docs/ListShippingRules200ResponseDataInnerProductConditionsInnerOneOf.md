# ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Condition type discriminator | 
**Match** | **string** | &#x60;containsAny&#x60;: at least one cart item matches a listed SKU. &#x60;containsAll&#x60;: every listed SKU is in the cart. &#x60;containsNone&#x60;: no cart item matches a listed SKU. &#x60;containsOnly&#x60;: every cart item matches a listed SKU. | 
**Skus** | **[]string** | The SKUs the condition looks for | 
**ShippingPrice** | **float32** | Shipping price when the condition matches | 
**Currency** | **string** | ISO 4217 currency code | 

## Methods

### NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf

`func NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf(type_ string, match string, skus []string, shippingPrice float32, currency string, ) *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf`

NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf instantiates a new ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOfWithDefaults

`func NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOfWithDefaults() *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf`

NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOfWithDefaults instantiates a new ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetSkus

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetSkus() []string`

GetSkus returns the Skus field if non-nil, zero value otherwise.

### GetSkusOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetSkusOk() (*[]string, bool)`

GetSkusOk returns a tuple with the Skus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkus

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) SetSkus(v []string)`

SetSkus sets Skus field to given value.


### GetShippingPrice

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetShippingPrice() float32`

GetShippingPrice returns the ShippingPrice field if non-nil, zero value otherwise.

### GetShippingPriceOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetShippingPriceOk() (*float32, bool)`

GetShippingPriceOk returns a tuple with the ShippingPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShippingPrice

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) SetShippingPrice(v float32)`

SetShippingPrice sets ShippingPrice field to given value.


### GetCurrency

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf) SetCurrency(v string)`

SetCurrency sets Currency field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


