package user_api_serv

import (
	"fmt"
	"testing"
)

func TestGetAccountType(t *testing.T) {
	accountType := getAccountType("abc@abc.com")
	fmt.Println(accountType)
	accountType = getAccountType("13823497265")
	fmt.Println(accountType)
	accountType = getAccountType("13823412397265")
	fmt.Println(accountType)
}
