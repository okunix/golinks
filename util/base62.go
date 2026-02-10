package util

import (
	"fmt"
	"math"
	"sort"
)

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func EncodeBase62(n int64) (s string) {
	l := int64(len(base62Alphabet))
	for n > 0 {
		s = string(base62Alphabet[n%l]) + s
		n /= l
	}
	return
}

func DecodeBase62(s string) (n int64, err error) {
	charset := base62Alphabet
	for k, v := range s {
		index := sort.Search(len(charset), func(i int) bool {
			return charset[i] >= byte(v)
		})
		if index < len(charset) && charset[index] == byte(v) {
			n += int64(index) * int64(math.Pow(float64(len(charset)), float64(len(s)-k-1)))
			continue
		}
		return 0, fmt.Errorf("'%c' not found in the alphabet\n", v)
	}
	return
}
