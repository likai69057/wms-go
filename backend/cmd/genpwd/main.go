package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := "123456"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("Hash: %s\n", string(hash))
	fmt.Println("\nSQL to insert admin user:")
	fmt.Printf("INSERT INTO users (username, password, name, phone, status, created_at, updated_at) VALUES ('admin', '%s', '管理员', '13800138000', 1, NOW(), NOW());\n", string(hash))
}
