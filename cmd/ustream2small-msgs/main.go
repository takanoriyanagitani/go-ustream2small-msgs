package main

import (
	"context"
	"iter"
	"log"
	"os"

	um "github.com/takanoriyanagitani/go-ustream2small-msgs"
)

var spat um.StreamPath = um.StreamPath(os.Getenv("ENV_PATH_TO_UNIX_SOCKET"))
var sadr um.StreamAddr = spat.ToAddr()

func sub(_ context.Context) error {
	slis, err := sadr.ListenUnix()
	if nil != err {
		return err
	}
	defer slis.Close()

	scon, err := slis.AcceptUnix()
	if nil != err {
		return err
	}
	defer scon.Close()

	var msgs iter.Seq2[*um.SmallMessage, error] = scon.ToMessages()

	var msgcnt int = 0

	for msg, err := range msgs {
		if nil != err {
			return err
		}

		msgcnt += 1
		var msglen int = msg.Length()

		log.Printf("%v msg got: len=%v\n", msgcnt, msglen)
	}

	return nil
}

func main() {
	err := sub(context.Background())
	if nil != err {
		log.Printf("%v\n", err)
	}
}
