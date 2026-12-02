package server

// User 用户模型
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	DailyQuota   int    `json:"daily_quota"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// PoolAccount 账号池模型
type PoolAccount struct {
	ID            int64  `json:"id"`
	IDEType       string `json:"ide_type"`
	Email         string `json:"email"`
	AccountToken  string `json:"account_token,omitempty"`
	Status        string `json:"status"`
	UsedQuota     int    `json:"used_quota"`
	TotalQuota    int    `json:"total_quota"`
	AllocatedTo   int64  `json:"allocated_to"`
	AllocateCount int    `json:"allocate_count"`
	LastAllocAt   string `json:"last_alloc_at"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// AuditLog 审计日志
type AuditLog struct {
	ID        int64  `json:"id"`
	Action    string `json:"action"`
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	IPAddr    string `json:"ip_addr"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}
