# UpdateShippingRuleRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Shipping rule name | [optional] 
**InternalName** | Pointer to **NullableString** | Your own label for the rule in lists and pickers; blank clears it. Checkout shows &#x60;name&#x60;, never this. | [optional] 
**Description** | Pointer to **string** | Optional description | [optional] 
**Translations** | Pointer to [**map[string]CreateShippingRuleRequestTranslationsValue**](CreateShippingRuleRequestTranslationsValue.md) | Checkout name and description per language; a blank field falls back to the rule&#39;s own text | [optional] 
**Direction** | Pointer to **string** | Whether this rule is for outbound or inbound (return) shipments | [optional] 
**CarrierId** | Pointer to **string** | Carrier ID | [optional] 
**ProductId** | Pointer to **string** | Product ID from carrier | [optional] 
**Services** | Pointer to **[]string** | List of selected services | [optional] 
**AdditionalParameters** | Pointer to [**map[string]CreateShippingRuleRequestAdditionalParametersValue**](CreateShippingRuleRequestAdditionalParametersValue.md) | Carrier-specific extra parameters, keyed by the carrier parameter &#x60;key&#x60; from the product&#39;s &#x60;additionalParameters[].key&#x60;. Omit to leave the rule&#39;s parameters unchanged. | [optional] 
**AddressId** | Pointer to **string** | Sender address ID | [optional] 
**ReceivingCountries** | Pointer to **[]string** | List of supported country codes | [optional] 
**EmailNotification** | Pointer to **bool** | Send an email notification to the receiver | [optional] 
**PhoneNotification** | Pointer to **bool** | Send an SMS notification to the receiver | [optional] 
**MinWeight** | Pointer to **NullableFloat32** | Minimum required weight in kg | [optional] 
**MaxWeight** | Pointer to **NullableFloat32** | Maximum allowed weight in kg | [optional] 
**MinOrderValue** | Pointer to **NullableFloat32** | Minimum required order value in currency units | [optional] 
**MaxOrderValue** | Pointer to **NullableFloat32** | Maximum allowed order value in currency units | [optional] 
**Conditions** | Pointer to [**[]CreateShippingRuleRequestConditionsInner**](CreateShippingRuleRequestConditionsInner.md) | Price tiers; when no &#x60;productConditions&#x60; entry matches, the cheapest tier the cart meets prices the rate | [optional] 
**Availability** | Pointer to [**[]CreateShippingRuleRequestAvailabilityInner**](CreateShippingRuleRequestAvailabilityInner.md) | Conditions the cart must all meet for the rate to be offered, in addition to the weight and order value limits. | [optional] 
**ProductConditions** | Pointer to [**[]CreateShippingRuleRequestProductConditionsInner**](CreateShippingRuleRequestProductConditionsInner.md) | Price tiers on the products in the cart: SKUs and item sizes. The first one the cart matches prices the rate, ahead of the &#x60;conditions&#x60; tiers; the rate is offered when a tier in either list matches. | [optional] 
**GenerateProformaInvoice** | Pointer to **bool** | Generate proforma invoice for shipments | [optional] 
**GenerateCommercialInvoice** | Pointer to **bool** | Generate commercial invoice for international shipments | [optional] 
**GeneratePackingList** | Pointer to **bool** | Generate a packing slip with parcel and item details | [optional] 
**AutoPrintLabels** | Pointer to **bool** | Automatically print labels when shipment is sent | [optional] 
**AutoPrintDocuments** | Pointer to **bool** | Automatically print documents when shipment is sent | [optional] 
**AutoPrintTrigger** | Pointer to **string** | When automatic printing starts: &#x60;ON_BOOKING&#x60; prints as soon as the shipment is sent, &#x60;ON_SCAN&#x60; waits until the packing slip is scanned. | [optional] 
**LabelPrinterId** | Pointer to **NullableString** | ID of the label printer | [optional] 
**DocumentPrinterId** | Pointer to **NullableString** | ID of the document printer | [optional] 
**ReturnShippingRuleId** | Pointer to **NullableString** | ID of the return shipping rule | [optional] 
**AutoCreateReturnShipment** | Pointer to **bool** | Automatically create and send a return shipment on dispatch | [optional] 
**BrandId** | Pointer to **NullableString** | Brand this record is assigned to; null (or omitted outside a brand session) keeps it organization-wide | [optional] 

## Methods

### NewUpdateShippingRuleRequest

`func NewUpdateShippingRuleRequest() *UpdateShippingRuleRequest`

NewUpdateShippingRuleRequest instantiates a new UpdateShippingRuleRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateShippingRuleRequestWithDefaults

`func NewUpdateShippingRuleRequestWithDefaults() *UpdateShippingRuleRequest`

NewUpdateShippingRuleRequestWithDefaults instantiates a new UpdateShippingRuleRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UpdateShippingRuleRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateShippingRuleRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateShippingRuleRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateShippingRuleRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetInternalName

`func (o *UpdateShippingRuleRequest) GetInternalName() string`

GetInternalName returns the InternalName field if non-nil, zero value otherwise.

### GetInternalNameOk

`func (o *UpdateShippingRuleRequest) GetInternalNameOk() (*string, bool)`

GetInternalNameOk returns a tuple with the InternalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternalName

`func (o *UpdateShippingRuleRequest) SetInternalName(v string)`

SetInternalName sets InternalName field to given value.

### HasInternalName

`func (o *UpdateShippingRuleRequest) HasInternalName() bool`

HasInternalName returns a boolean if a field has been set.

### SetInternalNameNil

`func (o *UpdateShippingRuleRequest) SetInternalNameNil(b bool)`

 SetInternalNameNil sets the value for InternalName to be an explicit nil

### UnsetInternalName
`func (o *UpdateShippingRuleRequest) UnsetInternalName()`

UnsetInternalName ensures that no value is present for InternalName, not even an explicit nil
### GetDescription

`func (o *UpdateShippingRuleRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateShippingRuleRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateShippingRuleRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateShippingRuleRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetTranslations

`func (o *UpdateShippingRuleRequest) GetTranslations() map[string]CreateShippingRuleRequestTranslationsValue`

GetTranslations returns the Translations field if non-nil, zero value otherwise.

### GetTranslationsOk

`func (o *UpdateShippingRuleRequest) GetTranslationsOk() (*map[string]CreateShippingRuleRequestTranslationsValue, bool)`

GetTranslationsOk returns a tuple with the Translations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslations

`func (o *UpdateShippingRuleRequest) SetTranslations(v map[string]CreateShippingRuleRequestTranslationsValue)`

SetTranslations sets Translations field to given value.

### HasTranslations

`func (o *UpdateShippingRuleRequest) HasTranslations() bool`

HasTranslations returns a boolean if a field has been set.

### GetDirection

`func (o *UpdateShippingRuleRequest) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *UpdateShippingRuleRequest) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *UpdateShippingRuleRequest) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *UpdateShippingRuleRequest) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetCarrierId

`func (o *UpdateShippingRuleRequest) GetCarrierId() string`

GetCarrierId returns the CarrierId field if non-nil, zero value otherwise.

### GetCarrierIdOk

`func (o *UpdateShippingRuleRequest) GetCarrierIdOk() (*string, bool)`

GetCarrierIdOk returns a tuple with the CarrierId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCarrierId

`func (o *UpdateShippingRuleRequest) SetCarrierId(v string)`

SetCarrierId sets CarrierId field to given value.

### HasCarrierId

`func (o *UpdateShippingRuleRequest) HasCarrierId() bool`

HasCarrierId returns a boolean if a field has been set.

### GetProductId

`func (o *UpdateShippingRuleRequest) GetProductId() string`

GetProductId returns the ProductId field if non-nil, zero value otherwise.

### GetProductIdOk

`func (o *UpdateShippingRuleRequest) GetProductIdOk() (*string, bool)`

GetProductIdOk returns a tuple with the ProductId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductId

`func (o *UpdateShippingRuleRequest) SetProductId(v string)`

SetProductId sets ProductId field to given value.

### HasProductId

`func (o *UpdateShippingRuleRequest) HasProductId() bool`

HasProductId returns a boolean if a field has been set.

### GetServices

`func (o *UpdateShippingRuleRequest) GetServices() []string`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *UpdateShippingRuleRequest) GetServicesOk() (*[]string, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *UpdateShippingRuleRequest) SetServices(v []string)`

SetServices sets Services field to given value.

### HasServices

`func (o *UpdateShippingRuleRequest) HasServices() bool`

HasServices returns a boolean if a field has been set.

### GetAdditionalParameters

`func (o *UpdateShippingRuleRequest) GetAdditionalParameters() map[string]CreateShippingRuleRequestAdditionalParametersValue`

GetAdditionalParameters returns the AdditionalParameters field if non-nil, zero value otherwise.

### GetAdditionalParametersOk

`func (o *UpdateShippingRuleRequest) GetAdditionalParametersOk() (*map[string]CreateShippingRuleRequestAdditionalParametersValue, bool)`

GetAdditionalParametersOk returns a tuple with the AdditionalParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalParameters

`func (o *UpdateShippingRuleRequest) SetAdditionalParameters(v map[string]CreateShippingRuleRequestAdditionalParametersValue)`

SetAdditionalParameters sets AdditionalParameters field to given value.

### HasAdditionalParameters

`func (o *UpdateShippingRuleRequest) HasAdditionalParameters() bool`

HasAdditionalParameters returns a boolean if a field has been set.

### GetAddressId

`func (o *UpdateShippingRuleRequest) GetAddressId() string`

GetAddressId returns the AddressId field if non-nil, zero value otherwise.

### GetAddressIdOk

`func (o *UpdateShippingRuleRequest) GetAddressIdOk() (*string, bool)`

GetAddressIdOk returns a tuple with the AddressId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressId

`func (o *UpdateShippingRuleRequest) SetAddressId(v string)`

SetAddressId sets AddressId field to given value.

### HasAddressId

`func (o *UpdateShippingRuleRequest) HasAddressId() bool`

HasAddressId returns a boolean if a field has been set.

### GetReceivingCountries

`func (o *UpdateShippingRuleRequest) GetReceivingCountries() []string`

GetReceivingCountries returns the ReceivingCountries field if non-nil, zero value otherwise.

### GetReceivingCountriesOk

`func (o *UpdateShippingRuleRequest) GetReceivingCountriesOk() (*[]string, bool)`

GetReceivingCountriesOk returns a tuple with the ReceivingCountries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivingCountries

`func (o *UpdateShippingRuleRequest) SetReceivingCountries(v []string)`

SetReceivingCountries sets ReceivingCountries field to given value.

### HasReceivingCountries

`func (o *UpdateShippingRuleRequest) HasReceivingCountries() bool`

HasReceivingCountries returns a boolean if a field has been set.

### GetEmailNotification

`func (o *UpdateShippingRuleRequest) GetEmailNotification() bool`

GetEmailNotification returns the EmailNotification field if non-nil, zero value otherwise.

### GetEmailNotificationOk

`func (o *UpdateShippingRuleRequest) GetEmailNotificationOk() (*bool, bool)`

GetEmailNotificationOk returns a tuple with the EmailNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailNotification

`func (o *UpdateShippingRuleRequest) SetEmailNotification(v bool)`

SetEmailNotification sets EmailNotification field to given value.

### HasEmailNotification

`func (o *UpdateShippingRuleRequest) HasEmailNotification() bool`

HasEmailNotification returns a boolean if a field has been set.

### GetPhoneNotification

`func (o *UpdateShippingRuleRequest) GetPhoneNotification() bool`

GetPhoneNotification returns the PhoneNotification field if non-nil, zero value otherwise.

### GetPhoneNotificationOk

`func (o *UpdateShippingRuleRequest) GetPhoneNotificationOk() (*bool, bool)`

GetPhoneNotificationOk returns a tuple with the PhoneNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNotification

`func (o *UpdateShippingRuleRequest) SetPhoneNotification(v bool)`

SetPhoneNotification sets PhoneNotification field to given value.

### HasPhoneNotification

`func (o *UpdateShippingRuleRequest) HasPhoneNotification() bool`

HasPhoneNotification returns a boolean if a field has been set.

### GetMinWeight

`func (o *UpdateShippingRuleRequest) GetMinWeight() float32`

GetMinWeight returns the MinWeight field if non-nil, zero value otherwise.

### GetMinWeightOk

`func (o *UpdateShippingRuleRequest) GetMinWeightOk() (*float32, bool)`

GetMinWeightOk returns a tuple with the MinWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinWeight

`func (o *UpdateShippingRuleRequest) SetMinWeight(v float32)`

SetMinWeight sets MinWeight field to given value.

### HasMinWeight

`func (o *UpdateShippingRuleRequest) HasMinWeight() bool`

HasMinWeight returns a boolean if a field has been set.

### SetMinWeightNil

`func (o *UpdateShippingRuleRequest) SetMinWeightNil(b bool)`

 SetMinWeightNil sets the value for MinWeight to be an explicit nil

### UnsetMinWeight
`func (o *UpdateShippingRuleRequest) UnsetMinWeight()`

UnsetMinWeight ensures that no value is present for MinWeight, not even an explicit nil
### GetMaxWeight

`func (o *UpdateShippingRuleRequest) GetMaxWeight() float32`

GetMaxWeight returns the MaxWeight field if non-nil, zero value otherwise.

### GetMaxWeightOk

`func (o *UpdateShippingRuleRequest) GetMaxWeightOk() (*float32, bool)`

GetMaxWeightOk returns a tuple with the MaxWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxWeight

`func (o *UpdateShippingRuleRequest) SetMaxWeight(v float32)`

SetMaxWeight sets MaxWeight field to given value.

### HasMaxWeight

`func (o *UpdateShippingRuleRequest) HasMaxWeight() bool`

HasMaxWeight returns a boolean if a field has been set.

### SetMaxWeightNil

`func (o *UpdateShippingRuleRequest) SetMaxWeightNil(b bool)`

 SetMaxWeightNil sets the value for MaxWeight to be an explicit nil

### UnsetMaxWeight
`func (o *UpdateShippingRuleRequest) UnsetMaxWeight()`

UnsetMaxWeight ensures that no value is present for MaxWeight, not even an explicit nil
### GetMinOrderValue

`func (o *UpdateShippingRuleRequest) GetMinOrderValue() float32`

GetMinOrderValue returns the MinOrderValue field if non-nil, zero value otherwise.

### GetMinOrderValueOk

`func (o *UpdateShippingRuleRequest) GetMinOrderValueOk() (*float32, bool)`

GetMinOrderValueOk returns a tuple with the MinOrderValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinOrderValue

`func (o *UpdateShippingRuleRequest) SetMinOrderValue(v float32)`

SetMinOrderValue sets MinOrderValue field to given value.

### HasMinOrderValue

`func (o *UpdateShippingRuleRequest) HasMinOrderValue() bool`

HasMinOrderValue returns a boolean if a field has been set.

### SetMinOrderValueNil

`func (o *UpdateShippingRuleRequest) SetMinOrderValueNil(b bool)`

 SetMinOrderValueNil sets the value for MinOrderValue to be an explicit nil

### UnsetMinOrderValue
`func (o *UpdateShippingRuleRequest) UnsetMinOrderValue()`

UnsetMinOrderValue ensures that no value is present for MinOrderValue, not even an explicit nil
### GetMaxOrderValue

`func (o *UpdateShippingRuleRequest) GetMaxOrderValue() float32`

GetMaxOrderValue returns the MaxOrderValue field if non-nil, zero value otherwise.

### GetMaxOrderValueOk

`func (o *UpdateShippingRuleRequest) GetMaxOrderValueOk() (*float32, bool)`

GetMaxOrderValueOk returns a tuple with the MaxOrderValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxOrderValue

`func (o *UpdateShippingRuleRequest) SetMaxOrderValue(v float32)`

SetMaxOrderValue sets MaxOrderValue field to given value.

### HasMaxOrderValue

`func (o *UpdateShippingRuleRequest) HasMaxOrderValue() bool`

HasMaxOrderValue returns a boolean if a field has been set.

### SetMaxOrderValueNil

`func (o *UpdateShippingRuleRequest) SetMaxOrderValueNil(b bool)`

 SetMaxOrderValueNil sets the value for MaxOrderValue to be an explicit nil

### UnsetMaxOrderValue
`func (o *UpdateShippingRuleRequest) UnsetMaxOrderValue()`

UnsetMaxOrderValue ensures that no value is present for MaxOrderValue, not even an explicit nil
### GetConditions

`func (o *UpdateShippingRuleRequest) GetConditions() []CreateShippingRuleRequestConditionsInner`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *UpdateShippingRuleRequest) GetConditionsOk() (*[]CreateShippingRuleRequestConditionsInner, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *UpdateShippingRuleRequest) SetConditions(v []CreateShippingRuleRequestConditionsInner)`

SetConditions sets Conditions field to given value.

### HasConditions

`func (o *UpdateShippingRuleRequest) HasConditions() bool`

HasConditions returns a boolean if a field has been set.

### GetAvailability

`func (o *UpdateShippingRuleRequest) GetAvailability() []CreateShippingRuleRequestAvailabilityInner`

GetAvailability returns the Availability field if non-nil, zero value otherwise.

### GetAvailabilityOk

`func (o *UpdateShippingRuleRequest) GetAvailabilityOk() (*[]CreateShippingRuleRequestAvailabilityInner, bool)`

GetAvailabilityOk returns a tuple with the Availability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailability

`func (o *UpdateShippingRuleRequest) SetAvailability(v []CreateShippingRuleRequestAvailabilityInner)`

SetAvailability sets Availability field to given value.

### HasAvailability

`func (o *UpdateShippingRuleRequest) HasAvailability() bool`

HasAvailability returns a boolean if a field has been set.

### GetProductConditions

`func (o *UpdateShippingRuleRequest) GetProductConditions() []CreateShippingRuleRequestProductConditionsInner`

GetProductConditions returns the ProductConditions field if non-nil, zero value otherwise.

### GetProductConditionsOk

`func (o *UpdateShippingRuleRequest) GetProductConditionsOk() (*[]CreateShippingRuleRequestProductConditionsInner, bool)`

GetProductConditionsOk returns a tuple with the ProductConditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductConditions

`func (o *UpdateShippingRuleRequest) SetProductConditions(v []CreateShippingRuleRequestProductConditionsInner)`

SetProductConditions sets ProductConditions field to given value.

### HasProductConditions

`func (o *UpdateShippingRuleRequest) HasProductConditions() bool`

HasProductConditions returns a boolean if a field has been set.

### GetGenerateProformaInvoice

`func (o *UpdateShippingRuleRequest) GetGenerateProformaInvoice() bool`

GetGenerateProformaInvoice returns the GenerateProformaInvoice field if non-nil, zero value otherwise.

### GetGenerateProformaInvoiceOk

`func (o *UpdateShippingRuleRequest) GetGenerateProformaInvoiceOk() (*bool, bool)`

GetGenerateProformaInvoiceOk returns a tuple with the GenerateProformaInvoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenerateProformaInvoice

`func (o *UpdateShippingRuleRequest) SetGenerateProformaInvoice(v bool)`

SetGenerateProformaInvoice sets GenerateProformaInvoice field to given value.

### HasGenerateProformaInvoice

`func (o *UpdateShippingRuleRequest) HasGenerateProformaInvoice() bool`

HasGenerateProformaInvoice returns a boolean if a field has been set.

### GetGenerateCommercialInvoice

`func (o *UpdateShippingRuleRequest) GetGenerateCommercialInvoice() bool`

GetGenerateCommercialInvoice returns the GenerateCommercialInvoice field if non-nil, zero value otherwise.

### GetGenerateCommercialInvoiceOk

`func (o *UpdateShippingRuleRequest) GetGenerateCommercialInvoiceOk() (*bool, bool)`

GetGenerateCommercialInvoiceOk returns a tuple with the GenerateCommercialInvoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenerateCommercialInvoice

`func (o *UpdateShippingRuleRequest) SetGenerateCommercialInvoice(v bool)`

SetGenerateCommercialInvoice sets GenerateCommercialInvoice field to given value.

### HasGenerateCommercialInvoice

`func (o *UpdateShippingRuleRequest) HasGenerateCommercialInvoice() bool`

HasGenerateCommercialInvoice returns a boolean if a field has been set.

### GetGeneratePackingList

`func (o *UpdateShippingRuleRequest) GetGeneratePackingList() bool`

GetGeneratePackingList returns the GeneratePackingList field if non-nil, zero value otherwise.

### GetGeneratePackingListOk

`func (o *UpdateShippingRuleRequest) GetGeneratePackingListOk() (*bool, bool)`

GetGeneratePackingListOk returns a tuple with the GeneratePackingList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratePackingList

`func (o *UpdateShippingRuleRequest) SetGeneratePackingList(v bool)`

SetGeneratePackingList sets GeneratePackingList field to given value.

### HasGeneratePackingList

`func (o *UpdateShippingRuleRequest) HasGeneratePackingList() bool`

HasGeneratePackingList returns a boolean if a field has been set.

### GetAutoPrintLabels

`func (o *UpdateShippingRuleRequest) GetAutoPrintLabels() bool`

GetAutoPrintLabels returns the AutoPrintLabels field if non-nil, zero value otherwise.

### GetAutoPrintLabelsOk

`func (o *UpdateShippingRuleRequest) GetAutoPrintLabelsOk() (*bool, bool)`

GetAutoPrintLabelsOk returns a tuple with the AutoPrintLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoPrintLabels

`func (o *UpdateShippingRuleRequest) SetAutoPrintLabels(v bool)`

SetAutoPrintLabels sets AutoPrintLabels field to given value.

### HasAutoPrintLabels

`func (o *UpdateShippingRuleRequest) HasAutoPrintLabels() bool`

HasAutoPrintLabels returns a boolean if a field has been set.

### GetAutoPrintDocuments

`func (o *UpdateShippingRuleRequest) GetAutoPrintDocuments() bool`

GetAutoPrintDocuments returns the AutoPrintDocuments field if non-nil, zero value otherwise.

### GetAutoPrintDocumentsOk

`func (o *UpdateShippingRuleRequest) GetAutoPrintDocumentsOk() (*bool, bool)`

GetAutoPrintDocumentsOk returns a tuple with the AutoPrintDocuments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoPrintDocuments

`func (o *UpdateShippingRuleRequest) SetAutoPrintDocuments(v bool)`

SetAutoPrintDocuments sets AutoPrintDocuments field to given value.

### HasAutoPrintDocuments

`func (o *UpdateShippingRuleRequest) HasAutoPrintDocuments() bool`

HasAutoPrintDocuments returns a boolean if a field has been set.

### GetAutoPrintTrigger

`func (o *UpdateShippingRuleRequest) GetAutoPrintTrigger() string`

GetAutoPrintTrigger returns the AutoPrintTrigger field if non-nil, zero value otherwise.

### GetAutoPrintTriggerOk

`func (o *UpdateShippingRuleRequest) GetAutoPrintTriggerOk() (*string, bool)`

GetAutoPrintTriggerOk returns a tuple with the AutoPrintTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoPrintTrigger

`func (o *UpdateShippingRuleRequest) SetAutoPrintTrigger(v string)`

SetAutoPrintTrigger sets AutoPrintTrigger field to given value.

### HasAutoPrintTrigger

`func (o *UpdateShippingRuleRequest) HasAutoPrintTrigger() bool`

HasAutoPrintTrigger returns a boolean if a field has been set.

### GetLabelPrinterId

`func (o *UpdateShippingRuleRequest) GetLabelPrinterId() string`

GetLabelPrinterId returns the LabelPrinterId field if non-nil, zero value otherwise.

### GetLabelPrinterIdOk

`func (o *UpdateShippingRuleRequest) GetLabelPrinterIdOk() (*string, bool)`

GetLabelPrinterIdOk returns a tuple with the LabelPrinterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabelPrinterId

`func (o *UpdateShippingRuleRequest) SetLabelPrinterId(v string)`

SetLabelPrinterId sets LabelPrinterId field to given value.

### HasLabelPrinterId

`func (o *UpdateShippingRuleRequest) HasLabelPrinterId() bool`

HasLabelPrinterId returns a boolean if a field has been set.

### SetLabelPrinterIdNil

`func (o *UpdateShippingRuleRequest) SetLabelPrinterIdNil(b bool)`

 SetLabelPrinterIdNil sets the value for LabelPrinterId to be an explicit nil

### UnsetLabelPrinterId
`func (o *UpdateShippingRuleRequest) UnsetLabelPrinterId()`

UnsetLabelPrinterId ensures that no value is present for LabelPrinterId, not even an explicit nil
### GetDocumentPrinterId

`func (o *UpdateShippingRuleRequest) GetDocumentPrinterId() string`

GetDocumentPrinterId returns the DocumentPrinterId field if non-nil, zero value otherwise.

### GetDocumentPrinterIdOk

`func (o *UpdateShippingRuleRequest) GetDocumentPrinterIdOk() (*string, bool)`

GetDocumentPrinterIdOk returns a tuple with the DocumentPrinterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocumentPrinterId

`func (o *UpdateShippingRuleRequest) SetDocumentPrinterId(v string)`

SetDocumentPrinterId sets DocumentPrinterId field to given value.

### HasDocumentPrinterId

`func (o *UpdateShippingRuleRequest) HasDocumentPrinterId() bool`

HasDocumentPrinterId returns a boolean if a field has been set.

### SetDocumentPrinterIdNil

`func (o *UpdateShippingRuleRequest) SetDocumentPrinterIdNil(b bool)`

 SetDocumentPrinterIdNil sets the value for DocumentPrinterId to be an explicit nil

### UnsetDocumentPrinterId
`func (o *UpdateShippingRuleRequest) UnsetDocumentPrinterId()`

UnsetDocumentPrinterId ensures that no value is present for DocumentPrinterId, not even an explicit nil
### GetReturnShippingRuleId

`func (o *UpdateShippingRuleRequest) GetReturnShippingRuleId() string`

GetReturnShippingRuleId returns the ReturnShippingRuleId field if non-nil, zero value otherwise.

### GetReturnShippingRuleIdOk

`func (o *UpdateShippingRuleRequest) GetReturnShippingRuleIdOk() (*string, bool)`

GetReturnShippingRuleIdOk returns a tuple with the ReturnShippingRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturnShippingRuleId

`func (o *UpdateShippingRuleRequest) SetReturnShippingRuleId(v string)`

SetReturnShippingRuleId sets ReturnShippingRuleId field to given value.

### HasReturnShippingRuleId

`func (o *UpdateShippingRuleRequest) HasReturnShippingRuleId() bool`

HasReturnShippingRuleId returns a boolean if a field has been set.

### SetReturnShippingRuleIdNil

`func (o *UpdateShippingRuleRequest) SetReturnShippingRuleIdNil(b bool)`

 SetReturnShippingRuleIdNil sets the value for ReturnShippingRuleId to be an explicit nil

### UnsetReturnShippingRuleId
`func (o *UpdateShippingRuleRequest) UnsetReturnShippingRuleId()`

UnsetReturnShippingRuleId ensures that no value is present for ReturnShippingRuleId, not even an explicit nil
### GetAutoCreateReturnShipment

`func (o *UpdateShippingRuleRequest) GetAutoCreateReturnShipment() bool`

GetAutoCreateReturnShipment returns the AutoCreateReturnShipment field if non-nil, zero value otherwise.

### GetAutoCreateReturnShipmentOk

`func (o *UpdateShippingRuleRequest) GetAutoCreateReturnShipmentOk() (*bool, bool)`

GetAutoCreateReturnShipmentOk returns a tuple with the AutoCreateReturnShipment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreateReturnShipment

`func (o *UpdateShippingRuleRequest) SetAutoCreateReturnShipment(v bool)`

SetAutoCreateReturnShipment sets AutoCreateReturnShipment field to given value.

### HasAutoCreateReturnShipment

`func (o *UpdateShippingRuleRequest) HasAutoCreateReturnShipment() bool`

HasAutoCreateReturnShipment returns a boolean if a field has been set.

### GetBrandId

`func (o *UpdateShippingRuleRequest) GetBrandId() string`

GetBrandId returns the BrandId field if non-nil, zero value otherwise.

### GetBrandIdOk

`func (o *UpdateShippingRuleRequest) GetBrandIdOk() (*string, bool)`

GetBrandIdOk returns a tuple with the BrandId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrandId

`func (o *UpdateShippingRuleRequest) SetBrandId(v string)`

SetBrandId sets BrandId field to given value.

### HasBrandId

`func (o *UpdateShippingRuleRequest) HasBrandId() bool`

HasBrandId returns a boolean if a field has been set.

### SetBrandIdNil

`func (o *UpdateShippingRuleRequest) SetBrandIdNil(b bool)`

 SetBrandIdNil sets the value for BrandId to be an explicit nil

### UnsetBrandId
`func (o *UpdateShippingRuleRequest) UnsetBrandId()`

UnsetBrandId ensures that no value is present for BrandId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


