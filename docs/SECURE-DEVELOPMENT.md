# Secure Development Guidelines

> Security best practices for Python development in the MOTIF project, aligned with NIST SP 800-53 and DISA STIG requirements.

## Input Validation (STIG V-220631, NIST SI-10)

All user inputs must be validated using a whitelist approach before processing.

### Python

```python
import re
from typing import Optional

def validate_input(value: str, pattern: str, max_length: int = 255) -> bool:
    if not value or len(value) > max_length:
        return False
    return bool(re.match(pattern, value))

def validate_email(email: str) -> bool:
    if not email or len(email) > 255:
        return False
    return bool(re.match(r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$', email))

def validate_username(username: str) -> bool:
    if not username or len(username) < 3 or len(username) > 32:
        return False
    return bool(re.match(r'^[a-zA-Z0-9_-]+$', username))
```

## Input Sanitization (STIG V-220632, NIST SI-10)

Remove dangerous characters and use parameterized queries for all database operations.

```python
import re

def sanitize_string(user_input: str, max_length: int = 255) -> Optional[str]:
    if not user_input or len(user_input) > max_length:
        return None
    sanitized = re.sub(r'[<>"\';&|`$()]', '', user_input.strip())
    sanitized = sanitized.replace('\x00', '')
    return sanitized if sanitized else None
```

### Parameterized Queries

```python
# CORRECT - Parameterized query
cursor.execute("SELECT * FROM users WHERE id = %s", (user_id,))

# CORRECT - ORM
User.query.filter_by(id=user_id).first()

# WRONG - SQL injection vulnerable
cursor.execute(f"SELECT * FROM users WHERE id = {user_id}")
```

## Authentication (STIG V-220629, NIST IA-2, IA-5)

### Password Requirements

- Minimum 14 characters
- Must include: uppercase, lowercase, digit, special character
- Hash with bcrypt (12 rounds minimum)
- Never store plaintext passwords

### Account Lockout

- Lock account after 5 failed login attempts
- 15-minute lockout duration
- Log all failed attempts with IP address

### Password Hashing

```python
import bcrypt

def hash_password(password: str) -> str:
    return bcrypt.hashpw(password.encode(), bcrypt.gensalt(rounds=12)).decode()

def verify_password(password: str, hashed: str) -> bool:
    return bcrypt.checkpw(password.encode(), hashed.encode())
```

### Password Validation

```python
import re

MIN_PASSWORD_LENGTH = 14

def validate_password(password: str) -> tuple[bool, str]:
    if len(password) < MIN_PASSWORD_LENGTH:
        return False, f"Password must be at least {MIN_PASSWORD_LENGTH} characters"
    if not any(c.isupper() for c in password):
        return False, "Password must contain at least one uppercase letter"
    if not any(c.islower() for c in password):
        return False, "Password must contain at least one lowercase letter"
    if not any(c.isdigit() for c in password):
        return False, "Password must contain at least one digit"
    if not any(c in "!@#$%^&*()_+-=[]{}|;:,.<>?" for c in password):
        return False, "Password must contain at least one special character"
    return True, ""
```

## Session Management (STIG V-220630, NIST AC-12)

- Session timeout: 15 minutes of inactivity
- Bind sessions to originating IP address
- Regenerate session ID after authentication
- Secure cookie flags: `Secure`, `HttpOnly`, `SameSite=Strict`

### Flask Configuration

```python
app.config['SESSION_COOKIE_SECURE'] = True
app.config['SESSION_COOKIE_HTTPONLY'] = True
app.config['SESSION_COOKIE_SAMESITE'] = 'Strict'
app.config['PERMANENT_SESSION_LIFETIME'] = timedelta(minutes=15)
```

## Encryption (STIG V-220633, V-220634, NIST SC-8, SC-28)

- **At rest**: AES-256 for all sensitive data
- **In transit**: TLS 1.2+ required for all communications
- **Key management**: Store encryption keys in environment variables, never in code
- **Disabled protocols**: SSLv2, SSLv3, TLS 1.0, TLS 1.1

## Audit Logging (STIG V-220635, NIST AU-2, AU-3)

Log the following events in structured JSON format:

| Event | When to Log |
|-------|------------|
| `authentication_success` | User successfully authenticates |
| `authentication_failure` | Authentication attempt fails |
| `account_lockout` | Account locked due to failed attempts |
| `authorization_failure` | Access denied to resource |
| `data_access` | Sensitive data read |
| `data_modification` | Data created, updated, or deleted |
| `admin_action` | Privileged operation performed |
| `security_violation` | Security rule violated |

### Required Log Fields

```json
{
    "timestamp": "2026-01-11T19:30:00Z",
    "event_type": "authentication_failure",
    "severity": "WARNING",
    "user_id": "anonymous",
    "ip_address": "192.168.1.1",
    "outcome": "failure",
    "details": {
        "username": "john.doe",
        "reason": "invalid_password"
    }
}
```

### Python Logging

```python
import json
import logging
from datetime import datetime

def audit_log(event_type: str, user_id: str, ip: str, details: dict = None):
    entry = {
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "event": event_type,
        "user_id": user_id or "anonymous",
        "ip_address": ip,
        "details": details or {}
    }
    logging.getLogger("audit").info(json.dumps(entry))
```

## Security Headers (STIG V-220641, NIST SI-11)

All HTTP responses must include:

| Header | Value | Purpose |
|--------|-------|---------|
| `Strict-Transport-Security` | `max-age=31536000; includeSubDomains` | Force HTTPS |
| `X-Frame-Options` | `DENY` | Prevent clickjacking |
| `X-Content-Type-Options` | `nosniff` | Prevent MIME sniffing |
| `X-XSS-Protection` | `1; mode=block` | Enable XSS filter |
| `Content-Security-Policy` | `default-src 'self'` | Restrict resource loading |

### Flask Security Headers

```python
@app.after_request
def add_security_headers(response):
    response.headers['Strict-Transport-Security'] = 'max-age=31536000; includeSubDomains'
    response.headers['X-Frame-Options'] = 'DENY'
    response.headers['X-Content-Type-Options'] = 'nosniff'
    response.headers['X-XSS-Protection'] = '1; mode=block'
    response.headers['Content-Security-Policy'] = "default-src 'self'"
    return response
```

## Error Handling (STIG V-220641, NIST SI-11)

- Return generic error messages to users
- Log detailed errors internally with stack traces
- Never expose internal implementation details

```python
try:
    result = process_data(data)
    return jsonify({"status": "ok", "data": result})
except Exception as e:
    logger.error(f"Processing error: {e}", exc_info=True)
    return jsonify({"error": "An error occurred"}), 500
```

## Secrets Management

- Never hardcode secrets, API keys, or credentials in source code
- Use environment variables: `os.environ.get('SECRET_KEY')`
- Add sensitive files to `.gitignore`
- Rotate secrets regularly

## References

- [NIST SP 800-53 Rev 5](https://csrc.nist.gov/publications/detail/sp/800-53/rev-5/final)
- [NIST SP 800-207 Zero Trust Architecture](https://csrc.nist.gov/publications/detail/sp/800-207/final)
- [DISA STIGs](https://public.cyber.mil/stigs/)
- [OWASP Secure Coding Practices](https://owasp.org/www-project-secure-coding-practices-quick-reference-guide/)
- [Federal Security Compliance Framework](https://github.com/COG-GTM/fedreral_security_comliance)
