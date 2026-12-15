package service

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// RFC 6238 附录 B 的 SHA1 测试向量（8 位验证码）
var rfc6238Vectors = []struct {
	unix  int64
	code8 string
}{
	{59, "94287082"},
	{1111111109, "07081804"},
	{1111111111, "14050471"},
	{1234567890, "89005924"},
	{2000000000, "69279037"},
	{20000000000, "65353130"},
}

func TestTotpAtRFC6238Vectors(t *testing.T) {
	secret := []byte("12345678901234567890")

	for _, v := range rfc6238Vectors {
		code, err := totpAt(secret, time.Unix(v.unix, 0), 8, 30, "SHA1")
		if err != nil {
			t.Fatalf("unix=%d: %v", v.unix, err)
		}
		if code != v.code8 {
			t.Errorf("unix=%d: got %s, want %s", v.unix, code, v.code8)
		}
	}
}

func TestGenerateTotp(t *testing.T) {
	// 用一个固定密钥验证整体链路：Base32 解码 → 生成 → 剩余时间
	raw := []byte("12345678901234567890")
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)

	svc := &TotpService{}
	result, err := svc.GenerateTotp(TotpParams{Secret: secret})
	if err != nil {
		t.Fatalf("GenerateTotp: %v", err)
	}
	if len(result.Code) != 6 {
		t.Errorf("code length = %d, want 6", len(result.Code))
	}
	if result.Period != 30 {
		t.Errorf("period = %d, want 30", result.Period)
	}
	if result.RemainingSeconds < 1 || result.RemainingSeconds > 30 {
		t.Errorf("remaining = %d, want 1~30", result.RemainingSeconds)
	}

	// 同一时间窗口内两次生成结果一致
	again, _ := svc.GenerateTotp(TotpParams{Secret: secret})
	if again.Code != result.Code {
		t.Errorf("same window got different codes: %s vs %s", result.Code, again.Code)
	}

	// 8 位 + 60 秒周期
	r8, err := svc.GenerateTotp(TotpParams{Secret: secret, Digits: 8, Period: 60})
	if err != nil {
		t.Fatalf("GenerateTotp 8/60: %v", err)
	}
	if len(r8.Code) != 8 || r8.Period != 60 {
		t.Errorf("got %d digits, period %d; want 8 digits, period 60", len(r8.Code), r8.Period)
	}
}

func TestDecodeBase32Secret(t *testing.T) {
	raw := []byte("12345678901234567890")
	std := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	padded := base32.StdEncoding.EncodeToString(raw)

	cases := []string{
		std,
		strings.ToLower(std),    // 小写
		std[:4] + " " + std[4:], // 含空格
		padded,                  // 含填充符
		std[:4] + "-" + std[4:], // 含连字符
	}
	for _, c := range cases {
		if _, err := decodeBase32Secret(c); err != nil {
			t.Errorf("decodeBase32Secret(%q): %v", c, err)
		}
	}

	if _, err := decodeBase32Secret(""); err == nil {
		t.Error("empty secret should fail")
	}
	if _, err := decodeBase32Secret("!!!!不是base32!!!!"); err == nil {
		t.Error("invalid base32 should fail")
	}
}

func TestParseOtpauthUri(t *testing.T) {
	svc := &TotpService{}

	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("Hello!\xde\xad\xbe\xef"))

	params, err := svc.ParseOtpauthUri(
		"otpauth://totp/GitHub:ken?secret=" + secret + "&issuer=GitHub&digits=6&period=30&algorithm=SHA1",
	)
	if err != nil {
		t.Fatalf("ParseOtpauthUri: %v", err)
	}
	if params.Secret != secret || params.Issuer != "GitHub" || params.Account != "ken" {
		t.Errorf("parsed = %+v", params)
	}
	if params.Digits != 6 || params.Period != 30 || params.Algorithm != "SHA1" {
		t.Errorf("parsed = %+v", params)
	}

	// 缺省参数走默认值
	params2, err := svc.ParseOtpauthUri("otpauth://totp/ken?secret=" + secret)
	if err != nil {
		t.Fatalf("ParseOtpauthUri minimal: %v", err)
	}
	if params2.Digits != 6 || params2.Period != 30 || params2.Algorithm != "SHA1" || params2.Account != "ken" {
		t.Errorf("parsed = %+v", params2)
	}

	// HOTP / 非法链接 / 非法密钥
	if _, err := svc.ParseOtpauthUri("otpauth://hotp/ken?secret=" + secret); err == nil {
		t.Error("hotp should be rejected")
	}
	if _, err := svc.ParseOtpauthUri("https://example.com"); err == nil {
		t.Error("non-otpauth scheme should be rejected")
	}
	if _, err := svc.ParseOtpauthUri("otpauth://totp/ken?secret=####"); err == nil {
		t.Error("invalid secret should be rejected")
	}
}

func TestNewTotpSecret(t *testing.T) {
	svc := &TotpService{}

	a, err := svc.NewTotpSecret()
	if err != nil {
		t.Fatalf("NewTotpSecret: %v", err)
	}
	b, _ := svc.NewTotpSecret()

	if a == b {
		t.Error("secrets should be random")
	}
	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(a)
	if err != nil {
		t.Fatalf("secret is not base32: %v", err)
	}
	if len(decoded) != 20 {
		t.Errorf("decoded length = %d, want 20 (160 bits)", len(decoded))
	}

	// 生成的密钥可直接用于验证码生成
	if _, err := svc.GenerateTotp(TotpParams{Secret: a}); err != nil {
		t.Errorf("GenerateTotp with new secret: %v", err)
	}
}

// 确保 TOTP 与常见验证器实现一致：与手动 HMAC 计算对照
func TestTotpManualHmac(t *testing.T) {
	secret := []byte("12345678901234567890")
	code, err := totpAt(secret, time.Unix(1111111109, 0), 6, 30, "SHA1")
	if err != nil {
		t.Fatal(err)
	}
	// RFC 向量的 8 位结果是 07081804，6 位即其后 6 位
	if code != "081804" {
		t.Errorf("got %s, want 081804", code)
	}
}
