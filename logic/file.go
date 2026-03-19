package logic

import (
	"os"
)

func ReadFile(fileName string) (string, error) {
	fileContent, err := os.ReadFile(fileName)
	if err != nil {
		return "", err
	}

	return string(fileContent), nil

}
