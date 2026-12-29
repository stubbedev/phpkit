package main

import (
	"fmt"
	"log"
	"os"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel/config"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

func main() {
	for _, key := range os.Args[2:] {
		if err := configured(os.Args[1], key); err != nil {
			log.Fatal(err)
		}
	}
}

// What does config($key) give once the providers have booted, and from where?
func configured(root, key string) error {
	p, err := plugins.Read(project.Root{Host: composer.OSHost(), Dir: root, Version: token.PHP85})
	if err != nil {
		return err
	}
	c, err := config.Read(p)
	if err != nil {
		return err
	}
	fmt.Println(key, "gives", c.Get(key).Value, "of type", c.Type(key))
	for _, at := range c.Places(key) {
		fmt.Println("from", at.Path, at.Span.Start)
	}
	fmt.Println("all is known:", c.All(key))
	return nil
}
