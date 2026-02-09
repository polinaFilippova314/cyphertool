package encryption
import (
	
)
func Encrypt_rot13(str string) string{
	var result string
	for i:=0; i<len(str); i++{
		x:=rune(str[i])
		if 'A'<=x && x<='Z'{
			result+= string('A'+(rune(str[i])-'A'+rune(13))%26)
		} else if 'a'<=x && x<='z'{
			result+= string('a'+(rune(str[i])-'a'+rune(13))%26)
		} else {
		result += string(str[i])
		}
	}
	return result
}
func Decrypt_rot13(str string) string{
	var result string
	for i:=0; i<len(str); i++{
		x:=rune(str[i])
		if 'A'<=x && x<='Z'{
			result+= string('A'+(rune(str[i])-'A'+rune(13))%26)
		} else if 'a'<=x && x<='z'{
			result+= string('a'+(rune(str[i])-'a'+rune(13))%26)
		} else {
		result += string(str[i])
		}
	}
	return result
}
