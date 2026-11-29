package contract_test

import (
	"encoding/json"
	"testing"

	stateEngine "vsc-node/modules/state-processing"
)

// NEW-GW-3 contract sibling (fix 11.3b): a POSTING-only call must not approve
// an operator (which would let it take every NFT) on the caller's behalf.
func TestFix1128_PostingOnlyCannotApproveOperator(t *testing.T) {
	ct := SetupContractTest()
	CallContract(t, ct, "init", DefaultInitPayload, nil, ownerAddress, true, uint(150_000_000), "")
	res := ct.Call(stateEngine.TxVscCallContract{
		Caller: ownerAddress,
		Self: stateEngine.TxSelf{TxId: "posting-approve", BlockId: "block1", Timestamp: "2025-09-03T00:00:00",
			RequiredAuths: []string{}, RequiredPostingAuths: []string{ownerAddress}},
		ContractId: ContractID, Action: "setApprovalForAll",
		Payload: json.RawMessage(`{"operator":"hive:attacker","approved":true}`), RcLimit: 100000,
	})
	if res.Success {
		t.Fatal("a posting-only setApprovalForAll granted an operator")
	}
	check := CallContract(t, ct, "isApprovedForAll", []byte(`{"account":"hive:tibfox","operator":"hive:attacker"}`), nil, ownerAddress, true, uint(150_000_000), "")
	if check.Ret != `{"approved":false}` {
		t.Fatalf("attacker approved after a posting-only call: %s", check.Ret)
	}
	// With ACTIVE authority it still works.
	CallContract(t, ct, "setApprovalForAll", []byte(`{"operator":"hive:operator","approved":true}`), nil, ownerAddress, true, uint(150_000_000), "")
}
