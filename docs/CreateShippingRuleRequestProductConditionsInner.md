# CreateShippingRuleRequestProductConditionsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Condition type discriminator | 
**Match** | **string** | &#x60;allItemsFit&#x60;: every cart item has all three sides and fits within the size, in any orientation. &#x60;anyItemExceeds&#x60;: at least one item&#39;s known sides do not fit. An item without dimensions counts as neither. | 
**Skus** | **[]string** | The SKUs the condition looks for | 
**ShippingPrice** | **float32** | Shipping price when the condition matches | 
**Currency** | **string** | ISO 4217 currency code | 
**LengthCm** | **float32** | Length in cm | 
**WidthCm** | **float32** | Width in cm | 
**HeightCm** | **float32** | Height in cm | 

## Methods

### NewCreateShippingRuleRequestProductConditionsInner

`func NewCreateShippingRuleRequestProductConditionsInner(type_ string, match string, skus []string, shippingPrice float32, currency string, lengthCm float32, widthCm float32, heightCm float32, ) *CreateShippingRuleRequestProductConditionsInner`

NewCreateShippingRuleRequestProductConditionsInner instantiates a new CreateShippingRuleRequestProductConditionsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateShippingRuleRequestProductConditionsInnerWithDefaults

`func NewCreateShippingRuleRequestProductConditionsInnerWithDefaults() *CreateShippingRuleRequestProductConditionsInner`

NewCreateShippingRuleRequestProductConditionsInnerWithDefaults instantiates a new CreateShippingRuleRequestProductConditionsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CreateShippingRuleRequestProductConditionsInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateShippingRuleRequestProductConditionsInner) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *CreateShippingRuleRequestProductConditionsInner) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *CreateShippingRuleRequestProductConditionsInner) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetSkus

`func (o *CreateShippingRuleRequestProductConditionsInner) GetSkus() []string`

GetSkus returns the Skus field if non-nil, zero value otherwise.

### GetSkusOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetSkusOk() (*[]string, bool)`

GetSkusOk returns a tuple with the Skus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkus

`func (o *CreateShippingRuleRequestProductConditionsInner) SetSkus(v []string)`

SetSkus sets Skus field to given value.


### GetShippingPrice

`func (o *CreateShippingRuleRequestProductConditionsInner) GetShippingPrice() float32`

GetShippingPrice returns the ShippingPrice field if non-nil, zero value otherwise.

### GetShippingPriceOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetShippingPriceOk() (*float32, bool)`

GetShippingPriceOk returns a tuple with the ShippingPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShippingPrice

`func (o *CreateShippingRuleRequestProductConditionsInner) SetShippingPrice(v float32)`

SetShippingPrice sets ShippingPrice field to given value.


### GetCurrency

`func (o *CreateShippingRuleRequestProductConditionsInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *CreateShippingRuleRequestProductConditionsInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetLengthCm

`func (o *CreateShippingRuleRequestProductConditionsInner) GetLengthCm() float32`

GetLengthCm returns the LengthCm field if non-nil, zero value otherwise.

### GetLengthCmOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetLengthCmOk() (*float32, bool)`

GetLengthCmOk returns a tuple with the LengthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLengthCm

`func (o *CreateShippingRuleRequestProductConditionsInner) SetLengthCm(v float32)`

SetLengthCm sets LengthCm field to given value.


### GetWidthCm

`func (o *CreateShippingRuleRequestProductConditionsInner) GetWidthCm() float32`

GetWidthCm returns the WidthCm field if non-nil, zero value otherwise.

### GetWidthCmOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetWidthCmOk() (*float32, bool)`

GetWidthCmOk returns a tuple with the WidthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidthCm

`func (o *CreateShippingRuleRequestProductConditionsInner) SetWidthCm(v float32)`

SetWidthCm sets WidthCm field to given value.


### GetHeightCm

`func (o *CreateShippingRuleRequestProductConditionsInner) GetHeightCm() float32`

GetHeightCm returns the HeightCm field if non-nil, zero value otherwise.

### GetHeightCmOk

`func (o *CreateShippingRuleRequestProductConditionsInner) GetHeightCmOk() (*float32, bool)`

GetHeightCmOk returns a tuple with the HeightCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeightCm

`func (o *CreateShippingRuleRequestProductConditionsInner) SetHeightCm(v float32)`

SetHeightCm sets HeightCm field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


