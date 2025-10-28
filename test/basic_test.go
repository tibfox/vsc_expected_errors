package contract_test

import (
	"embed"
	"encoding/json"
	"fmt"
	"testing"

	"vsc-node/lib/test_utils"
	"vsc-node/modules/db/vsc/contracts"
	stateEngine "vsc-node/modules/state-processing"

	"github.com/stretchr/testify/assert"
)

var _ = embed.FS{} // just so "embed" can be imported

const ContractID = "vsctestcontract"
const ownerAddress = "hive:tibfox"

//go:embed artifacts/main.wasm
var ContractWasm []byte

// test expected_failures
func TestCase(t *testing.T) {
	ct := SetupContractTest()
	// sets mykey = "test"
	CallContract(t, ct, "set_state", []byte("mykey"), nil, "hive:sender", true, uint(1_000_000_000))
	// gets "test"
	CallContract(t, ct, "get_state", []byte("mykey"), nil, "hive:sender", true, uint(1_000_000_000))
	// gets error key not found
	CallContract(t, ct, "get_state", []byte("none"), nil, "hive:sender", false, uint(1_000_000_000))
	// gets "test" again
	CallContract(t, ct, "get_state", []byte("mykey"), nil, "hive:sender", true, uint(1_000_000_000))
	// "mykey" should still be there but isnt anymore
	CallContract(t, ct, "get_state", []byte("mykey"), nil, "hive:sender", true, uint(1_000_000_000))
}

// Setup an Instance of a test
func SetupContractTest() *test_utils.ContractTest {
	ct := test_utils.NewContractTest()
	ct.RegisterContract(ContractID, ownerAddress, ContractWasm)
	return &ct
}

// CallContract executes a contract action and asserts basic success
func CallContract(t *testing.T, ct *test_utils.ContractTest, action string, payload json.RawMessage, intents []contracts.Intent, authUser string, expectedResult bool, maxGas uint) *string {
	fmt.Println(action)
	result, _, logs := ct.Call(stateEngine.TxVscCallContract{
		Caller: authUser,

		Self: stateEngine.TxSelf{
			TxId:                 fmt.Sprintf("%s-tx", action),
			BlockId:              "block1",
			Index:                0,
			OpIndex:              0,
			Timestamp:            "2025-10-28T00:00:00",
			RequiredAuths:        []string{authUser},
			RequiredPostingAuths: []string{},
		},
		ContractId: ContractID,
		Action:     action,
		Payload:    payload,
		RcLimit:    1000,
		Intents:    intents,
	})

	for key, values := range logs {
		for _, v := range values {
			fmt.Printf("[%s] %s\n", key, v)
		}
	}

	fmt.Println("return: " + result.Ret)

	if expectedResult {
		assert.True(t, result.Success, "Contract action failed with "+result.Ret)
	} else {
		assert.False(t, result.Success, "Contract action did not fail (as expected)")
	}
	return nil
}
