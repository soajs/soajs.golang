package soajsgo

import "encoding/json"

// UnmarshalJSON reads each field of the oauth settings that has the expected type and leaves the
// others zero. It never answers an error, so an environment whose oauth block holds other types
// (a lifetime as a string, grants as one string) still loads its registry; only the oauth
// service reads these values.
func (o *ServiceConfigOAuth) UnmarshalJSON(b []byte) error {
	*o = ServiceConfigOAuth{}
	var raw map[string]json.RawMessage
	if json.Unmarshal(b, &raw) != nil {
		return nil
	}
	var grants []string
	if json.Unmarshal(raw["grants"], &grants) == nil {
		o.Grants = grants
	}
	var debug bool
	if json.Unmarshal(raw["debug"], &debug) == nil {
		o.Debug = debug
	}
	var n float64
	if json.Unmarshal(raw["accessTokenLifetime"], &n) == nil {
		o.AccessTokenLifetime = n
	}
	n = 0
	if json.Unmarshal(raw["refreshTokenLifetime"], &n) == nil {
		o.RefreshTokenLifetime = n
	}
	return nil
}
