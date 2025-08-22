package snatch

import (
	"fmt"
	// "github.com/davecgh/go-spew/spew"
	tele "gopkg.in/telebot.v4"
	"io"
	"log"
	"os"
	"time"
)

func snatch(c tele.Context) error {
	bot := c.Bot()
	msg := c.Message()
	if msg == nil {
		return tele.ErrBadContext
	}

	stickerset, err := bot.StickerSet(msg.Sticker.SetName)
	if err != nil {
		return err
	}

	setpath := fmt.Sprintf(".stickers/%v", msg.Sticker.SetName)
	err = os.MkdirAll(setpath, 0o777)
	if err != nil {
		return err
	}

	var total int
	for i, sticker := range stickerset.Stickers {
		rc, err := bot.File(sticker.MediaFile())
		if err != nil {
			log.Println("snatch:", err)
			continue
		}
		defer rc.Close()

		stickerpath := fmt.Sprintf("%v/%v.webm", setpath, i)
		if !sticker.Video {
			stickerpath = fmt.Sprintf("%v/%v.png", setpath, i)
		}
		out, err := os.Create(stickerpath)
		if err != nil {
			log.Println("snatch:", err)
			continue
		}
		defer out.Close()

		_, err = io.Copy(out, rc)
		if err != nil {
			log.Println("snatch:", err)
			continue
		}
		log.Println("snatch: downloaded sticker to", stickerpath)
		total += 1
	}
	log.Printf("snatch: downloaded %v/%v stickers", total, len(stickerset.Stickers))

	return c.Send(fmt.Sprintf("snatch: downloaded %v/%v stickers", total, len(stickerset.Stickers)))
}

func Run(token string) {
	pref := tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
		// Verbose: true,
	}

	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	bot.Handle(tele.OnSticker, snatch)

	bot.Start()
}
