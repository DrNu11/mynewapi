package model

import "testing"

func TestNormalizeRedemptionKey(t *testing.T) {
	const want = "614c39e4155a4c05a3d2260343dab255"
	cases := map[string]string{
		"plain":            want,
		"spaces":           "  " + want + " \n",
		"upper":            "614C39E4155A4C05A3D2260343DAB255",
		"uuid-dashes":      "614c39e4-155a-4c05-a3d2-260343dab255",
		"delivery-message": "【NassaAPI 中转站 $10 充值兑换码】\n\n兑换码：" + want + "\n充值金额：$10 USD 额度\n",
	}
	for name, in := range cases {
		got := NormalizeRedemptionKey(in)
		if got != want {
			t.Fatalf("%s: got %q want %q", name, got, want)
		}
	}
}
