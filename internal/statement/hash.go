package statement

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// IdentityHash — sha256(accountID|date|documentNumber), hex-encoded. Разделитель
// "|" и фиксированный формат даты (2006-01-02) исключают коллизии конкатенации
// (например accountID=1,doc="23" против accountID=12,doc="3").
func IdentityHash(accountID int, date time.Time, documentNumber string) string {
	raw := fmt.Sprintf("%d|%s|%s", accountID, date.Format("2006-01-02"), documentNumber)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
