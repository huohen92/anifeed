package webui

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/huohen92/anifeed/config"
)

func TestWeComDecryptMessage(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	aesKey := base64.RawStdEncoding.EncodeToString(key)
	message := []byte("<xml><Content>你好</Content></xml>")
	plain := make([]byte, 16)
	_, _ = rand.Read(plain[:16])
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(message)))
	plain = append(plain, length[:]...)
	plain = append(plain, message...)
	plain = append(plain, []byte("corp-id")...)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	pad := 32 - len(plain)%32
	plain = append(plain, bytes.Repeat([]byte{byte(pad)}, pad)...)
	ciphertext := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, key[:aes.BlockSize]).CryptBlocks(ciphertext, plain)
	got, err := wecomDecrypt(aesKey, base64.StdEncoding.EncodeToString(ciphertext))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(message) {
		t.Fatalf("got %q, want %q", got, message)
	}
}

func TestWeComTokenCallbackRequiresAccessToken(t *testing.T) {
	cfg := config.Config{}
	cfg.Server.AccessToken = "secret-token"
	s := New(&cfg, nil)
	for _, tc := range []struct {
		url  string
		want int
	}{
		{"/api/v1/message/?token=wrong", http.StatusForbidden},
		{"/api/v1/message/?token=secret-token", http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.url, nil)
		rec := httptest.NewRecorder()
		s.handleWeComCallback(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.url, rec.Code, tc.want)
		}
	}
}
