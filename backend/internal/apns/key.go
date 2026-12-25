package apns

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"regexp"
	"strings"
)

// Key es una llave de APNs: el .p8 que se descarga una sola vez del portal de Apple, y su identificador.
type Key struct {
	ID      string
	private *ecdsa.PrivateKey
}

var identifier = regexp.MustCompile(`^[A-Z0-9]{10}$`)

// ValidIdentifier dice si tiene el formato de un Key ID o un Team ID: 10 letras mayúsculas o números.
func ValidIdentifier(id string) bool { return identifier.MatchString(id) }

// ParseKey lee el .p8 en base64, en una sola línea. Los errores no muestran nada de la llave.
func ParseKey(id, encoded string) (Key, error) {
	if !ValidIdentifier(id) {
		return Key{}, errors.New("el identificador de la llave tiene que tener 10 letras mayúsculas o números")
	}
	text, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return Key{}, errors.New("la llave no está en base64 de una sola línea")
	}
	block, _ := pem.Decode(text)
	if block == nil {
		return Key{}, errors.New("la llave no es un archivo .p8")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return Key{}, errors.New("la llave no es un .p8 válido")
	}
	private, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || private.Curve != elliptic.P256() {
		return Key{}, errors.New("la llave no es de APNs (tiene que ser ECDSA P-256)")
	}
	return Key{ID: id, private: private}, nil
}
