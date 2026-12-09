# GetOrder200ResponseReturnInfoRefund

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | **NullableFloat32** | Amount refunded. | 
**Currency** | **NullableString** | Currency of the refund. | 
**ExternalId** | **NullableString** | The shop&#39;s refund id; null when recorded only. | 
**RefundedAt** | **NullableString** | When it was refunded (ISO 8601). | 
**Error** | **NullableString** | Why the last refund attempt failed, as a code. | 

## Methods

### NewGetOrder200ResponseReturnInfoRefund

`func NewGetOrder200ResponseReturnInfoRefund(amount NullableFloat32, currency NullableString, externalId NullableString, refundedAt NullableString, error_ NullableString, ) *GetOrder200ResponseReturnInfoRefund`

NewGetOrder200ResponseReturnInfoRefund instantiates a new GetOrder200ResponseReturnInfoRefund object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrder200ResponseReturnInfoRefundWithDefaults

`func NewGetOrder200ResponseReturnInfoRefundWithDefaults() *GetOrder200ResponseReturnInfoRefund`

NewGetOrder200ResponseReturnInfoRefundWithDefaults instantiates a new GetOrder200ResponseReturnInfoRefund object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *GetOrder200ResponseReturnInfoRefund) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *GetOrder200ResponseReturnInfoRefund) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *GetOrder200ResponseReturnInfoRefund) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### SetAmountNil

`func (o *GetOrder200ResponseReturnInfoRefund) SetAmountNil(b bool)`

 SetAmountNil sets the value for Amount to be an explicit nil

### UnsetAmount
`func (o *GetOrder200ResponseReturnInfoRefund) UnsetAmount()`

UnsetAmount ensures that no value is present for Amount, not even an explicit nil
### GetCurrency

`func (o *GetOrder200ResponseReturnInfoRefund) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetOrder200ResponseReturnInfoRefund) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetOrder200ResponseReturnInfoRefund) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetOrder200ResponseReturnInfoRefund) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetOrder200ResponseReturnInfoRefund) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetExternalId

`func (o *GetOrder200ResponseReturnInfoRefund) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *GetOrder200ResponseReturnInfoRefund) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *GetOrder200ResponseReturnInfoRefund) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.


### SetExternalIdNil

`func (o *GetOrder200ResponseReturnInfoRefund) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *GetOrder200ResponseReturnInfoRefund) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetRefundedAt

`func (o *GetOrder200ResponseReturnInfoRefund) GetRefundedAt() string`

GetRefundedAt returns the RefundedAt field if non-nil, zero value otherwise.

### GetRefundedAtOk

`func (o *GetOrder200ResponseReturnInfoRefund) GetRefundedAtOk() (*string, bool)`

GetRefundedAtOk returns a tuple with the RefundedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundedAt

`func (o *GetOrder200ResponseReturnInfoRefund) SetRefundedAt(v string)`

SetRefundedAt sets RefundedAt field to given value.


### SetRefundedAtNil

`func (o *GetOrder200ResponseReturnInfoRefund) SetRefundedAtNil(b bool)`

 SetRefundedAtNil sets the value for RefundedAt to be an explicit nil

### UnsetRefundedAt
`func (o *GetOrder200ResponseReturnInfoRefund) UnsetRefundedAt()`

UnsetRefundedAt ensures that no value is present for RefundedAt, not even an explicit nil
### GetError

`func (o *GetOrder200ResponseReturnInfoRefund) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *GetOrder200ResponseReturnInfoRefund) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *GetOrder200ResponseReturnInfoRefund) SetError(v string)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *GetOrder200ResponseReturnInfoRefund) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *GetOrder200ResponseReturnInfoRefund) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


