package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var errInvalidTOMLValue = errors.New("invalid TOML value")

func parseTOML(data []byte, cfg *Config) error {
	statements, err := splitStatements(string(data))
	if err != nil {
		return err
	}
	for _, statement := range statements {
		key, raw, ok := assignment(statement)
		if !ok {
			if isTableHeader(statement) {
				continue
			}
			return fmt.Errorf("invalid TOML statement %q", statement)
		}
		key = normalizeKey(key)
		if !knownKey(key) {
			return fmt.Errorf("unknown TOML key %s", key)
		}
		if err := applyValue(cfg, key, raw); err != nil {
			return err
		}
	}
	return nil
}

func splitStatements(input string) ([]string, error) {
	var statements []string
	var current strings.Builder
	squareDepth := 0
	curlyDepth := 0
	var quote byte
	escaped := false
	comment := false
	line := 1
	finish := func() {
		if statement := strings.TrimSpace(current.String()); statement != "" {
			statements = append(statements, statement)
		}
		current.Reset()
	}
	for i := 0; i < len(input); i++ {
		c := input[i]
		if c == '\n' {
			if comment {
				comment = false
				if squareDepth == 0 && curlyDepth == 0 {
					finish()
				} else {
					current.WriteByte(c)
				}
				line++
				continue
			}
			if quote != 0 {
				return nil, fmt.Errorf("invalid TOML string at line %d", line)
			}
			if squareDepth == 0 && curlyDepth == 0 {
				finish()
			} else {
				current.WriteByte(c)
			}
			line++
			continue
		}
		if comment {
			continue
		}
		if quote != 0 {
			current.WriteByte(c)
			if quote == '"' {
				if escaped {
					escaped = false
					continue
				}
				if c == '\\' {
					escaped = true
					continue
				}
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '#':
			comment = true
		case '\'', '"':
			quote = c
			current.WriteByte(c)
		case '[':
			squareDepth++
			current.WriteByte(c)
		case ']':
			if squareDepth == 0 {
				return nil, fmt.Errorf("invalid TOML bracket at line %d", line)
			}
			squareDepth--
			current.WriteByte(c)
		case '{':
			curlyDepth++
			current.WriteByte(c)
		case '}':
			if curlyDepth == 0 {
				return nil, fmt.Errorf("invalid TOML brace at line %d", line)
			}
			curlyDepth--
			current.WriteByte(c)
		default:
			current.WriteByte(c)
		}
	}
	if quote != 0 || squareDepth != 0 || curlyDepth != 0 {
		return nil, fmt.Errorf("unterminated TOML value")
	}
	finish()
	return statements, nil
}

func assignment(statement string) (string, string, bool) {
	var quote byte
	escaped := false
	squareDepth := 0
	curlyDepth := 0
	for i := 0; i < len(statement); i++ {
		c := statement[i]
		if quote != 0 {
			if quote == '"' {
				if escaped {
					escaped = false
					continue
				}
				if c == '\\' {
					escaped = true
					continue
				}
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '[':
			squareDepth++
		case ']':
			squareDepth--
		case '{':
			curlyDepth++
		case '}':
			curlyDepth--
		case '=':
			if squareDepth == 0 && curlyDepth == 0 {
				return strings.TrimSpace(statement[:i]), strings.TrimSpace(statement[i+1:]), true
			}
		}
	}
	return "", "", false
}

func isTableHeader(statement string) bool {
	statement = strings.TrimSpace(statement)
	return len(statement) >= 2 && statement[0] == '[' && statement[len(statement)-1] == ']' && !strings.Contains(statement, "=")
}

func normalizeKey(key string) string {
	key = strings.TrimSpace(key)
	if value, next, err := parseQuoted(key, 0); err == nil && strings.TrimSpace(key[next:]) == "" {
		key = value
	}
	if index := strings.LastIndex(key, "."); index >= 0 {
		key = key[index+1:]
	}
	key = strings.TrimSpace(key)
	if value, next, err := parseQuoted(key, 0); err == nil && strings.TrimSpace(key[next:]) == "" {
		key = value
	}
	return key
}

func knownKey(key string) bool {
	switch key {
	case "listen_addr", "lidarr_url", "slskd_url", "download_dir", "state_path",
		"poll_interval", "search_timeout", "album_timeout", "query_interval", "retry_base", "retry_max",
		"concurrency", "maximum_peer_queue", "accepted_countries", "accepted_formats", "allowed_extensions",
		"ignored_users", "title_blacklist", "search_blacklist":
		return true
	default:
		return false
	}
}

func applyValue(cfg *Config, key, raw string) error {
	value, err := parseValue(raw)
	if err != nil {
		if isDurationKey(key) {
			if duration, durationErr := time.ParseDuration(strings.TrimSpace(raw)); durationErr == nil {
				setDuration(cfg, key, duration)
				return nil
			}
		}
		return invalidValue(key)
	}
	if isDurationKey(key) {
		duration, err := durationValue(value)
		if err != nil {
			return invalidValue(key)
		}
		setDuration(cfg, key, duration)
		return nil
	}
	switch key {
	case "listen_addr":
		value, ok := value.(string)
		if !ok {
			return invalidValue(key)
		}
		cfg.ListenAddr = value
	case "lidarr_url":
		value, ok := value.(string)
		if !ok {
			return invalidValue(key)
		}
		cfg.LidarrURL = value
	case "slskd_url":
		value, ok := value.(string)
		if !ok {
			return invalidValue(key)
		}
		cfg.SlskdURL = value
	case "download_dir":
		value, ok := value.(string)
		if !ok {
			return invalidValue(key)
		}
		cfg.DownloadDir = value
	case "state_path":
		value, ok := value.(string)
		if !ok {
			return invalidValue(key)
		}
		cfg.StatePath = value
	case "concurrency":
		value, ok := value.(int64)
		if !ok {
			return invalidValue(key)
		}
		converted := int(value)
		if int64(converted) != value {
			return invalidValue(key)
		}
		cfg.Concurrency = converted
	case "maximum_peer_queue":
		value, ok := value.(int64)
		if !ok {
			return invalidValue(key)
		}
		cfg.MaximumPeerQueue = value
	case "accepted_countries":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.AcceptedCountries = value
	case "accepted_formats":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.AcceptedFormats = value
	case "allowed_extensions":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.AllowedExtensions = value
	case "ignored_users":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.IgnoredUsers = value
	case "title_blacklist":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.TitleBlacklist = value
	case "search_blacklist":
		value, ok := value.([]string)
		if !ok {
			return invalidValue(key)
		}
		cfg.SearchBlacklist = value
	}
	return nil
}

func invalidValue(key string) error {
	return fmt.Errorf("invalid value for %s", key)
}

func isDurationKey(key string) bool {
	switch key {
	case "poll_interval", "search_timeout", "album_timeout", "query_interval", "retry_base", "retry_max":
		return true
	default:
		return false
	}
}

func setDuration(cfg *Config, key string, duration time.Duration) {
	switch key {
	case "poll_interval":
		cfg.PollInterval = duration
	case "search_timeout":
		cfg.SearchTimeout = duration
	case "album_timeout":
		cfg.AlbumTimeout = duration
	case "query_interval":
		cfg.QueryInterval = duration
	case "retry_base":
		cfg.RetryBase = duration
	case "retry_max":
		cfg.RetryMax = duration
	}
}

func durationValue(value any) (time.Duration, error) {
	text, ok := value.(string)
	if !ok {
		return 0, errInvalidTOMLValue
	}
	duration, err := time.ParseDuration(text)
	if err != nil {
		return 0, errInvalidTOMLValue
	}
	return duration, nil
}

func parseValue(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errInvalidTOMLValue
	}
	switch raw[0] {
	case '"', '\'':
		return parseString(raw)
	case '[':
		return parseStringArray(raw)
	}
	if raw == "true" {
		return true, nil
	}
	if raw == "false" {
		return false, nil
	}
	return parseInteger(raw)
}

func parseString(raw string) (string, error) {
	value, next, err := parseQuoted(raw, 0)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(raw[next:]) != "" {
		return "", errInvalidTOMLValue
	}
	return value, nil
}

func parseStringArray(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' {
		return nil, errInvalidTOMLValue
	}
	values := make([]string, 0)
	position := 1
	for {
		position = skipSpace(raw, position)
		if position >= len(raw) {
			return nil, errInvalidTOMLValue
		}
		if raw[position] == ']' {
			position++
			if strings.TrimSpace(raw[position:]) != "" {
				return nil, errInvalidTOMLValue
			}
			return values, nil
		}
		value, next, err := parseQuoted(raw, position)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
		position = skipSpace(raw, next)
		if position >= len(raw) {
			return nil, errInvalidTOMLValue
		}
		switch raw[position] {
		case ',':
			position++
		case ']':
			position++
			if strings.TrimSpace(raw[position:]) != "" {
				return nil, errInvalidTOMLValue
			}
			return values, nil
		default:
			return nil, errInvalidTOMLValue
		}
	}
}

func parseQuoted(input string, start int) (string, int, error) {
	if start >= len(input) || (input[start] != '"' && input[start] != '\'') {
		return "", start, errInvalidTOMLValue
	}
	quote := input[start]
	escaped := false
	for i := start + 1; i < len(input); i++ {
		c := input[i]
		if quote == '"' {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
		}
		if c != quote {
			continue
		}
		token := input[start : i+1]
		if quote == '\'' {
			return token[1 : len(token)-1], i + 1, nil
		}
		value, err := strconv.Unquote(token)
		if err != nil {
			return "", start, errInvalidTOMLValue
		}
		return value, i + 1, nil
	}
	return "", start, errInvalidTOMLValue
}

func parseInteger(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errInvalidTOMLValue
	}
	sign := ""
	digits := raw
	if raw[0] == '+' || raw[0] == '-' {
		sign = raw[:1]
		digits = raw[1:]
	}
	if digits == "" {
		return 0, errInvalidTOMLValue
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] == '_' {
			if i == 0 || i == len(digits)-1 || !isDecimalDigit(digits[i-1]) || !isDecimalDigit(digits[i+1]) {
				return 0, errInvalidTOMLValue
			}
			continue
		}
		if !isDecimalDigit(digits[i]) {
			return 0, errInvalidTOMLValue
		}
	}
	digits = strings.ReplaceAll(digits, "_", "")
	if len(digits) > 1 && digits[0] == '0' {
		return 0, errInvalidTOMLValue
	}
	value, err := strconv.ParseInt(sign+digits, 10, 64)
	if err != nil {
		return 0, errInvalidTOMLValue
	}
	return value, nil
}

func isDecimalDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func skipSpace(input string, position int) int {
	for position < len(input) {
		switch input[position] {
		case ' ', '\t', '\n', '\r':
			position++
		default:
			return position
		}
	}
	return position
}
