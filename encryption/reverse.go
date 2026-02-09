package encryption

func Encrypt_reverse(message string) string {

    encrypt_msg := ""

    r := []rune(message)

    length := len(r)

    for i := 0; i < length; i++ {
	if int(r[i]) >= 65 && int(r[i]) <= 90 {

    		encrypt_msg += string('A' + 'Z' - r[i])

    	} else if int(r[i]) >= 97 && int(r[i]) <= 122 {

    		encrypt_msg += string('a' + 'z' - r[i])
    	} else{
			encrypt_msg+=string(r[i])
		}

     }

     return encrypt_msg

	}

func Decrypt_reverse(message string) string{
	decrypt_msg := Encrypt_reverse(message)

     return decrypt_msg
}
