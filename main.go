package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mailgun/mailgun-go/v4"
)

func main() {
	domain := "your-domain"
	apiKey := "mailgun-api-key"
	sender := "no-reply@" + domain
	recipient := "xxx@example.com"

	subject := "Test Email from Golang"
	htmlBody := `
	<!DOCTYPE html>
	<html>
	<head>
		<meta charset="UTF-8">
		<style>
			body { font-family: Arial, sans-serif; background-color: #f9f9f9; padding: 20px; }
			.container { background-color: #fff; padding: 20px; border-radius: 8px; }
			h1 { color: #333; }
			table { width: 100%; border-collapse: collapse; }
			th, td { padding: 10px; border: 1px solid #ddd; text-align: left; }
			th { background-color: #f2f2f2; }
		</style>
	</head>
	<body>
		<div class="container">
			<h1>Invoice Anda</h1>
			<p>Halo John Doe,</p>
			<p>Berikut invoice terbaru Anda:</p>
			<table>
				<tr>
					<th>Produk</th>
					<th>Qty</th>
					<th>Harga</th>
				</tr>
				<tr>
					<td>Produk A</td>
					<td>2</td>
					<td>50,000</td>
				</tr>
				<tr>
					<td>Produk B</td>
					<td>1</td>
					<td>75,000</td>
				</tr>
			</table>
			<p><strong>Total: 175,000</strong></p>
		</div>
	</body>
	</html>
	`

	mg := mailgun.NewMailgun(domain, apiKey)

	message := mailgun.NewMessage(sender, subject, "", recipient)
	message.SetHTML(htmlBody)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	resp, id, err := mg.Send(ctx, message)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Email berhasil dikirim!\nID: %s\nResponse: %s\n", id, resp)
}
