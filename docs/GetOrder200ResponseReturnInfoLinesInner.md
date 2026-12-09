# GetOrder200ResponseReturnInfoLinesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrderLineId** | **string** | Line on the return order. | 
**ReturnOfOrderLineId** | **NullableString** | The sale&#39;s line it returns. | 
**ReasonId** | **NullableString** | Return reason. | 
**Comment** | **NullableString** | What the customer wrote. | 
**Condition** | **NullableString** | Condition the returned item arrived in. | 
**PhotoIds** | Pointer to **[]string** | IDs of the photos the customer attached to this line, oldest first. | [optional] 

## Methods

### NewGetOrder200ResponseReturnInfoLinesInner

`func NewGetOrder200ResponseReturnInfoLinesInner(orderLineId string, returnOfOrderLineId NullableString, reasonId NullableString, comment NullableString, condition NullableString, ) *GetOrder200ResponseReturnInfoLinesInner`

NewGetOrder200ResponseReturnInfoLinesInner instantiates a new GetOrder200ResponseReturnInfoLinesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrder200ResponseReturnInfoLinesInnerWithDefaults

`func NewGetOrder200ResponseReturnInfoLinesInnerWithDefaults() *GetOrder200ResponseReturnInfoLinesInner`

NewGetOrder200ResponseReturnInfoLinesInnerWithDefaults instantiates a new GetOrder200ResponseReturnInfoLinesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrderLineId

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetOrderLineId() string`

GetOrderLineId returns the OrderLineId field if non-nil, zero value otherwise.

### GetOrderLineIdOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetOrderLineIdOk() (*string, bool)`

GetOrderLineIdOk returns a tuple with the OrderLineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderLineId

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetOrderLineId(v string)`

SetOrderLineId sets OrderLineId field to given value.


### GetReturnOfOrderLineId

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetReturnOfOrderLineId() string`

GetReturnOfOrderLineId returns the ReturnOfOrderLineId field if non-nil, zero value otherwise.

### GetReturnOfOrderLineIdOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetReturnOfOrderLineIdOk() (*string, bool)`

GetReturnOfOrderLineIdOk returns a tuple with the ReturnOfOrderLineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturnOfOrderLineId

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetReturnOfOrderLineId(v string)`

SetReturnOfOrderLineId sets ReturnOfOrderLineId field to given value.


### SetReturnOfOrderLineIdNil

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetReturnOfOrderLineIdNil(b bool)`

 SetReturnOfOrderLineIdNil sets the value for ReturnOfOrderLineId to be an explicit nil

### UnsetReturnOfOrderLineId
`func (o *GetOrder200ResponseReturnInfoLinesInner) UnsetReturnOfOrderLineId()`

UnsetReturnOfOrderLineId ensures that no value is present for ReturnOfOrderLineId, not even an explicit nil
### GetReasonId

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetReasonId() string`

GetReasonId returns the ReasonId field if non-nil, zero value otherwise.

### GetReasonIdOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetReasonIdOk() (*string, bool)`

GetReasonIdOk returns a tuple with the ReasonId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonId

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetReasonId(v string)`

SetReasonId sets ReasonId field to given value.


### SetReasonIdNil

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetReasonIdNil(b bool)`

 SetReasonIdNil sets the value for ReasonId to be an explicit nil

### UnsetReasonId
`func (o *GetOrder200ResponseReturnInfoLinesInner) UnsetReasonId()`

UnsetReasonId ensures that no value is present for ReasonId, not even an explicit nil
### GetComment

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetComment() string`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetCommentOk() (*string, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetComment(v string)`

SetComment sets Comment field to given value.


### SetCommentNil

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetCommentNil(b bool)`

 SetCommentNil sets the value for Comment to be an explicit nil

### UnsetComment
`func (o *GetOrder200ResponseReturnInfoLinesInner) UnsetComment()`

UnsetComment ensures that no value is present for Comment, not even an explicit nil
### GetCondition

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetCondition() string`

GetCondition returns the Condition field if non-nil, zero value otherwise.

### GetConditionOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetConditionOk() (*string, bool)`

GetConditionOk returns a tuple with the Condition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondition

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetCondition(v string)`

SetCondition sets Condition field to given value.


### SetConditionNil

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetConditionNil(b bool)`

 SetConditionNil sets the value for Condition to be an explicit nil

### UnsetCondition
`func (o *GetOrder200ResponseReturnInfoLinesInner) UnsetCondition()`

UnsetCondition ensures that no value is present for Condition, not even an explicit nil
### GetPhotoIds

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetPhotoIds() []string`

GetPhotoIds returns the PhotoIds field if non-nil, zero value otherwise.

### GetPhotoIdsOk

`func (o *GetOrder200ResponseReturnInfoLinesInner) GetPhotoIdsOk() (*[]string, bool)`

GetPhotoIdsOk returns a tuple with the PhotoIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhotoIds

`func (o *GetOrder200ResponseReturnInfoLinesInner) SetPhotoIds(v []string)`

SetPhotoIds sets PhotoIds field to given value.

### HasPhotoIds

`func (o *GetOrder200ResponseReturnInfoLinesInner) HasPhotoIds() bool`

HasPhotoIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


