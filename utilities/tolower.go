package utilities

func ToLower(s string) string {
    var result string
    for _, char := range s {
        if char >= 'A' && char <= 'Z' {
            char += 32
        }
        result += string(char)
    }
    return result
}
