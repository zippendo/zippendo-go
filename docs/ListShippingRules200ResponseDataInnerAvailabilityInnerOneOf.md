# ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Availability condition type | 
**Match** | **string** | &#x60;containsAny&#x60;: at least one cart item matches a listed SKU. &#x60;containsAll&#x60;: every listed SKU is in the cart. &#x60;containsNone&#x60;: no cart item matches a listed SKU. &#x60;containsOnly&#x60;: every cart item matches a listed SKU. | 
**Skus** | **[]string** | The SKUs the condition looks for | 

## Methods

### NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOf

`func NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOf(type_ string, match string, skus []string, ) *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf`

NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOf instantiates a new ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOfWithDefaults

`func NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOfWithDefaults() *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf`

NewListShippingRules200ResponseDataInnerAvailabilityInnerOneOfWithDefaults instantiates a new ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) SetType(v string)`

SetType sets Type field to given value.


### GetMatch

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetMatch() string`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetMatchOk() (*string, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) SetMatch(v string)`

SetMatch sets Match field to given value.


### GetSkus

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetSkus() []string`

GetSkus returns the Skus field if non-nil, zero value otherwise.

### GetSkusOk

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) GetSkusOk() (*[]string, bool)`

GetSkusOk returns a tuple with the Skus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkus

`func (o *ListShippingRules200ResponseDataInnerAvailabilityInnerOneOf) SetSkus(v []string)`

SetSkus sets Skus field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


