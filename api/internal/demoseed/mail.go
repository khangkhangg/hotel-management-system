// Package demoseed fills a hotel with sample data: the browser tests' hotel and the public demo hotel.
package demoseed

// MailDomain ends every sample team member's email address.
var MailDomain = "hotel.com"

func staffMail(name string) string { return name + "@" + MailDomain }
