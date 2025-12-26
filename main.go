package main

import (
	"bytes"
	"html/template"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	recipientChannel := make(chan Recipient)
	var wg sync.WaitGroup

	// go func() {
	// 	if err := loadRecipient("./recipients.csv", recipientChannel); err != nil {
	// 		fmt.Println("failed to load recipients:", err)
	// 		os.Exit(1)
	// 	}
	// 	close(recipientChannel)
	// }()

	// for rec := range recipientChannel {
	// 	fmt.Printf("%s <%s>\n", rec.Name, rec.Email)
	// }

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := loadRecipient("./recipients.csv", recipientChannel); err != nil {
			println("failed to load recipients:", err.Error())
		}
		close(recipientChannel)
	}()

	workerCount := 5
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
}

func executeTemplate(r Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}
	var tpl bytes.Buffer
	err = t.Execute(&tpl, r)

	if err != nil {
		return "", err
	}
	return tpl.String(), nil
}
