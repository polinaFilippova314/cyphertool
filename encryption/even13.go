package encryption

//apply a mix of reverse to odd position and rot13 to even position alphabet
//using predefined encryption and decryption functions for Reverse and Rot13

func Encrypt_even13(message string) string {

	var encrypt_even13 string = ""

	//so need to do rune indexing, as indexing by string returns a byte

	r := []rune(message)

	var length int = len(r)

	for i := 0; i < length; i++ {
		if i % 2 == 0 {
			encrypt_even13 += Encrypt_reverse(string(r[i]))
		} else if i % 2 != 0 {
			encrypt_even13 += Encrypt_rot13(string(r[i]))
		}
	}

	return encrypt_even13
}

func Decrypt_even13(message string) string {

	var decrypt_even13 string = ""

	//so need to do rune indexing, as indexing by string returns a byte

	r := []rune(message)

	var length int = len(r)

	for i := 0; i < length; i++ {
		if i % 2 == 0 {
			decrypt_even13 += Decrypt_reverse(string(r[i]))
		} else if i % 2 != 0 {
			decrypt_even13 += Decrypt_rot13(string(r[i]))
		}
	}

	return decrypt_even13
}
