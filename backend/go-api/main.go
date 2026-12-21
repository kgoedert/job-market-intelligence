package main

import "fmt"

func main() {
	applicationName := "job market intelligence"
	language := "Go"

	var desc = buildDescription(applicationName, language)

	fmt.Print(desc)
}

func buildDescription(application, language string) string {
	return fmt.Sprintf("Building %s with %s!", application, language)

}
