# GetOrder200ResponseReturnInfoFee

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | **float32** | Return fee taken off the refund. | 
**Currency** | **NullableString** | Currency of the fee. | 

## Methods

### NewGetOrder200ResponseReturnInfoFee

`func NewGetOrder200ResponseReturnInfoFee(amount float32, currency NullableString, ) *GetOrder200ResponseReturnInfoFee`

NewGetOrder200ResponseReturnInfoFee instantiates a new GetOrder200ResponseReturnInfoFee object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrder200ResponseReturnInfoFeeWithDefaults

`func NewGetOrder200ResponseReturnInfoFeeWithDefaults() *GetOrder200ResponseReturnInfoFee`

NewGetOrder200ResponseReturnInfoFeeWithDefaults instantiates a new GetOrder200ResponseReturnInfoFee object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *GetOrder200ResponseReturnInfoFee) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *GetOrder200ResponseReturnInfoFee) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *GetOrder200ResponseReturnInfoFee) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetCurrency

`func (o *GetOrder200ResponseReturnInfoFee) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetOrder200ResponseReturnInfoFee) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetOrder200ResponseReturnInfoFee) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetOrder200ResponseReturnInfoFee) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetOrder200ResponseReturnInfoFee) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


