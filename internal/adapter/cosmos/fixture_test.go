package cosmos

func legacyFixture() pubkey {
	var p pubkey
	p.Threshold = 2
	p.Keys = []struct {
		Address string `json:"address"`
		Weight  string `json:"weight"`
	}{{"a", "1"}, {"b", "1"}, {"c", "1"}}
	return p
}
