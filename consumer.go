package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int , ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range ch{
		// Simulate sending email
		smtpHost:= "localhost"
		smtpPort:= 1025
		
		// formattedMsg := fmt.Sprintf(
		// 	"To: %s <%s>\r\nSubject: Welcome!\r\n\r\nHello %s, welcome to our service!\r\n",
		// 	recipient.Name, recipient.Email, recipient.Name,
		// )
		// msg := []byte(formattedMsg)
		
		msg, err := executeTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker %d failed to execute template for %s: %v\n", id, recipient.Email, err)
			continue
		}

		err = smtp.SendMail(fmt.Sprintf("%s:%d", smtpHost, smtpPort), nil, "shauryagupta@gmail.com", []string{recipient.Email}, []byte(msg))

		if err != nil {
			fmt.Printf("Worker %d failed to send email to %s: %v\n", id, recipient.Email, err)
			continue
		}

		fmt.Printf("Worker %d sending email via %s:%d to %s <%s>\n%s\n", id, smtpHost, smtpPort, recipient.Name, recipient.Email, msg)
		time.Sleep(50* time.Millisecond)
	

	}
}