package parser

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
)

type IOCType string

const (
	TypeAuto    IOCType = "AUTO"
	TypeSHA256  IOCType = "SHA256"
	TypeSHA1    IOCType = "SHA1"
	TypeMD5     IOCType = "MD5"
	TypeURL     IOCType = "URL"
	TypeIP      IOCType = "IP"
	TypeDomain  IOCType = "DOMAIN"
	TypeUnknown IOCType = "UNKNOWN"
)

type ParsedIOC struct {
	Value string
	Type  IOCType
}

type ParseResult struct {
	Items   []ParsedIOC
	Skipped []string // Lines that were invalid or didn't match --type
}

var (
	reSHA256 = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	reSHA1   = regexp.MustCompile(`^[a-fA-F0-9]{40}$`)
	reMD5    = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)
	reDomain = regexp.MustCompile(`^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,}$`)
)

// ParseTypeFlag normalizes user CLI input (e.g. "sha256" -> TypeSHA256).
func ParseTypeFlag(raw string) (IOCType, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "", "AUTO":
		return TypeAuto, nil
	case "SHA256":
		return TypeSHA256, nil
	case "SHA1":
		return TypeSHA1, nil
	case "MD5":
		return TypeMD5, nil
	case "URL":
		return TypeURL, nil
	case "IP", "IPV4", "IPV6":
		return TypeIP, nil
	case "DOMAIN":
		return TypeDomain, nil
	default:
		return "", fmt.Errorf("unsupported --type %q (valid: auto, sha256, sha1, md5, ip, url, domain)", raw)
	}
}

// Refang normalizes defanged indicators from advisory emails.
func Refang(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "[.]", ".")
	s = strings.ReplaceAll(s, "(.)", ".")
	s = strings.ReplaceAll(s, "[:]", ":")
	s = strings.ReplaceAll(s, "[://]", "://")
	s = strings.ReplaceAll(s, "hxxps://", "https://")
	s = strings.ReplaceAll(s, "hxxp://", "http://")
	s = strings.ReplaceAll(s, "hxxps:", "https:")
	s = strings.ReplaceAll(s, "hxxp:", "http:")
	return s
}

func Classify(raw string) ParsedIOC {
	val := Refang(raw)
	lower := strings.ToLower(val)

	switch {
	case reSHA256.MatchString(lower):
		return ParsedIOC{Value: lower, Type: TypeSHA256}
	case reSHA1.MatchString(lower):
		return ParsedIOC{Value: lower, Type: TypeSHA1}
	case reMD5.MatchString(lower):
		return ParsedIOC{Value: lower, Type: TypeMD5}
	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
		return ParsedIOC{Value: val, Type: TypeURL}
	case net.ParseIP(val) != nil:
		return ParsedIOC{Value: val, Type: TypeIP}
	case reDomain.MatchString(lower):
		return ParsedIOC{Value: lower, Type: TypeDomain}
	default:
		return ParsedIOC{Value: val, Type: TypeUnknown}
	}
}

// ParseReader reads lines, skips comments/blanks, deduplicates, and classifies IoCs.
func ParseReader(r io.Reader, ioc IOCType) (ParseResult, error) {
	seen := make(map[string]struct{})

	var out ParseResult

	scanner := bufio.NewScanner(r)
	lineNum := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		item := Classify(line)
		if item.Type == TypeUnknown {
			out.Skipped = append(out.Skipped, fmt.Sprintf("line %d: unrecognized format (%s)", lineNum, line))
			continue
		}

		if ioc != TypeAuto && item.Type != ioc {
			out.Skipped = append(out.Skipped, fmt.Sprintf("line %d: expected %s but detected %s (%s)", lineNum, ioc, item.Type, line))
			continue
		}

		if _, exists := seen[item.Value]; !exists {
			seen[item.Value] = struct{}{}
			out.Items = append(out.Items, item)
		}
	}
	return out, scanner.Err()
}
