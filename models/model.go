package models

type ConfParams struct {
	Mailsenderaddress string `yaml:"mailsenderaddress"`
	Mailsendername    string `yaml:"mailsendername"`
	Mailhost          string `yaml:"mailhost"`
	Mailport          int    `yaml:"mailport"`
	Mailsubjectok     string `yaml:"mailsubjectok"`
	MailUser          string `yaml:"mailUser"`
	MailPw            string `yaml:"mailPw"`
	Host              string `yaml:"host"`
	Port              string `yaml:"port"`
	CodeLenght        int    `yaml:"codeLenght"`
	Seconds           int    `yaml:"seconds"`
	AppSecret         string `yaml:"appSecret"`
	HashIterations    uint32 `yaml:"hashIterations"`
	HashMemory        uint32 `yaml:"hashMemory"`
	HashThreads       uint8  `yaml:"hashThreads"`
	HashKeyLen        uint32 `yaml:"hashKeyLen"`
	HtmlTemplate      string `yaml:"htmlTemplate"`
	ApplicationName   string `yaml:"applicationName"`
	AppUser           string `yaml:"appUser"`
}

// TOTPResponse is the structure for API responses
type TOTPResponse struct {
	Email     string `json:"email"`
	ExpiresAt string `json:"expires_at"`
}

// TOTPVerifyRequest is the structure for verification requests
type TOTPVerifyRequest struct {
	Email    string `json:"email"`
	TOTPCode string `json:"totp_code"`
}

// TOTPVerifyResponse is the structure for verification responses
type TOTPVerifyResponse struct {
	Valid  bool   `json:"valid"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

// ErrorResponse is the structure for API error responses
type ErrorResponse struct {
	Error string `json:"error"`
}

type OtpTemplateData struct {
	OtpCode   string
	ExpiresAt string
	AppName   string
	UserName  string // Additional field you might want
}
