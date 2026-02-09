package main
import (
	//"bufio"
	"fmt"
	"cypher/userInteraction"
	"cypher/encryption"
	// "os"
	// "strconv"
	// "strings"
)

func main(){
	fmt. Println("\nWelcome to the Cypher Tool!")
	argument1, argument2, message := userInteraction.GetInput()
	var result string
	var operation string
	var cypher string
	switch argument1{
	case true:
		operation = "Encrypted"
		switch argument2{
		case "1":
			result= encryption.Encrypt_rot13(message)
			cypher = "rot13"
		case "2":
			result = encryption.Encrypt_reverse(message)
			cypher = "reverse"
		case "3":
			result = encryption.Encrypt_even13(message)
			cypher = "even"
		default: result = ""
		}
	case false:
		operation = "Decrypted"
		switch argument2{
			case "1":
				cypher= "rot13"
				result = encryption.Decrypt_rot13(message)
			case "2":
				cypher= "reverse"
				result = encryption.Decrypt_reverse(message)
			case "3":
				cypher= "even"
				result = encryption.Decrypt_even13(message)
			default: result = ""
		}
	default: result = ""
	}
	fmt.Printf("\n%s message using %s:\n%s\n", operation, cypher, result)
}
