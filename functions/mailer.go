package myFunctions

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"gopkg.in/gomail.v2"
	"gotp/models"
	"html/template"
	"log"
)

// OtpMailFromHTMLFile sends an OTP (One-Time Password) email using an HTML template file.
// This function loads an HTML template from a file, populates it with OTP data, and sends it via email.
//
// Parameters:
//   - templatePath: Path to the HTML template file
//   - mailSubject: Subject line for the email
//   - otpCode: The one-time password code to send
//   - mailsenderaddress: Email address of the sender
//   - mailsendername: Display name of the sender
//   - user: SMTP username for authentication
//   - pw: SMTP password for authentication
//   - host: SMTP server hostname
//   - port: SMTP server port
//   - recipient: Email address of the recipient
//   - expiresAt: Expiration time/date of the OTP
//   - appName: Name of the application sending the OTP
//   - userName: Name of the user receiving the OTP
//
// Returns:
//   - bool: true if email was sent successfully, false otherwise
func OtpMailFromHTMLFile(templatePath string, mailSubject string, otpCode string, mailsenderaddress string, mailsendername string, user string, pw string, host string, port int, recipient string, expiresAt string, appName string, userName string) bool {
	// Parse the HTML template from the specified file path
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Printf("Error parsing template file %s: %v", templatePath, err)
		return false
	}

	// Create a data structure to populate the template with OTP information
	data := models.OtpTemplateData{
		OtpCode:   otpCode,   // The actual OTP code
		ExpiresAt: expiresAt, // When the OTP expires
		AppName:   appName,   // Application name for branding
		UserName:  userName,  // Recipient's name for personalization
	}

	// Execute the template with the data to generate the final HTML content
	var htmlBody bytes.Buffer
	err = tmpl.Execute(&htmlBody, data)
	if err != nil {
		log.Printf("Error executing template: %v", err)
		return false
	}

	// Send the email using the generated HTML content
	return sendEmail(htmlBody.String(), mailSubject, otpCode, mailsenderaddress, mailsendername, user, pw, host, port, recipient, expiresAt)
}

// sendEmail handles the actual email sending process using SMTP.
// This function creates and sends an email with both plain text and HTML versions.
//
// Parameters:
//   - htmlBody: The HTML content of the email
//   - mailSubject: Subject line for the email
//   - otpCode: The OTP code (used for plain text fallback)
//   - mailsenderaddress: Sender's email address
//   - mailsendername: Sender's display name
//   - user: SMTP authentication username
//   - pw: SMTP authentication password
//   - host: SMTP server hostname
//   - port: SMTP server port number
//   - recipient: Recipient's email address
//   - expiresAt: OTP expiration information
//
// Returns:
//   - bool: true if email was sent successfully, false otherwise
func sendEmail(htmlBody string, mailSubject string, otpCode string, mailsenderaddress string, mailsendername string, user string, pw string, host string, port int, recipient string, expiresAt string) bool {
	// Create a new email message
	mailMessage := gomail.NewMessage()

	// Set the sender's email address and display name
	mailMessage.SetAddressHeader("From", mailsenderaddress, mailsendername)

	// Set the recipient's email address
	mailMessage.SetHeader("To", recipient)

	// Set the email subject
	mailMessage.SetHeader("Subject", mailSubject)

	// Create a plain text version of the email as a fallback
	// This ensures compatibility with email clients that don't support HTML
	plainTextBody := fmt.Sprintf("Otp Code " + otpCode + " - expires At: " + expiresAt)
	mailMessage.SetBody("text/plain", plainTextBody)

	// Add the HTML version as an alternative to the plain text
	// Most modern email clients will prefer and display the HTML version
	mailMessage.AddAlternative("text/html", htmlBody)

	// Configure the SMTP dialer with server connection details
	dialer := gomail.Dialer{
		Host:     host,  // SMTP server address
		Port:     port,  // SMTP server port
		Username: user,  // Authentication username
		Password: pw,    // Authentication password
		SSL:      false, // Use STARTTLS instead of SSL/TLS
	}

	// Configure TLS settings to skip certificate verification
	// Note: InsecureSkipVerify should be used carefully in production
	// It's better to use proper certificate validation when possible
	dialer.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	// Attempt to send the email
	if err := dialer.DialAndSend(mailMessage); err != nil {
		// Log the error and return false if sending fails
		log.Println(err)
		return false
	}

	// Log success message and return true
	log.Println("Email Sent Successfully!")
	return true
}
