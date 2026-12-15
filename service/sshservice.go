package service

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// SshKeyRequest SSH 密钥对生成参数
type SshKeyRequest struct {
	Algorithm string `json:"algorithm"` // ed25519（默认）/ rsa
	Bits      int    `json:"bits"`      // RSA 位数：2048 / 3072 / 4096
	Comment   string `json:"comment"`   // 密钥备注（默认取密钥名称）
}

// SshKeyPair SSH 密钥对生成结果
type SshKeyPair struct {
	Algorithm   string `json:"algorithm"`
	PrivateKey  string `json:"privateKey"`  // OpenSSH 格式 PEM
	PublicKey   string `json:"publicKey"`   // authorized_keys 单行
	Fingerprint string `json:"fingerprint"` // SHA256 指纹
}

// SshService 提供 SSH 密钥对生成服务
type SshService struct{}

// GenerateKeyPair 生成 SSH 密钥对
func (s *SshService) GenerateKeyPair(req SshKeyRequest) (*SshKeyPair, error) {
	switch strings.ToLower(strings.TrimSpace(req.Algorithm)) {
	case "", "ed25519":
		return generateEd25519(req.Comment)
	case "rsa":
		return generateRsa(req.Bits, req.Comment)
	default:
		return nil, fmt.Errorf("不支持的算法: %s（可选 ed25519 / rsa）", req.Algorithm)
	}
}

func generateEd25519(comment string) (*SshKeyPair, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	return buildKeyPair(priv, comment)
}

func generateRsa(bits int, comment string) (*SshKeyPair, error) {
	if bits == 0 {
		bits = 3072
	}
	if bits < 2048 || bits > 8192 {
		return nil, fmt.Errorf("RSA 位数需在 2048 ~ 8192 之间")
	}

	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, fmt.Errorf("generate rsa key: %w", err)
	}
	return buildKeyPair(priv, comment)
}

// buildKeyPair 统一输出 OpenSSH 格式的私钥与公钥
func buildKeyPair(priv crypto.PrivateKey, comment string) (*SshKeyPair, error) {
	block, err := ssh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return nil, fmt.Errorf("marshal private key: %w", err)
	}
	privateKey := string(pem.EncodeToMemory(block))

	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return nil, fmt.Errorf("create signer: %w", err)
	}

	publicKey := strings.TrimRight(string(ssh.MarshalAuthorizedKey(signer.PublicKey())), "\n")

	return &SshKeyPair{
		Algorithm:   signer.PublicKey().Type(),
		PrivateKey:  privateKey,
		PublicKey:   publicKey,
		Fingerprint: ssh.FingerprintSHA256(signer.PublicKey()),
	}, nil
}
