package common

import "errors"

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

const length = 62

func EncodeBase62(number int) string {
	if number == 0 {
		return string(base62Chars[0])
	}
	result := ""
	for number > 0 {
		key := number % length
		char := base62Chars[key]
		result = string(char) + result

		number /= length
	}
	return result
}

func DecodeBase62(encoded string) (int, error) {
	result := 0
	for _, char := range encoded {
		result *= length
		if char >= '0' && char <= '9' {
			result += int(char - '0')
		} else if char >= 'a' && char <= 'z' {
			result += int(char-'a') + 10
		} else if char >= 'A' && char <= 'Z' {
			result += int(char-'A') + 36
		} else {
			return 0, errors.New("invalid character" + string(char))
		}
	}
	return result, nil
}
