# ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Condition type discriminator | 
**Match** | **string** | &#x60;allItemsFit&#x60;: every cart item has all three sides and fits within the size, in any orientation. &#x60;anyItemExceeds&#x60;: at least one item&#39;s known sides do not fit. An item without dimensions counts as neither. | 
**LengthCm** | **float32** | Length in cm | 
**WidthCm** | **float32** | Width in cm | 
**HeightCm** | **float32** | Height in cm | 
**ShippingPrice** | **float32** | Shipping price when the condition matches | 
**Currency** | **string** | ISO 4217 currency code | 

## Methods

### NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1

`func NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1(type_ string, match string, lengthCm float32, widthCm float32, heightCm float32, shippingPrice float32, currency string, ) *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1`

NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1 instantiates a new ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1WithDefaults

`func NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1WithDefaults() *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1`

NewListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1WithDefaults instantiates a new ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetLengthCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetLengthCm() float32`

GetLengthCm returns the LengthCm field if non-nil, zero value otherwise.

### GetLengthCmOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetLengthCmOk() (*float32, bool)`

GetLengthCmOk returns a tuple with the LengthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLengthCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetLengthCm(v float32)`

SetLengthCm sets LengthCm field to given value.


### GetWidthCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetWidthCm() float32`

GetWidthCm returns the WidthCm field if non-nil, zero value otherwise.

### GetWidthCmOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetWidthCmOk() (*float32, bool)`

GetWidthCmOk returns a tuple with the WidthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidthCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetWidthCm(v float32)`

SetWidthCm sets WidthCm field to given value.


### GetHeightCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetHeightCm() float32`

GetHeightCm returns the HeightCm field if non-nil, zero value otherwise.

### GetHeightCmOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetHeightCmOk() (*float32, bool)`

GetHeightCmOk returns a tuple with the HeightCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeightCm

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetHeightCm(v float32)`

SetHeightCm sets HeightCm field to given value.


### GetShippingPrice

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetShippingPrice() float32`

GetShippingPrice returns the ShippingPrice field if non-nil, zero value otherwise.

### GetShippingPriceOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetShippingPriceOk() (*float32, bool)`

GetShippingPriceOk returns a tuple with the ShippingPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShippingPrice

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetShippingPrice(v float32)`

SetShippingPrice sets ShippingPrice field to given value.


### GetCurrency

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ListShippingRules200ResponseDataInnerProductConditionsInnerOneOf1) SetCurrency(v string)`

SetCurrency sets Currency field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


