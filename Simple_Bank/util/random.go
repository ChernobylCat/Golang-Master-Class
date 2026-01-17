package util

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

/*
Normally the seed value is often set to the current time.
As rand.Seed() expect an int64 as input,
we should convert the time to unix nano
before passing it to the function.
This will make sure that every time we run the code,
the generated values will be different.
If we don’t call rand.Seed,
the random generator will behave like it is seeded by 1,
so the generated values will be the same for every run.
*/
func init() {
	rand.Seed(time.Now().UnixNano())
}

// RandomInt Generates a Random Integer Between Min & Max
func RandomInt(min, max int64) int64 {
	return min + rand.Int63n(max-min+1)
}

const alphabet = "abcdefghijklmnopqrstuvwxyz"

// RandomString Generates a Random String of Length n
func RandomString(n int) string {
	var sb strings.Builder
	k := len(alphabet)

	for i := 0; i < n; i++ {
		c := alphabet[rand.Intn(k)]
		sb.WriteByte(c)
	}

	return sb.String()
}

// RandomOwner Generates a Random Owner Name
func RandomOwner() string {
	return RandomString(6)
}

// RandomMoney Generates a Random Amount of Money
func RandomMoney() int64 {
	return RandomInt(0, 1000)
}

// RandomCurrency Generates a Random Currency Code
func RandomCurrency() string {
	currencies := []string{USD, EUR, CAD}
	n := len(currencies)
	return currencies[rand.Intn(n)]
}

// RandomEmail Generates a Random Email
func RandomEmail() string {
	return fmt.Sprintf("%s@email.com", RandomString(6))
}
