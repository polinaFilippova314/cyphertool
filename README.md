# **Cypher tool**

This project gives a user an opportunity to encrypt/decrypt his message. User is asked to choose encrypt or decrypt, after that user could choose the method of encrypting/decrypting his message and after that he could print his message and get a encrypted/decrypted result.

## **Tech stack (GO version)**

    • go1.18.1

## **Authors**

    • Polina Filippova
      
    • Azeem Ahamed Mohamed Rilwan
      
    • Pankaj Omprakash Kela

## **How to install**

Clone the repo 

git clone https://gitea.kood.tech/polinafilippova/cypher

## **Launch**

./cyphertool

## **Examples**

Select operation (1/2):
1. Encrypt.
2. Decrypt.

1

If user prints 3, it'll be a mistake and program prints out Select operation once again till the correct answer will be printed.

Select cypher (1/2):
1. ROT13.
2. Reverse.
3. Even

1

Enter the message:

**Polina2709**

    • If user prints whitespaces in the beginning and in the end of message, this whitespaces I’ll be deleted by program

Encrypted message using rot13:

**Qpmjob2709**
 
    • Numbers and other symbols stay unchanged. Program is uppercase and lowercase sensitive.





## **Explaintions**

	Encryption


		
	~Rot13 :
    
   
    This function takes an input and encrypts it using ROT13 rule. It iterates through each character:

    - If the character is an uppercase letter (A-Z), it shifts it forward by 13 positions within the alphabet, wrapping around from Z back to A (e.g., 'A' becomes 'N', 'M' becomes 'Z').

    - If the character is a lowercase letter (a-z), it does the same for the lowercase alphabet.

    -Any other characters (numbers, spaces, symbols) remain unchanged.



	~Even13 :
    
    The encryption process takes the input message and processes each character based on its position (index) in the string:


    - Even Positions (0, 2, 4, etc.): The character at the even index is encrypted using the separate function Encrypt_reverse().

    - Odd Positions (1, 3, 5, etc.): The character at the odd index is encrypted using the Encrypt_rot13() function.
	


	~Reverse :
    
    This function implements a "mirror" cypher that reverses letters in the alphabet while ignoring other characters.
    (A becomes Z, B becomes Y,)_


    -Encrypt_reverse: It swaps every letter in your message with the letter from the opposite end of the alphabet (A becomes Z, B becomes Y, M becomes N, etc.). Numbers and symbols are left alone.


    -Decrypt_reverse: It unscrambles the message by running the exact same swapping rule again, which flips the letters back to their original form.

