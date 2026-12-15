package internal

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/auyer/steganography"
)

// EncodeImage embeds message bytes into a carrier image and writes the result to outputPath.
// Supports PNG, JPEG, GIF as input; output is always PNG.
func EncodeImage(carrierPath, outputPath string, message []byte) error {
	carrier, err := loadImage(carrierPath)
	if err != nil {
		return fmt.Errorf("load carrier: %w", err)
	}
	maxSize := steganography.MaxEncodeSize(carrier)
	if uint32(len(message)) > maxSize {
		return fmt.Errorf("message too large: %d bytes exceeds capacity %d", len(message), maxSize)
	}
	var buf bytes.Buffer
	if err := steganography.Encode(&buf, carrier, message); err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	return os.WriteFile(outputPath, buf.Bytes(), 0600)
}

// DecodeImage extracts the hidden message from a stego image.
func DecodeImage(stegoPath string) ([]byte, error) {
	img, err := loadImage(stegoPath)
	if err != nil {
		return nil, fmt.Errorf("load stego image: %w", err)
	}
	msgLen := steganography.GetMessageSizeFromImage(img)
	if msgLen == 0 {
		return nil, fmt.Errorf("no message found in image")
	}
	msg := steganography.Decode(msgLen, img)
	return msg, nil
}

// MaxCapacity returns the maximum number of bytes that can be embedded in the image.
func MaxCapacity(imgPath string) (uint32, error) {
	img, err := loadImage(imgPath)
	if err != nil {
		return 0, fmt.Errorf("load image: %w", err)
	}
	return steganography.MaxEncodeSize(img), nil
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}
