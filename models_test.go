package signsecure

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWorkspaceCreditModels(t *testing.T) {
	var b CreditBalance
	if err := json.Unmarshal([]byte(`{"context":"workspace_member","allocatedCredits":10,"usedAllocatedCredits":0,"remainingCredits":10}`), &b); err != nil || !b.IsOrganizationMember() || *b.Used != 0 || *b.RemainingCredits != 10 {
		t.Fatalf("invalid member balance: %+v, %v", b, err)
	}
	var tx CreditTransaction
	if err := json.Unmarshal([]byte(`{"documentId":"doc","balanceAfter":null}`), &tx); err != nil || tx.EnvelopeID != "doc" || tx.BalanceAfter != nil {
		t.Fatalf("invalid transaction: %+v, %v", tx, err)
	}
	var usage CreditUsage
	if err := json.Unmarshal([]byte(`{"period":{"startDate":null},"breakdown":{"stamp":3}}`), &usage); err != nil || usage.Period.StartDate != nil || usage.Breakdown.ByReason["stamp"] != 3 {
		t.Fatalf("invalid usage: %+v, %v", usage, err)
	}
}

func TestTemplateValuesAndDispatch(t *testing.T) {
	body, err := json.Marshal(CreateEnvelopeFromTemplateRequest{
		PrefillValues: []TemplatePrefillValue{{FieldID: "a", FieldKey: "check", Value: false}},
	})
	if err != nil || !strings.Contains(string(body), `"prefillValues":[{"fieldId":"a","fieldKey":"check","value":false}]`) {
		t.Fatalf("invalid prefill values: %s, %v", body, err)
	}
	fields := []TemplateFormField{}
	body, err = json.Marshal(UpdateTemplateRequest{FormFields: &fields})
	if err != nil || string(body) != `{"formFields":[]}` {
		t.Fatalf("invalid template update: %s, %v", body, err)
	}
	var run WorkflowRun
	if err := json.Unmarshal([]byte(`{"dispatch":{"attempted":true,"success":false,"error":"failed"}}`), &run); err != nil || run.Dispatch == nil || run.Dispatch.Success == nil || *run.Dispatch.Success {
		t.Fatalf("invalid dispatch: %+v, %v", run, err)
	}
}
