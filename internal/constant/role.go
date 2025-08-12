package constant

const (
	RoleTypeAdmin        = "admin"
	RoleTypeOperator     = "operator"
	RoleTypePost         = "post"
	RoleTypeNotification = "notification"

	AdminAbility = 1

	OperatorAbility = 1

	PostPublishAbility = 1
	PostWriteAbility   = 2
	PostReadAbility    = 3

	NotificationPublishAbility = 1
	NotificationWriteAbility   = 2
	NotificationReadAbility    = 3
)
