# GetOrder200ResponseReturnOrdersInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrderId** | **string** | The return order&#39;s ID. | 
**OrderNumber** | **string** | The return order&#39;s number. | 
**Stage** | **string** | needs_approval: waits for the merchant&#39;s decision; open: approved or needing no approval, not yet received; received: marked received; rejected: rejected. | 
**SendYourself** | **bool** | The customer sends it themselves. | 
**OriginalOrder** | [**NullableGetOrder200ResponseReturnInfoOriginalOrder**](GetOrder200ResponseReturnInfoOriginalOrder.md) |  | 
**CustomerName** | **NullableString** | Customer name. | 
**CustomerEmail** | **NullableString** | Customer email. | 
**ItemCount** | **int32** | Units coming back. | 
**Reasons** | **[]string** | The reasons given, in the portal&#39;s default language, each once. | 
**TotalAmount** | **NullableFloat32** | What the returned items cost. | 
**Currency** | **NullableString** | Currency of the amount. | 
**ShipmentStatus** | **NullableString** | Status of its first return shipment, or null without one. | 
**CreatedAt** | **string** | When the return was made (ISO 8601). | 
**ReceivedAt** | **NullableString** | When it was marked received (ISO 8601). | 
**Status** | **string** | The return order&#39;s status. | 

## Methods

### NewGetOrder200ResponseReturnOrdersInner

`func NewGetOrder200ResponseReturnOrdersInner(orderId string, orderNumber string, stage string, sendYourself bool, originalOrder NullableGetOrder200ResponseReturnInfoOriginalOrder, customerName NullableString, customerEmail NullableString, itemCount int32, reasons []string, totalAmount NullableFloat32, currency NullableString, shipmentStatus NullableString, createdAt string, receivedAt NullableString, status string, ) *GetOrder200ResponseReturnOrdersInner`

NewGetOrder200ResponseReturnOrdersInner instantiates a new GetOrder200ResponseReturnOrdersInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetOrder200ResponseReturnOrdersInnerWithDefaults

`func NewGetOrder200ResponseReturnOrdersInnerWithDefaults() *GetOrder200ResponseReturnOrdersInner`

NewGetOrder200ResponseReturnOrdersInnerWithDefaults instantiates a new GetOrder200ResponseReturnOrdersInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrderId

`func (o *GetOrder200ResponseReturnOrdersInner) GetOrderId() string`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetOrderIdOk() (*string, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *GetOrder200ResponseReturnOrdersInner) SetOrderId(v string)`

SetOrderId sets OrderId field to given value.


### GetOrderNumber

`func (o *GetOrder200ResponseReturnOrdersInner) GetOrderNumber() string`

GetOrderNumber returns the OrderNumber field if non-nil, zero value otherwise.

### GetOrderNumberOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetOrderNumberOk() (*string, bool)`

GetOrderNumberOk returns a tuple with the OrderNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderNumber

`func (o *GetOrder200ResponseReturnOrdersInner) SetOrderNumber(v string)`

SetOrderNumber sets OrderNumber field to given value.


### GetStage

`func (o *GetOrder200ResponseReturnOrdersInner) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *GetOrder200ResponseReturnOrdersInner) SetStage(v string)`

SetStage sets Stage field to given value.


### GetSendYourself

`func (o *GetOrder200ResponseReturnOrdersInner) GetSendYourself() bool`

GetSendYourself returns the SendYourself field if non-nil, zero value otherwise.

### GetSendYourselfOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetSendYourselfOk() (*bool, bool)`

GetSendYourselfOk returns a tuple with the SendYourself field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendYourself

`func (o *GetOrder200ResponseReturnOrdersInner) SetSendYourself(v bool)`

SetSendYourself sets SendYourself field to given value.


### GetOriginalOrder

`func (o *GetOrder200ResponseReturnOrdersInner) GetOriginalOrder() GetOrder200ResponseReturnInfoOriginalOrder`

GetOriginalOrder returns the OriginalOrder field if non-nil, zero value otherwise.

### GetOriginalOrderOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetOriginalOrderOk() (*GetOrder200ResponseReturnInfoOriginalOrder, bool)`

GetOriginalOrderOk returns a tuple with the OriginalOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalOrder

`func (o *GetOrder200ResponseReturnOrdersInner) SetOriginalOrder(v GetOrder200ResponseReturnInfoOriginalOrder)`

SetOriginalOrder sets OriginalOrder field to given value.


### SetOriginalOrderNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetOriginalOrderNil(b bool)`

 SetOriginalOrderNil sets the value for OriginalOrder to be an explicit nil

### UnsetOriginalOrder
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetOriginalOrder()`

UnsetOriginalOrder ensures that no value is present for OriginalOrder, not even an explicit nil
### GetCustomerName

`func (o *GetOrder200ResponseReturnOrdersInner) GetCustomerName() string`

GetCustomerName returns the CustomerName field if non-nil, zero value otherwise.

### GetCustomerNameOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetCustomerNameOk() (*string, bool)`

GetCustomerNameOk returns a tuple with the CustomerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerName

`func (o *GetOrder200ResponseReturnOrdersInner) SetCustomerName(v string)`

SetCustomerName sets CustomerName field to given value.


### SetCustomerNameNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetCustomerNameNil(b bool)`

 SetCustomerNameNil sets the value for CustomerName to be an explicit nil

### UnsetCustomerName
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetCustomerName()`

UnsetCustomerName ensures that no value is present for CustomerName, not even an explicit nil
### GetCustomerEmail

`func (o *GetOrder200ResponseReturnOrdersInner) GetCustomerEmail() string`

GetCustomerEmail returns the CustomerEmail field if non-nil, zero value otherwise.

### GetCustomerEmailOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetCustomerEmailOk() (*string, bool)`

GetCustomerEmailOk returns a tuple with the CustomerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerEmail

`func (o *GetOrder200ResponseReturnOrdersInner) SetCustomerEmail(v string)`

SetCustomerEmail sets CustomerEmail field to given value.


### SetCustomerEmailNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetCustomerEmailNil(b bool)`

 SetCustomerEmailNil sets the value for CustomerEmail to be an explicit nil

### UnsetCustomerEmail
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetCustomerEmail()`

UnsetCustomerEmail ensures that no value is present for CustomerEmail, not even an explicit nil
### GetItemCount

`func (o *GetOrder200ResponseReturnOrdersInner) GetItemCount() int32`

GetItemCount returns the ItemCount field if non-nil, zero value otherwise.

### GetItemCountOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetItemCountOk() (*int32, bool)`

GetItemCountOk returns a tuple with the ItemCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItemCount

`func (o *GetOrder200ResponseReturnOrdersInner) SetItemCount(v int32)`

SetItemCount sets ItemCount field to given value.


### GetReasons

`func (o *GetOrder200ResponseReturnOrdersInner) GetReasons() []string`

GetReasons returns the Reasons field if non-nil, zero value otherwise.

### GetReasonsOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetReasonsOk() (*[]string, bool)`

GetReasonsOk returns a tuple with the Reasons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasons

`func (o *GetOrder200ResponseReturnOrdersInner) SetReasons(v []string)`

SetReasons sets Reasons field to given value.


### GetTotalAmount

`func (o *GetOrder200ResponseReturnOrdersInner) GetTotalAmount() float32`

GetTotalAmount returns the TotalAmount field if non-nil, zero value otherwise.

### GetTotalAmountOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetTotalAmountOk() (*float32, bool)`

GetTotalAmountOk returns a tuple with the TotalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAmount

`func (o *GetOrder200ResponseReturnOrdersInner) SetTotalAmount(v float32)`

SetTotalAmount sets TotalAmount field to given value.


### SetTotalAmountNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetTotalAmountNil(b bool)`

 SetTotalAmountNil sets the value for TotalAmount to be an explicit nil

### UnsetTotalAmount
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetTotalAmount()`

UnsetTotalAmount ensures that no value is present for TotalAmount, not even an explicit nil
### GetCurrency

`func (o *GetOrder200ResponseReturnOrdersInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetOrder200ResponseReturnOrdersInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetShipmentStatus

`func (o *GetOrder200ResponseReturnOrdersInner) GetShipmentStatus() string`

GetShipmentStatus returns the ShipmentStatus field if non-nil, zero value otherwise.

### GetShipmentStatusOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetShipmentStatusOk() (*string, bool)`

GetShipmentStatusOk returns a tuple with the ShipmentStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShipmentStatus

`func (o *GetOrder200ResponseReturnOrdersInner) SetShipmentStatus(v string)`

SetShipmentStatus sets ShipmentStatus field to given value.


### SetShipmentStatusNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetShipmentStatusNil(b bool)`

 SetShipmentStatusNil sets the value for ShipmentStatus to be an explicit nil

### UnsetShipmentStatus
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetShipmentStatus()`

UnsetShipmentStatus ensures that no value is present for ShipmentStatus, not even an explicit nil
### GetCreatedAt

`func (o *GetOrder200ResponseReturnOrdersInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GetOrder200ResponseReturnOrdersInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetReceivedAt

`func (o *GetOrder200ResponseReturnOrdersInner) GetReceivedAt() string`

GetReceivedAt returns the ReceivedAt field if non-nil, zero value otherwise.

### GetReceivedAtOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetReceivedAtOk() (*string, bool)`

GetReceivedAtOk returns a tuple with the ReceivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedAt

`func (o *GetOrder200ResponseReturnOrdersInner) SetReceivedAt(v string)`

SetReceivedAt sets ReceivedAt field to given value.


### SetReceivedAtNil

`func (o *GetOrder200ResponseReturnOrdersInner) SetReceivedAtNil(b bool)`

 SetReceivedAtNil sets the value for ReceivedAt to be an explicit nil

### UnsetReceivedAt
`func (o *GetOrder200ResponseReturnOrdersInner) UnsetReceivedAt()`

UnsetReceivedAt ensures that no value is present for ReceivedAt, not even an explicit nil
### GetStatus

`func (o *GetOrder200ResponseReturnOrdersInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetOrder200ResponseReturnOrdersInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetOrder200ResponseReturnOrdersInner) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


