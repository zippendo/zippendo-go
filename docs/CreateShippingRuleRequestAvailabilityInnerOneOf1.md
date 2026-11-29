# CreateShippingRuleRequestAvailabilityInnerOneOf1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Availability condition type | 
**Match** | **string** | &#x60;allItemsFit&#x60;: every cart item fits within the size, in any orientation. &#x60;anyItemExceeds&#x60;: at least one item does not. Items without dimensions count as fitting. | 
**LengthCm** | **float32** | Length in cm | 
**WidthCm** | **float32** | Width in cm | 
**HeightCm** | **float32** | Height in cm | 

## Methods

### NewCreateShippingRuleRequestAvailabilityInnerOneOf1

`func NewCreateShippingRuleRequestAvailabilityInnerOneOf1(type_ string, match string, lengthCm float32, widthCm float32, heightCm float32, ) *CreateShippingRuleRequestAvailabilityInnerOneOf1`

NewCreateShippingRuleRequestAvailabilityInnerOneOf1 instantiates a new CreateShippingRuleRequestAvailabilityInnerOneOf1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateShippingRuleRequestAvailabilityInnerOneOf1WithDefaults

`func NewCreateShippingRuleRequestAvailabilityInnerOneOf1WithDefaults() *CreateShippingRuleRequestAvailabilityInnerOneOf1`

NewCreateShippingRuleRequestAvailabilityInnerOneOf1WithDefaults instantiates a new CreateShippingRuleRequestAvailabilityInnerOneOf1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetLengthCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetLengthCm() float32`

GetLengthCm returns the LengthCm field if non-nil, zero value otherwise.

### GetLengthCmOk

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetLengthCmOk() (*float32, bool)`

GetLengthCmOk returns a tuple with the LengthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLengthCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) SetLengthCm(v float32)`

SetLengthCm sets LengthCm field to given value.


### GetWidthCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetWidthCm() float32`

GetWidthCm returns the WidthCm field if non-nil, zero value otherwise.

### GetWidthCmOk

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetWidthCmOk() (*float32, bool)`

GetWidthCmOk returns a tuple with the WidthCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidthCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) SetWidthCm(v float32)`

SetWidthCm sets WidthCm field to given value.


### GetHeightCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetHeightCm() float32`

GetHeightCm returns the HeightCm field if non-nil, zero value otherwise.

### GetHeightCmOk

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) GetHeightCmOk() (*float32, bool)`

GetHeightCmOk returns a tuple with the HeightCm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeightCm

`func (o *CreateShippingRuleRequestAvailabilityInnerOneOf1) SetHeightCm(v float32)`

SetHeightCm sets HeightCm field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


