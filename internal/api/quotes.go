package api

import "math/rand/v2"

// Quote represents a single technology quote.
type Quote struct {
	ID     int    `json:"id"`
	Text   string `json:"text"`
	Author string `json:"author"`
}

var quotes = []Quote{
	{ID: 1, Text: "Talk is cheap. Show me the code.", Author: "Linus Torvalds"},
	{ID: 2, Text: "Programs must be written for people to read, and only incidentally for machines to execute.", Author: "Harold Abelson"},
	{ID: 3, Text: "Any fool can write code that a computer can understand. Good programmers write code that humans can understand.", Author: "Martin Fowler"},
	{ID: 4, Text: "Premature optimization is the root of all evil.", Author: "Donald Knuth"},
	{ID: 5, Text: "Simplicity is the soul of efficiency.", Author: "Austin Freeman"},
	{ID: 6, Text: "The best way to predict the future is to invent it.", Author: "Alan Kay"},
	{ID: 7, Text: "Make it work, make it right, make it fast.", Author: "Kent Beck"},
	{ID: 8, Text: "First, solve the problem. Then, write the code.", Author: "John Johnson"},
	{ID: 9, Text: "The only way to learn a new programming language is by writing programs in it.", Author: "Dennis Ritchie"},
	{ID: 10, Text: "Controlling complexity is the essence of computer programming.", Author: "Brian Kernighan"},
}

// RandomQuote returns a random quote from the collection.
func RandomQuote() Quote {
	return quotes[rand.IntN(len(quotes))]
}
