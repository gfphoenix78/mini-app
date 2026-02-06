package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateMemberNo() string {
	now := time.Now()
	random := rand.Intn(10000)
	return fmt.Sprintf("M%s%04d", now.Format("20060102"), random)
}
