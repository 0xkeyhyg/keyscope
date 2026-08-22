package evm

// rpcEndpoint is the read-only JSON-RPC endpoint used for owner lookups.
var rpcEndpoint = "https://eth.llamarpc.com"

func callGetOwners(safe string) ([]string, error) {
	return rpcOwners(rpcEndpoint, safe)
}

func callImplementationSlot(safe string) (string, error) {
	return rpcStorageSlot(rpcEndpoint, safe, "0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc")
}
