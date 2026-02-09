package userInteraction
import (
	"fmt"
	"bufio"
	"os"
	"strings"
)
func GetInput() (bool, string, string){
	var arg1 bool = false
	var x string
	var arg2 string
	var message string
	for (x!="1" && x!="2"){
		fmt.Println("\nSelect operation (1/2):\n1. Encrypt.\n2. Decrypt.")
		fmt.Scan(&x)
	}
	for arg2!="1" && arg2!="2" && arg2!="3"{
		fmt.Println("\nSelect cypher (1/2):\n1. ROT13.\n2. Reverse.\n3. Even")
		fmt.Scan(&arg2)
	}
	for message==""{
		fmt.Println("\nEnter the message:")
		reader:= bufio.NewReader(os.Stdin)
		message, _ = reader.ReadString('\n')
		message = strings.TrimSpace(message)
	}
	if x=="1"{
		arg1=true
	}
	return arg1, arg2, message
}