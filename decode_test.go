package zippendo

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"
)

// The API adds response fields between SDK releases. A union payload carrying one must still decode, into the
// member its own fields belong to. Run by the release before any version is tagged.

const addedLater = "addedLater"

func TestDecodeShippingRuleConditionsWithAddedFields(t *testing.T) {
	for _, payload := range []string{
		`{"type":"weight","min":0,"max":5,"shippingPrice":49,"currency":"DKK","addedLater":true}`,
		`{"type":"price","priceType":"subtotal","operator":"gte","value":500,"shippingPrice":0,"currency":"DKK","addedLater":true}`,
		`{"type":"priceRange","priceType":"total","min":0,"max":499,"shippingPrice":39,"currency":"DKK","addedLater":true}`,
		`{"type":"quantity","operator":"lte","value":3,"shippingPrice":29,"currency":"DKK","addedLater":true}`,
		`{"type":"flatRate","shippingPrice":49,"currency":"DKK","addedLater":true}`,
	} {
		assertDecodesIntoOwnMember(t, payload, &ListShippingRules200ResponseDataInnerConditionsInner{})
	}
}

func TestDecodeShippingRuleAvailabilityWithAddedFields(t *testing.T) {
	for _, payload := range []string{
		`{"type":"products","match":"containsNone","skus":["GIFT-CARD"],"addedLater":true}`,
		`{"type":"dimensions","match":"allItemsFit","lengthCm":100,"widthCm":50,"heightCm":50,"addedLater":true}`,
	} {
		assertDecodesIntoOwnMember(t, payload, &ListShippingRules200ResponseDataInnerAvailabilityInner{})
	}
}

func TestDecodeShippingRuleProductConditionsWithAddedFields(t *testing.T) {
	for _, payload := range []string{
		`{"type":"products","match":"containsAny","skus":["SOFA-*"],"shippingPrice":300,"currency":"DKK","addedLater":true}`,
		`{"type":"dimensions","match":"anyItemExceeds","lengthCm":100,"widthCm":50,"heightCm":50,"shippingPrice":150,"currency":"DKK","addedLater":true}`,
	} {
		assertDecodesIntoOwnMember(t, payload, &ListShippingRules200ResponseDataInnerProductConditionsInner{})
	}
}

// A payload decoded into a member with fewer fields keeps the surplus in AdditionalProperties, so only the added
// field may be left over there.
func assertDecodesIntoOwnMember(t *testing.T, payload string, union any) {
	t.Helper()
	if err := json.Unmarshal([]byte(payload), union); err != nil {
		t.Errorf("%s: %v", payload, err)
		return
	}
	members := reflect.ValueOf(union).Elem()
	var set []reflect.Value
	for i := 0; i < members.NumField(); i++ {
		if member := members.Field(i); !member.IsNil() {
			set = append(set, member)
		}
	}
	if len(set) != 1 {
		t.Errorf("%s: %d members set, want 1", payload, len(set))
		return
	}
	member := set[0].Elem()
	field := member.FieldByName("AdditionalProperties")
	extra, ok := map[string]interface{}(nil), false
	if field.IsValid() {
		extra, ok = field.Interface().(map[string]interface{})
	}
	if !ok {
		t.Errorf("%s: %s keeps no additional properties", payload, member.Type().Name())
		return
	}
	keys := make([]string, 0, len(extra))
	for key := range extra {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if !reflect.DeepEqual(keys, []string{addedLater}) {
		t.Errorf("%s: decoded as %s with %v left over, want only %q", payload, member.Type().Name(), keys, addedLater)
	}
}
