package security

import (
	"DotConnect/config"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

func getEncryptionKey() ([]byte, error) {

	key := config.GetString("AES_ENCRYPTION_KEY")
	if key == ""{
		return nil,fmt.Errorf("no encryption key")
	}
	ENCRYPTION_KEY,err := hex.DecodeString(key) 
	if err!= nil{
		return nil,err
	}
	if len(ENCRYPTION_KEY)!=32{
		return nil, fmt.Errorf("encryption key must be 32 bytes")
	}
	return ENCRYPTION_KEY,nil

}

func Encryption(content string) (string,error){

	key,err := getEncryptionKey()
	if err != nil{
		return "",err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "",fmt.Errorf("error creating aes block cipher %w", err)
	}
	// Use GCM For enhanced security
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "",fmt.Errorf("error setting gcm mode %w", err)
	}
	// Generate a NONCE
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "",fmt.Errorf("error generating the nonce %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(content), nil)
	// Convert the ciphertext to hexadecimal
	enc := hex.EncodeToString(ciphertext)
	return enc,nil
}
func Decryption(econtent string) (string,error) {

	key,err := getEncryptionKey()
	if err != nil{
		return "",err
	}

	decodedCipherText, err := hex.DecodeString(econtent)
	if err != nil {
		return "",fmt.Errorf("error decoding hex %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "",fmt.Errorf("error creating aes block cipher %w", err)
	}
	// Use GCM For enhanced security
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "",fmt.Errorf("error setting gcm mode %w", err)
	}
	decryptedData, err := gcm.Open(nil, decodedCipherText[:gcm.NonceSize()], decodedCipherText[gcm.NonceSize():], nil)
	if err != nil {
		return "",fmt.Errorf("error decrypting data %w", err)
	}
	return string(decryptedData),nil
}