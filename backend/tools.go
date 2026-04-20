//go:build tools
// +build tools

package tools

// This file ensures core dependencies remain in go.mod even before they are
// used in application code. They will be imported properly as features are
// implemented.
import (
	_ "github.com/golang-jwt/jwt/v5"
	_ "github.com/gorilla/websocket"
	_ "golang.org/x/crypto/bcrypt"
	_ "gorm.io/driver/mysql"
	_ "gorm.io/gorm"
)
