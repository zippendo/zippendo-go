# GetOrder200ResponseReturnInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OriginalOrder** | [**NullableGetOrder200ResponseReturnInfoOriginalOrder**](GetOrder200ResponseReturnInfoOriginalOrder.md) |  | 
**ApprovalStatus** | **string** | Whether the return waits for the merchant&#39;s approval. | 
**RefundStatus** | **string** | Where the refund for the return stands. | 
**Fee** | Pointer to [**NullableGetOrder200ResponseReturnInfoFee**](GetOrder200ResponseReturnInfoFee.md) |  | [optional] 
**Refund** | Pointer to [**GetOrder200ResponseReturnInfoRefund**](GetOrder200ResponseReturnInfoRefund.md) |  | [optional] 
**SendYourself** | **bool** | The customer sends it themselves, so no return label is created for it. | 
**CustomerTrackingNumber** | **NullableString** | The tracking number the customer added to a return they send themselves. | 
**DecidedAt** | **NullableString** | When it was approved or rejected (ISO 8601). | 
**RejectionReason** | **NullableString** | Why it was rejected: used_or_worn, not_original_condition, missing_parts, outside_return_window, not_returnable or other. A return rejected before these existed may hold free text. | 
**RejectionNote** | **NullableString** | The note sent to the customer with a rejection. | 
**ReceivedAt** | **NullableString** | When it was marked as received (ISO 8601). | 
**Lines** | [**[]GetOrder200ResponseReturnInfoLinesInner**](GetOrder200ResponseReturnInfoLinesInner.md) | Why each line came back, and the condition it arrived in. | 

## Methods

### NewGetOrder200ResponseReturnInfo

`func NewGetOrder200ResponseReturnInfo(originalOrder NullableGetOrder200ResponseReturnInfoOriginalOrder, approvalStatus string, refundStatus string, sendYourself bool, customerTrackingNumber NullableString, decidedAt NullableString, rejectionReason NullableString, rejectionNote NullableString, receivedAt NullableString, lines []GetOrder200ResponseReturnInfoLinesInner, ) *GetOrder200ResponseReturnInfo`

NewGetOrder200ResponseReturnInfo instantiates a new GetOrder200ResponseReturnInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrder200ResponseReturnInfoWithDefaults

`func NewGetOrder200ResponseReturnInfoWithDefaults() *GetOrder200ResponseReturnInfo`

NewGetOrder200ResponseReturnInfoWithDefaults instantiates a new GetOrder200ResponseReturnInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOriginalOrder

`func (o *GetOrder200ResponseReturnInfo) GetOriginalOrder() GetOrder200ResponseReturnInfoOriginalOrder`

GetOriginalOrder returns the OriginalOrder field if non-nil, zero value otherwise.

### GetOriginalOrderOk

`func (o *GetOrder200ResponseReturnInfo) GetOriginalOrderOk() (*GetOrder200ResponseReturnInfoOriginalOrder, bool)`

GetOriginalOrderOk returns a tuple with the OriginalOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalOrder

`func (o *GetOrder200ResponseReturnInfo) SetOriginalOrder(v GetOrder200ResponseReturnInfoOriginalOrder)`

SetOriginalOrder sets OriginalOrder field to given value.


### SetOriginalOrderNil

`func (o *GetOrder200ResponseReturnInfo) SetOriginalOrderNil(b bool)`

 SetOriginalOrderNil sets the value for OriginalOrder to be an explicit nil

### UnsetOriginalOrder
`func (o *GetOrder200ResponseReturnInfo) UnsetOriginalOrder()`

UnsetOriginalOrder ensures that no value is present for OriginalOrder, not even an explicit nil
### GetApprovalStatus

`func (o *GetOrder200ResponseReturnInfo) GetApprovalStatus() string`

GetApprovalStatus returns the ApprovalStatus field if non-nil, zero value otherwise.

### GetApprovalStatusOk

`func (o *GetOrder200ResponseReturnInfo) GetApprovalStatusOk() (*string, bool)`

GetApprovalStatusOk returns a tuple with the ApprovalStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalStatus

`func (o *GetOrder200ResponseReturnInfo) SetApprovalStatus(v string)`

SetApprovalStatus sets ApprovalStatus field to given value.


### GetRefundStatus

`func (o *GetOrder200ResponseReturnInfo) GetRefundStatus() string`

GetRefundStatus returns the RefundStatus field if non-nil, zero value otherwise.

### GetRefundStatusOk

`func (o *GetOrder200ResponseReturnInfo) GetRefundStatusOk() (*string, bool)`

GetRefundStatusOk returns a tuple with the RefundStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundStatus

`func (o *GetOrder200ResponseReturnInfo) SetRefundStatus(v string)`

SetRefundStatus sets RefundStatus field to given value.


### GetFee

`func (o *GetOrder200ResponseReturnInfo) GetFee() GetOrder200ResponseReturnInfoFee`

GetFee returns the Fee field if non-nil, zero value otherwise.

### GetFeeOk

`func (o *GetOrder200ResponseReturnInfo) GetFeeOk() (*GetOrder200ResponseReturnInfoFee, bool)`

GetFeeOk returns a tuple with the Fee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFee

`func (o *GetOrder200ResponseReturnInfo) SetFee(v GetOrder200ResponseReturnInfoFee)`

SetFee sets Fee field to given value.

### HasFee

`func (o *GetOrder200ResponseReturnInfo) HasFee() bool`

HasFee returns a boolean if a field has been set.

### SetFeeNil

`func (o *GetOrder200ResponseReturnInfo) SetFeeNil(b bool)`

 SetFeeNil sets the value for Fee to be an explicit nil

### UnsetFee
`func (o *GetOrder200ResponseReturnInfo) UnsetFee()`

UnsetFee ensures that no value is present for Fee, not even an explicit nil
### GetRefund

`func (o *GetOrder200ResponseReturnInfo) GetRefund() GetOrder200ResponseReturnInfoRefund`

GetRefund returns the Refund field if non-nil, zero value otherwise.

### GetRefundOk

`func (o *GetOrder200ResponseReturnInfo) GetRefundOk() (*GetOrder200ResponseReturnInfoRefund, bool)`

GetRefundOk returns a tuple with the Refund field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefund

`func (o *GetOrder200ResponseReturnInfo) SetRefund(v GetOrder200ResponseReturnInfoRefund)`

SetRefund sets Refund field to given value.

### HasRefund

`func (o *GetOrder200ResponseReturnInfo) HasRefund() bool`

HasRefund returns a boolean if a field has been set.

### GetSendYourself

`func (o *GetOrder200ResponseReturnInfo) GetSendYourself() bool`

GetSendYourself returns the SendYourself field if non-nil, zero value otherwise.

### GetSendYourselfOk

`func (o *GetOrder200ResponseReturnInfo) GetSendYourselfOk() (*bool, bool)`

GetSendYourselfOk returns a tuple with the SendYourself field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendYourself

`func (o *GetOrder200ResponseReturnInfo) SetSendYourself(v bool)`

SetSendYourself sets SendYourself field to given value.


### GetCustomerTrackingNumber

`func (o *GetOrder200ResponseReturnInfo) GetCustomerTrackingNumber() string`

GetCustomerTrackingNumber returns the CustomerTrackingNumber field if non-nil, zero value otherwise.

### GetCustomerTrackingNumberOk

`func (o *GetOrder200ResponseReturnInfo) GetCustomerTrackingNumberOk() (*string, bool)`

GetCustomerTrackingNumberOk returns a tuple with the CustomerTrackingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerTrackingNumber

`func (o *GetOrder200ResponseReturnInfo) SetCustomerTrackingNumber(v string)`

SetCustomerTrackingNumber sets CustomerTrackingNumber field to given value.


### SetCustomerTrackingNumberNil

`func (o *GetOrder200ResponseReturnInfo) SetCustomerTrackingNumberNil(b bool)`

 SetCustomerTrackingNumberNil sets the value for CustomerTrackingNumber to be an explicit nil

### UnsetCustomerTrackingNumber
`func (o *GetOrder200ResponseReturnInfo) UnsetCustomerTrackingNumber()`

UnsetCustomerTrackingNumber ensures that no value is present for CustomerTrackingNumber, not even an explicit nil
### GetDecidedAt

`func (o *GetOrder200ResponseReturnInfo) GetDecidedAt() string`

GetDecidedAt returns the DecidedAt field if non-nil, zero value otherwise.

### GetDecidedAtOk

`func (o *GetOrder200ResponseReturnInfo) GetDecidedAtOk() (*string, bool)`

GetDecidedAtOk returns a tuple with the DecidedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecidedAt

`func (o *GetOrder200ResponseReturnInfo) SetDecidedAt(v string)`

SetDecidedAt sets DecidedAt field to given value.


### SetDecidedAtNil

`func (o *GetOrder200ResponseReturnInfo) SetDecidedAtNil(b bool)`

 SetDecidedAtNil sets the value for DecidedAt to be an explicit nil

### UnsetDecidedAt
`func (o *GetOrder200ResponseReturnInfo) UnsetDecidedAt()`

UnsetDecidedAt ensures that no value is present for DecidedAt, not even an explicit nil
### GetRejectionReason

`func (o *GetOrder200ResponseReturnInfo) GetRejectionReason() string`

GetRejectionReason returns the RejectionReason field if non-nil, zero value otherwise.

### GetRejectionReasonOk

`func (o *GetOrder200ResponseReturnInfo) GetRejectionReasonOk() (*string, bool)`

GetRejectionReasonOk returns a tuple with the RejectionReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectionReason

`func (o *GetOrder200ResponseReturnInfo) SetRejectionReason(v string)`

SetRejectionReason sets RejectionReason field to given value.


### SetRejectionReasonNil

`func (o *GetOrder200ResponseReturnInfo) SetRejectionReasonNil(b bool)`

 SetRejectionReasonNil sets the value for RejectionReason to be an explicit nil

### UnsetRejectionReason
`func (o *GetOrder200ResponseReturnInfo) UnsetRejectionReason()`

UnsetRejectionReason ensures that no value is present for RejectionReason, not even an explicit nil
### GetRejectionNote

`func (o *GetOrder200ResponseReturnInfo) GetRejectionNote() string`

GetRejectionNote returns the RejectionNote field if non-nil, zero value otherwise.

### GetRejectionNoteOk

`func (o *GetOrder200ResponseReturnInfo) GetRejectionNoteOk() (*string, bool)`

GetRejectionNoteOk returns a tuple with the RejectionNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectionNote

`func (o *GetOrder200ResponseReturnInfo) SetRejectionNote(v string)`

SetRejectionNote sets RejectionNote field to given value.


### SetRejectionNoteNil

`func (o *GetOrder200ResponseReturnInfo) SetRejectionNoteNil(b bool)`

 SetRejectionNoteNil sets the value for RejectionNote to be an explicit nil

### UnsetRejectionNote
`func (o *GetOrder200ResponseReturnInfo) UnsetRejectionNote()`

UnsetRejectionNote ensures that no value is present for RejectionNote, not even an explicit nil
### GetReceivedAt

`func (o *GetOrder200ResponseReturnInfo) GetReceivedAt() string`

GetReceivedAt returns the ReceivedAt field if non-nil, zero value otherwise.

### GetReceivedAtOk

`func (o *GetOrder200ResponseReturnInfo) GetReceivedAtOk() (*string, bool)`

GetReceivedAtOk returns a tuple with the ReceivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedAt

`func (o *GetOrder200ResponseReturnInfo) SetReceivedAt(v string)`

SetReceivedAt sets ReceivedAt field to given value.


### SetReceivedAtNil

`func (o *GetOrder200ResponseReturnInfo) SetReceivedAtNil(b bool)`

 SetReceivedAtNil sets the value for ReceivedAt to be an explicit nil

### UnsetReceivedAt
`func (o *GetOrder200ResponseReturnInfo) UnsetReceivedAt()`

UnsetReceivedAt ensures that no value is present for ReceivedAt, not even an explicit nil
### GetLines

`func (o *GetOrder200ResponseReturnInfo) GetLines() []GetOrder200ResponseReturnInfoLinesInner`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *GetOrder200ResponseReturnInfo) GetLinesOk() (*[]GetOrder200ResponseReturnInfoLinesInner, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *GetOrder200ResponseReturnInfo) SetLines(v []GetOrder200ResponseReturnInfoLinesInner)`

SetLines sets Lines field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


