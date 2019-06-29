package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/kataras/neffos"
	"github.com/kataras/neffos/gorilla"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		panic("expected program to start with 'server' or 'client' argument")
	}
	side := args[0]

	switch side {
	case "server":
		runServer()
	case "client":
		runClient()
	default:
		fmt.Printf("unexpected argument, expected 'server' or 'client' but got '%s'", side)
		os.Exit(1)
	}
}

const namespace = "default"

var errDayOff = errors.New("day off")

func runServer() {
	websocketServer := neffos.New(
		gorilla.DefaultUpgrader,
		neffos.Namespaces{
			namespace: neffos.Events{
				"workday": func(c *neffos.NSConn, msg neffos.Message) error {
					date := string(msg.Body)
					t, err := time.Parse("01-02-2006", date)
					if err != nil {
						return err
					}

					weekday := t.Weekday()

					if weekday == time.Saturday || weekday == time.Sunday {
						return errDayOff
					}

					responseText := fmt.Sprintf("it's %s, do your job.", weekday)
					return neffos.Reply([]byte(responseText))
				},
			},
		})

	router := http.NewServeMux()
	router.Handle("/", websocketServer)

	log.Println("Serving websockets on localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}

func runClient() {
	// Make the client error-aware of the `errDayoff`
	// If that's missing the `Message.Error.Error() string` would still match it
	// but comparison of err == errDayOff wouldn't be a valid one.
	neffos.RegisterKnownError(errDayOff)

	ctx := context.Background()

	client, err := neffos.Dial(ctx,
		gorilla.DefaultDialer,
		"ws://localhost:8080",
		// Empty events because client does not need an event callback in this case.
		// The client is only uses the `Ask` method which allows the caller
		// to manage the response manually even if a local event is not registered at all.
		neffos.Namespaces{namespace: neffos.Events{}},
	)
	if err != nil {
		panic(err)
	}

	c, err := client.Connect(ctx, namespace)
	if err != nil {
		panic(err)
	}

	fmt.Println("Please specify a date of format: mm-dd-yyyy")

	for {
		fmt.Print(">> ")
		var date string
		fmt.Scanln(&date)

		response, err := c.Ask(ctx, "workday", []byte(date))
		if err != nil {
			if err == errDayOff {
				// >> 06-29-2019
				// it's a day off!
				fmt.Println("it's a day off!")
			} else {
				// >> 13-29-2019
				// error received: parsing time "13-29-2019": month out of range
				fmt.Printf("error received: %v\n", err)
			}

			continue
		}

		// >> 06-24-2019
		// it's Monday, do your job.
		fmt.Println(string(response.Body))
	}
}
