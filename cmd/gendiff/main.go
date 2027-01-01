package main 

import (
	"github.com/urfave/cli/v3"
	"context"
	"os"
	"log"
)

func main() { 
	app := &cli.Command{
		Name: "gendiff", 
		Usage: "Compares two configuration files and shows a difference.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: "format",
				Aliases: []string{"f"},
				Value: "stylish",
				Usage: "output format",
    },
},
	}

		  if err := app.Run(context.Background(), os.Args); err != nil {
        log.Fatal(err)
    }
}
