package chess

import (
	"fmt"
	"sync"
)

var logMutex sync.Mutex

func WriteLog(message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	fmt.Println(message)
}
