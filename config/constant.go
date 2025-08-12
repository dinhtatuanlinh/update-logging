package config

const (
	Api                     = "apiID"
	BlacklistPrefix         = "blacklist:"
	AuthorizationPayloadKey = "authorization_payload"
	Operator                = "operator"
)

const (
	ApiID      = "api_id"
	XRequestID = "X-Request-ID"
	XOperator  = "x-operator"
	XRole      = "x-role"
)

const (
	OperatorStatusActive   = "active"
	OperatorStatusInactive = "in_active"
)

var APIMap = map[string]interface{}{
	"bff000000": struct{}{},
	"bff000001": struct{}{},
	"bff000002": struct{}{},
	"bff000003": struct{}{},
}
