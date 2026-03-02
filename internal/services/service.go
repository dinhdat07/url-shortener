package services

import (
	db "url-shortener/internal/database"
	"url-shortener/internal/models"
	"url-shortener/internal/utils"
)

func ShortenUrl(req models.ShortenRequest) (shortenUrl string, err error) {
	originalUrl := req.URL
	err = utils.ValidateUrl(originalUrl)
	if err != nil {
		return "", err
	}

	id, err := db.InsertURL(originalUrl)
	if err != nil {
		return "", err
	}

	code, err := utils.Base62Encoder(id)
	if err != nil {
		return "", err
	}

	shortenUrl = utils.GenUrl(code)
	return shortenUrl, nil

}

func GetOriginalUrl(code string) (originalUrl string, err error) {
	id, err := utils.Base62Decoder(code)
	if err != nil {
		return "", err
	}

	originalUrl, err = db.GetURLById(id)
	if err != nil {
		return "", err
	}

	return originalUrl, nil

}
