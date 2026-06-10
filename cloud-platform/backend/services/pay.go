package services

import (
	"crypto/md5"
	"crypto/subtle"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

type PayService struct {
	Gate string
	PID  string
	Key  string
}

func NewPayService(gate, pid, key string) *PayService {
	return &PayService{Gate: gate, PID: pid, Key: key}
}

func (p *PayService) BuildPayURL(params map[string]string) string {
	sign := p.buildSign(params)
	params["sign"] = sign
	params["sign_type"] = "MD5"

	values := url.Values{}
	for k, v := range params {
		values.Add(k, v)
	}
	return p.Gate + "?" + values.Encode()
}

func (p *PayService) buildSign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign" || k == "sign_type" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var builder strings.Builder
	for _, k := range keys {
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
		builder.WriteString("&")
	}
	str := builder.String()
	str = strings.TrimSuffix(str, "&")
	str += p.Key

	hash := md5.Sum([]byte(str))
	return fmt.Sprintf("%x", hash)
}

func (p *PayService) VerifySign(params map[string]string) bool {
	if params["sign"] == "" {
		return false
	}
	calcSign := p.buildSign(params)
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(calcSign)), []byte(strings.ToLower(params["sign"]))) == 1
}
