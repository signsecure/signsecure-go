package signsecure

// VERSION is the semantic version of the signsecure-go SDK. It is embedded in
// the default User-Agent header (signsecure-go/<VERSION>) sent on every request.
const VERSION = "1.0.0"

// userAgentLang is the fixed language token used to build the default
// User-Agent header. It does not change with the Go runtime version.
const userAgentLang = "go"

// defaultUserAgent is the User-Agent sent on every request unless the caller
// overrides or appends to it via WithUserAgent.
const defaultUserAgent = "signsecure-" + userAgentLang + "/" + VERSION
