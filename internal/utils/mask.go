package utils

import "regexp"

// MaskPhone masks the middle digits of a phone number: 081234567890 -> 0812****7890
func MaskPhone(phone string) string {
    if phone == "" {
        return ""
    }
    // Keep first 4 and last 4 digits, mask the rest
    re := regexp.MustCompile(`^(.{4})(.*)(.{4})$`)
    if !re.MatchString(phone) {
        return phone
    }
    parts := re.FindStringSubmatch(phone)
    if len(parts) != 4 {
        return phone
    }
    maskedMiddle := ""
    for i := 0; i < len(parts[2]); i++ {
        maskedMiddle += "*"
    }
    return parts[1] + maskedMiddle + parts[3]
}
