package wallet

import (
	"bytes"
	"encoding/gob"
	"testing"
)

func TestWalletGobRoundTrip(t *testing.T) {
	original := MakeWallet()
	wallets := Wallets{Wallets: map[string]*Wallet{"wallet": original}}

	var encoded bytes.Buffer
	if err := gob.NewEncoder(&encoded).Encode(&wallets); err != nil {
		t.Fatalf("encode wallets: %v", err)
	}

	var decoded Wallets
	if err := gob.NewDecoder(&encoded).Decode(&decoded); err != nil {
		t.Fatalf("decode wallets: %v", err)
	}

	got := decoded.Wallets["wallet"]
	if got == nil {
		t.Fatal("decoded wallet is missing")
	}
	if got.PrivateKey.D.Cmp(original.PrivateKey.D) != 0 {
		t.Fatal("decoded private key does not match")
	}
	if !bytes.Equal(got.PublicKey, original.PublicKey) {
		t.Fatal("decoded public key does not match")
	}
}
