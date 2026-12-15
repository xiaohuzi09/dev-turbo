package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TotpParams TOTP 参数（支持从 otpauth:// 链接解析）
type TotpParams struct {
	Secret    string `json:"secret"`    // Base32 编码的密钥
	Digits    int    `json:"digits"`    // 验证码位数，默认 6
	Period    int    `json:"period"`    // 有效期（秒），默认 30
	Algorithm string `json:"algorithm"` // SHA1（默认）/ SHA256 / SHA512
	Issuer    string `json:"issuer"`    // 服务方（可选）
	Account   string `json:"account"`   // 账号（可选）
}

// TotpResult TOTP 生成结果
type TotpResult struct {
	Code             string `json:"code"`
	Period           int64  `json:"period"`
	RemainingSeconds int64  `json:"remainingSeconds"`
}

// TotpService 提供 TOTP 动态验证码服务（RFC 6238）
type TotpService struct{}

// GenerateTotp 根据密钥与参数生成当前时间窗口的验证码
func (s *TotpService) GenerateTotp(params TotpParams) (*TotpResult, error) {
	secret, err := decodeBase32Secret(params.Secret)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	digits := normalizeDigits(params.Digits)
	period := normalizePeriod(int64(params.Period))

	code, err := totpAt(secret, now, digits, period, params.Algorithm)
	if err != nil {
		return nil, err
	}

	return &TotpResult{
		Code:             code,
		Period:           period,
		RemainingSeconds: period - now.Unix()%period,
	}, nil
}

// NewTotpSecret 生成 160 位随机密钥（Base32 编码，兼容主流验证器）
func (s *TotpService) NewTotpSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random secret: %w", err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// ParseOtpauthUri 解析 otpauth://totp/ 链接
func (s *TotpService) ParseOtpauthUri(uri string) (*TotpParams, error) {
	uri = strings.TrimSpace(uri)
	if uri == "" {
		return nil, fmt.Errorf("链接不能为空")
	}

	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("链接格式无效: %w", err)
	}
	if u.Scheme != "otpauth" || (u.Host != "totp" && u.Host != "hotp") {
		return nil, fmt.Errorf("仅支持 otpauth://totp/ 链接")
	}
	if u.Host == "hotp" {
		return nil, fmt.Errorf("暂不支持 HOTP（基于计数器）类型")
	}

	params := &TotpParams{
		Secret:    u.Query().Get("secret"),
		Issuer:    u.Query().Get("issuer"),
		Algorithm: strings.ToUpper(u.Query().Get("algorithm")),
	}

	// 路径形如 /Issuer:account，发行方可能同时出现在路径与参数中
	label := strings.TrimPrefix(u.Path, "/")
	if idx := strings.Index(label, ":"); idx >= 0 {
		if params.Issuer == "" {
			params.Issuer = label[:idx]
		}
		params.Account = label[idx+1:]
	} else {
		params.Account = label
	}

	if digits, err := strconv.Atoi(u.Query().Get("digits")); err == nil && digits > 0 {
		params.Digits = digits
	}
	if period, err := strconv.Atoi(u.Query().Get("period")); err == nil && period > 0 {
		params.Period = period
	}

	if _, err := decodeBase32Secret(params.Secret); err != nil {
		return nil, err
	}

	params.Digits = normalizeDigits(params.Digits)
	params.Period = int(normalizePeriod(int64(params.Period)))
	if params.Algorithm == "" {
		params.Algorithm = "SHA1"
	}

	return params, nil
}

// totpAt 计算指定时刻的验证码
func totpAt(secret []byte, t time.Time, digits int, period int64, algorithm string) (string, error) {
	newHash, err := hashByAlgorithm(algorithm)
	if err != nil {
		return "", err
	}

	counter := uint64(t.Unix() / period)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, counter)

	mac := hmac.New(newHash, secret)
	mac.Write(buf)
	sum := mac.Sum(nil)

	// 动态截断（RFC 4226）
	offset := sum[len(sum)-1] & 0x0f
	bin := (uint32(sum[offset])&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])

	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, bin%mod), nil
}

func hashByAlgorithm(algorithm string) (func() hash.Hash, error) {
	switch strings.ToUpper(strings.TrimSpace(algorithm)) {
	case "", "SHA1":
		return sha1.New, nil
	case "SHA256":
		return sha256.New, nil
	case "SHA512":
		return sha512.New, nil
	default:
		return nil, fmt.Errorf("不支持的算法: %s", algorithm)
	}
}

// decodeBase32Secret 解码 Base32 密钥，容忍空格 / 小写 / 填充符
func decodeBase32Secret(secret string) ([]byte, error) {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '_':
			return -1
		}
		return r
	}, strings.TrimSpace(strings.ToUpper(secret)))
	cleaned = strings.TrimRight(cleaned, "=")

	if cleaned == "" {
		return nil, fmt.Errorf("密钥不能为空")
	}

	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(cleaned)
	if err != nil {
		return nil, fmt.Errorf("密钥不是有效的 Base32 格式")
	}
	return decoded, nil
}

func normalizeDigits(digits int) int {
	if digits != 8 {
		return 6
	}
	return 8
}

func normalizePeriod(period int64) int64 {
	if period <= 0 {
		return 30
	}
	return period
}
