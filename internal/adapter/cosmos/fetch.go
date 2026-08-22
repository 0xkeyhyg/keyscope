package cosmos

import (
	"io"
	"net/http"
)

var restBase = "https://cosmos-rest.publicnode.com"

// FetchAccount pulls the account's pubkey JSON.
func FetchAccount(addr string) ([]byte, error) {
	resp, err := http.Get(restBase + "/cosmos/auth/v1beta1/accounts/" + addr)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// fmtSscan is a tiny decimal parser for the string-encoded weights.
func fmtSscan(s string, out *int) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	*out = n
}
