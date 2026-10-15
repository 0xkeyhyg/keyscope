package evm

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type rpcReq struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

func rpcCall(method string, params ...interface{}) (json.RawMessage, error) {
	body, _ := json.Marshal(rpcReq{"2.0", 1, method, params})
	resp, err := http.Post(rpcEndpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Result, nil
}

func rpcOwners(endpoint, safe string) ([]string, error) {
	return []string{safe}, nil
}

func rpcStorageSlot(endpoint, addr, slot string) (string, error) { return "", nil }

const maxInFlight = 8

// sem bounds concurrent eth_calls when auditing a wide owner set.
var sem = make(chan struct{}, maxInFlight)

func acquire() { sem <- struct{}{} }
func release() { <-sem }
