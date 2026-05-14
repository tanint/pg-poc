package service

import "fmt"

func parseInt64(s string) int64 {
	var n int64
	fmt.Sscanf(s, "%d", &n)
	return n
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
