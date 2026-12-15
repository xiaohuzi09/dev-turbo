package service

import (
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestGenerateEd25519KeyPair(t *testing.T) {
	svc := &SshService{}
	pair, err := svc.GenerateKeyPair(SshKeyRequest{Algorithm: "ed25519", Comment: "test@example.com"})
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}

	if pair.Algorithm != ssh.KeyAlgoED25519 {
		t.Errorf("algorithm = %s, want ssh-ed25519", pair.Algorithm)
	}
	if !strings.Contains(pair.PrivateKey, "BEGIN OPENSSH PRIVATE KEY") {
		t.Error("private key should be OpenSSH PEM format")
	}
	if !strings.HasPrefix(pair.PublicKey, "ssh-ed25519 ") {
		t.Errorf("public key = %q", pair.PublicKey)
	}
	if !strings.HasPrefix(pair.Fingerprint, "SHA256:") || len(pair.Fingerprint) != len("SHA256:")+43 {
		t.Errorf("fingerprint = %q", pair.Fingerprint)
	}

	// 私钥应能被 ssh 解析，且指纹与公钥一致
	signer, err := ssh.ParsePrivateKey([]byte(pair.PrivateKey))
	if err != nil {
		t.Fatalf("ParsePrivateKey: %v", err)
	}
	if fp := ssh.FingerprintSHA256(signer.PublicKey()); fp != pair.Fingerprint {
		t.Errorf("private key fingerprint %s != %s", fp, pair.Fingerprint)
	}
	if pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(pair.PublicKey)); err != nil {
		t.Fatalf("ParseAuthorizedKey: %v", err)
	} else if ssh.FingerprintSHA256(pub) != pair.Fingerprint {
		t.Error("public key fingerprint mismatch")
	}
}

func TestGenerateRsaKeyPair(t *testing.T) {
	svc := &SshService{}

	pair, err := svc.GenerateKeyPair(SshKeyRequest{Algorithm: "rsa", Bits: 2048})
	if err != nil {
		t.Fatalf("GenerateKeyPair rsa2048: %v", err)
	}
	if pair.Algorithm != ssh.KeyAlgoRSA {
		t.Errorf("algorithm = %s, want ssh-rsa", pair.Algorithm)
	}
	if !strings.HasPrefix(pair.PublicKey, "ssh-rsa ") {
		t.Errorf("public key = %q", pair.PublicKey)
	}

	if _, err := ssh.ParsePrivateKey([]byte(pair.PrivateKey)); err != nil {
		t.Fatalf("ParsePrivateKey: %v", err)
	}

	// 位数过小应报错
	if _, err := svc.GenerateKeyPair(SshKeyRequest{Algorithm: "rsa", Bits: 1024}); err == nil {
		t.Error("rsa 1024 should be rejected")
	}
}

func TestGenerateKeyPairDefaults(t *testing.T) {
	svc := &SshService{}

	// 缺省算法为 ed25519
	pair, err := svc.GenerateKeyPair(SshKeyRequest{})
	if err != nil {
		t.Fatalf("GenerateKeyPair default: %v", err)
	}
	if pair.Algorithm != ssh.KeyAlgoED25519 {
		t.Errorf("default algorithm = %s, want ssh-ed25519", pair.Algorithm)
	}

	// 非法算法应报错
	if _, err := svc.GenerateKeyPair(SshKeyRequest{Algorithm: "ecdsa"}); err == nil {
		t.Error("unknown algorithm should be rejected")
	}
}
