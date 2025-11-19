package shared

import "time"

const safetyMargin = 10 * time.Second

func CheckExpiration(createdAt time.Time, expiresIn int) bool {
	expirationTime := createdAt.Add(time.Duration(expiresIn) * time.Second)
	return time.Now().After(expirationTime.Add(-safetyMargin))
}
