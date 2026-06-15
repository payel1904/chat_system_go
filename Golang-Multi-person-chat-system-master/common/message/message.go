package message

// Define some message types
const (
	LoginMessageType     = "LoginMessage"
	LoginResultType      = "LoginResultType"
	RegisterMessageType  = "RegisterMessageType"
	RegisterResultType   = "RegisterResultType"
	NotifyUserStatusType = "NotifyUserStatus"
	SmsMessageType       = "SmsMessageType"
	SmsResultType        = "SmsResultType"
	SmsRecordType        = "SmsRecordType"
	SmsRecodeResultType  = "SmsRecodeResultType"
)

const (
	UserOnline = iota
	UserOffline
)

type (
	Message struct {
		Type string `json:"type"` // Message type
		Data string `json:"data"` // Message content
	}

	LoginMessage struct {
		UserId   int    `json:"user_id"`   // User id
		UserPwd  string `json:"user_pwd"`  // User password
		UserName string `json:"user_name"` // User name
	}

	LoginResult struct {
		Code  int    `json:"code"`            // Return status code: 200 success, 444 not registered
		Error string `json:"error"`           // Error message
		Users []User `json:"users,omitempty"` // Stores all online users
	}

	RegisterMessage struct {
		UserId   int    `json:"user_id,omitempty"`
		UserPwd  string `json:"user_pwd,omitempty"`
		UserName string `json:"user_name,omitempty"`
	}

	RegisterResult struct {
		Code  int    `json:"code,omitempty"`  // Return status code: 200 success, 444 already registered
		Error string `json:"error,omitempty"` // Error message
	}

	User struct {
		UserId   int    `json:"user_id,omitempty"`   // User id
		UserName string `json:"user_name,omitempty"` // User name
		Status   int    `json:"status,omitempty"`    // User status
	}

	SmsMessage struct {
		Content string        `json:"content,omitempty"` // Content
		User    `json:"user"` // User information
	}

	SmsRecord struct {
		Records []SmsMessage
	}
)
