# GOTP - Time-based One-Time Password API

A secure Go-based REST API service for generating and verifying Time-based One-Time Passwords (TOTP) with email delivery functionality.

## 🔐 Features

- **TOTP Generation**: Creates secure time-based one-time passwords
- **Email Delivery**: Sends OTP codes via SMTP with HTML templates
- **Cryptographic Security**: Uses Argon2id key derivation and SHA-256 hashing
- **Email-based Secrets**: Derives unique secrets from user email addresses
- **REST API**: Clean HTTP endpoints for integration
- **Configurable**: YAML-based configuration system
- **Logging**: Request logging middleware for monitoring

## 🏗️ Architecture

The application consists of three main components:

1. **Main Server** (`main.go`): HTTP server with routing and configuration management
2. **TOTP Functions** (`functions/totp.go`): Core TOTP generation and verification logic
3. **Email Functions** (`functions/email.go`): Email delivery with HTML templates

### Security Model

- **Email-to-Secret Derivation**: Email addresses are hashed using SHA-256 and processed through Argon2id key derivation
- **Application-Specific Salts**: Each application instance uses unique secrets to prevent cross-application attacks
- **Time-based Expiration**: TOTP codes expire after configurable time windows (default: 30 seconds)
- **Memory-Hard Key Derivation**: Argon2id provides resistance against GPU-based attacks

## 📋 Prerequisites

- Go 1.19 or higher
- SMTP server access for email delivery
- Port availability for HTTP service

## 🚀 Installation

1. **Clone the repository**:
```bash
git clone <repository-url>
cd gotp
```

2. **Install dependencies**:
```bash
go mod tidy
```

3. **Create configuration directory**:
```bash
mkdir conf
```

4. **Create configuration file** (`conf/conf.yaml`):
```yaml
# Server Configuration
port: "8080"

# SMTP Configuration
mailhost: "smtp.gmail.com"
mailport: 587
mailuser: "your-email@gmail.com"
mailpw: "your-app-password"
mailsenderaddress: "your-email@gmail.com"
mailsubjectok: "Your OTP Code"

# TOTP Configuration
codelength: 6
seconds: 30

# Argon2 Configuration
hashiterations: 3
hashmemory: 64000
hashthreads: 4
hashkeylen: 32

# Application Secret (change this!)
appsecret: "your-super-secret-application-key"
```

5. **Create HTML email template** (`conf/otp-email.html`):
```html
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Your OTP Code</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h2>Hello {{.UserName}},</h2>
        <p>Your one-time password for {{.AppName}} is:</p>
        <div style="font-size: 24px; font-weight: bold; color: #007bff; margin: 20px 0;">
            {{.OtpCode}}
        </div>
        <p>This code will expire at: {{.ExpiresAt}}</p>
        <p>If you didn't request this code, please ignore this email.</p>
    </div>
</body>
</html>
```

6. **Build and run**:
```bash
go build -o gotp
./gotp
```

## 🔌 API Endpoints

### Generate TOTP Code

**Endpoint**: `GET /api/totp/generate`

**Parameters**:
- `email` (query parameter, required): User's email address

**Response**:
```json
{
  "email": "user@example.com",
  "expires_at": "2024-01-15T14:30:30Z"
}
```

**Example**:
```bash
curl "http://localhost:8080/api/totp/generate?email=user@example.com"
```

### Verify TOTP Code

**Endpoint**: `POST /api/totp/verify`

**Request Body**:
```json
{
  "email": "user@example.com",
  "totp_code": "123456"
}
```

**Response**:
```json
{
  "valid": true,
  "email": "user@example.com",
  "status": "valid"
}
```

**Example**:
```bash
curl -X POST http://localhost:8080/api/totp/verify \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","totp_code":"123456"}'
```

## 🔧 Configuration

### TOTP Parameters

| Parameter | Description | Default | Range |
|-----------|-------------|---------|-------|
| `codelength` | Length of generated codes | 6 | 4-8 |
| `seconds` | Time window duration | 30 | 15-300 |

### Argon2id Parameters

| Parameter | Description | Default | Recommended |
|-----------|-------------|---------|-------------|
| `hashiterations` | Time cost (iterations) | 3 | 3-5 |
| `hashmemory` | Memory cost (KiB) | 64000 | 64MB+ |
| `hashthreads` | Parallelism | 4 | 1-8 |
| `hashkeylen` | Output key length | 32 | 32 |

### SMTP Configuration

Configure your SMTP settings based on your email provider:

**Gmail**:
- Host: `smtp.gmail.com`
- Port: `587`
- Use App Passwords (not regular password)

**Outlook/Hotmail**:
- Host: `smtp-mail.outlook.com`
- Port: `587`

## 🛡️ Security Considerations

1. **Application Secret**: Change the default `appsecret` in production
2. **SMTP Credentials**: Use app-specific passwords, not account passwords
3. **TLS Configuration**: The application uses `InsecureSkipVerify` - configure proper certificates in production
4. **Rate Limiting**: Consider implementing rate limiting for the generation endpoint
5. **Input Validation**: Validate email addresses before processing
6. **Logging**: Avoid logging sensitive information (codes, secrets)

## 📁 Project Structure

```
gotp/
├── main.go                 # Application entry point and HTTP server
├── functions/
│   ├── totp.go            # TOTP generation and verification logic
│   └── email.go           # Email sending functionality
├── models/
│   └── models.go          # Data structures and configuration
├── conf/
│   ├── conf.yaml          # Application configuration
│   └── otp-email.html     # Email template
├── go.mod                 # Go module dependencies
├── go.sum                 # Dependency checksums
└── README.md              # This file
```

## 🧪 Testing

### Manual Testing

1. **Start the server**:
```bash
go run main.go
```

2. **Generate a code**:
```bash
curl "http://localhost:8080/api/totp/generate?email=test@example.com"
```

3. **Check your email** for the OTP code

4. **Verify the code**:
```bash
curl -X POST http://localhost:8080/api/totp/verify \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","totp_code":"123456"}'
```

### Unit Testing

```bash
go test ./...
```

## 🚀 Deployment

### Docker Deployment

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o gotp

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/gotp .
COPY --from=builder /app/conf ./conf
EXPOSE 8080
CMD ["./gotp"]
```

Build and run:
```bash
docker build -t gotp .
docker run -p 8080:8080 gotp
```

### Production Considerations

- Use environment variables for sensitive configuration
- Implement proper TLS certificate validation
- Add health check endpoints
- Set up monitoring and alerting
- Configure log rotation
- Implement graceful shutdown

## 📚 Dependencies

- **[gorilla/mux](https://github.com/gorilla/mux)**: HTTP routing
- **[zesik/otp](https://github.com/zesik/otp)**: TOTP implementation
- **[golang.org/x/crypto](https://golang.org/x/crypto)**: Argon2 key derivation
- **[gopkg.in/gomail.v2](https://gopkg.in/gomail.v2)**: Email sending
- **[gopkg.in/yaml.v2](https://gopkg.in/yaml.v2)**: YAML configuration parsing

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you encounter any issues or have questions:

1. Check the [Issues](https://github.com/yourusername/gotp/issues) page
2. Create a new issue with detailed information
3. Include logs and configuration (sanitized of secrets)

## 📝 TODO & Roadmap

### Planned Improvements

#### 🏢 Multi-Application Support
- [ ] **Application-specific configurations**: Support multiple applications with different TOTP settings, email templates, and branding
- [ ] **Template management system**: Dynamic HTML template selection based on application context
- [ ] **API key authentication**: Implement application-specific API keys for secure multi-tenant usage
- [ ] **Application isolation**: Ensure complete separation between different application contexts

#### 🗄️ Database Integration
- [ ] **Configuration storage**: Add option to store configuration in database (MariaDB/PostgreSQL) instead of YAML files
- [ ] **Template storage**: Store email templates in database with versioning support
- [ ] **Application management**: Database-driven application registration and management
- [ ] **Migration system**: Database schema migration tools for easy updates

#### 🚦 Rate Limiting & Security
- [ ] **Email rate limiting**: Implement configurable limits for OTP requests per email address (per minute/hour/day)
- [ ] **IP-based rate limiting**: Prevent abuse from specific IP addresses
- [ ] **Suspicious activity detection**: Monitor and flag unusual patterns
- [ ] **Blacklist/whitelist**: Email domain and address filtering capabilities

#### 🔒 HTTPS & Security Enhancements
- [ ] **TLS/HTTPS support**: Built-in HTTPS server with proper certificate handling
- [ ] **Certificate management**: Auto-renewal support for Let's Encrypt certificates
- [ ] **Security headers**: Implement comprehensive security headers (HSTS, CSP, etc.)
- [ ] **CORS configuration**: Configurable Cross-Origin Resource Sharing settings

#### 🔧 Additional Suggested Improvements

##### Performance & Scalability
- [ ] **Caching layer**: Redis/Memcached integration for session and configuration caching
- [ ] **Connection pooling**: Optimize database and SMTP connection management
- [ ] **Horizontal scaling**: Support for load balancing across multiple instances
- [ ] **Metrics collection**: Prometheus/Grafana integration for monitoring

##### Operational Excellence
- [ ] **Health checks**: Comprehensive health check endpoints for load balancers
- [ ] **Graceful shutdown**: Proper cleanup of resources during application termination
- [ ] **Configuration validation**: Startup validation of all configuration parameters
- [ ] **Hot configuration reload**: Update settings without restarting the service

##### Security & Compliance
- [ ] **Audit logging**: Comprehensive logging of all security-relevant events
- [ ] **Input sanitization**: Enhanced validation and sanitization of all inputs
- [ ] **Secret management**: Integration with HashiCorp Vault or similar secret stores
- [ ] **GDPR compliance**: Data retention policies and user data management

##### User Experience
- [ ] **Webhook support**: Notify external systems of OTP events
- [ ] **Multiple delivery channels**: SMS, push notifications alongside email
- [ ] **Internationalization**: Multi-language support for email templates
- [ ] **Custom branding**: Logo and styling customization per application

##### Developer Experience
- [ ] **OpenAPI/Swagger**: Auto-generated API documentation
- [ ] **SDK generation**: Client libraries for popular programming languages
- [ ] **Docker Compose**: Complete development environment setup
- [ ] **Integration tests**: Comprehensive test suite with real SMTP testing

##### Monitoring & Analytics
- [ ] **Usage analytics**: Track OTP generation/verification patterns
- [ ] **Performance metrics**: Response times, error rates, throughput monitoring
- [ ] **Alerting system**: Automated alerts for failures and anomalies
- [ ] **Dashboard**: Real-time operational dashboard

### Implementation Priority

**Phase 1** (Core Enhancements):
1. Rate limiting implementation
2. HTTPS support with proper TLS configuration
3. Multi-application architecture design
4. Database configuration option

**Phase 2** (Scalability):
1. Template management system
2. Caching layer integration
3. Enhanced security features
4. Operational monitoring

**Phase 3** (Advanced Features):
1. Multiple delivery channels
2. Webhook system
3. Advanced analytics
4. SDK development

### Contributing to TODO Items

We welcome contributions for any of these planned improvements! Please:

1. **Check existing issues**: Look for related GitHub issues before starting
2. **Create feature discussions**: Open an issue to discuss implementation approach
3. **Follow coding standards**: Maintain consistency with existing codebase
4. **Add comprehensive tests**: Include unit and integration tests
5. **Update documentation**: Keep README and code comments current

## 🔄 Changelog

### v1.0.0
- Initial release
- TOTP generation and verification
- Email delivery with HTML templates
- YAML configuration system
- Basic HTTP API with logging middleware