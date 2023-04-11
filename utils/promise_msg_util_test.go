package utils

import (
	"fmt"
	"testing"
)

func TestConvertPromiseMsg(t *testing.T) {
	content := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"123 123"}]}]}`
	result := ConvertPromiseMsg(content)
	fmt.Println(result)
}
