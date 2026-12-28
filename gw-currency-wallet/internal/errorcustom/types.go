package errorcustom

var (
	ErrUserAlreadyExists  = New("Username or email already exists")
	ErrUserNotFound       = New("User not found")
	ErrInvalidCredentials = New("Invalid username or password")
	ErrInvalidUsername    = New("Invalid username")
	ErrInvalidEmail       = New("Invalid email")
	ErrInvalidUserID      = New("Invalid user ID")
	ErrUnauthorized       = New("Unauthorized")
	ErrInvalidPassword    = New("Password must be between 1 and 72 bytes")

	ErrExchangeUnavailable = New("Exchange service unavailable")
	ErrExchangeTimeout     = New("Exchange request timed out")
	ErrGetExchangeRates    = New("Failed to retrieve exchange rates")

	ErrRedisRead  = New("Failed to read from Redis")
	ErrRedisWrite = New("Failed to write to Redis")
	ErrRedisClose = New("Failed to close Redis client")

	ErrKafkaClient = New("Failed to create Kafka client")
	ErrKafkaSend   = New("Failed to send Kafka message")
	ErrEventEncode = New("Failed to encode wallet event")

	ErrInvalidCurrency = New("Invalid currency")
	ErrInvalidAmount   = New("Invalid amount")
	InvalidRequestBody = New("Invalid request body")

	ErrInvalidDeposit    = New("Invalid amount or currency")
	ErrInvalidWithdrawal = New("Insufficient funds or invalid amount")
	ErrInvalidExchange   = New("Insufficient funds or invalid currencies")

	ErrDatabase          = New("Database error")
	ErrWalletNotFound    = New("Can't find wallet for such user")
	ErrInsufficientFunds = New("Not enough money for operation")
	ErrInternalServer    = New("Internal server error")
)
