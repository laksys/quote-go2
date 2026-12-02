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
	{ID: 11, Text: "Walking on water and developing software from a specification are easy if both are frozen.", Author: "Edward V. Berard"},
	{ID: 12, Text: "It's not a bug; it's an undocumented feature.", Author: "Anonymous"},
	{ID: 13, Text: "Software is a great combination between artistry and engineering.", Author: "Bill Gates"},
	{ID: 14, Text: "Measuring programming progress by lines of code is like measuring aircraft building progress by weight.", Author: "Bill Gates"},
	{ID: 15, Text: "There are only two hard things in computer science: cache invalidation and naming things.", Author: "Phil Karlton"},
	{ID: 16, Text: "Programs are meant to be read by humans and only incidentally for computers to execute.", Author: "Donald Knuth"},
	{ID: 17, Text: "Deleted code is debugged code.", Author: "Jeff Sickel"},
	{ID: 18, Text: "The most disastrous thing that you can ever learn is your first programming language.", Author: "Alan Kay"},
	{ID: 19, Text: "Debugging is twice as hard as writing the code in the first place.", Author: "Brian Kernighan"},
	{ID: 20, Text: "Good code is its own best documentation.", Author: "Steve McConnell"},
	{ID: 21, Text: "Weeks of coding can save you hours of planning.", Author: "Anonymous"},
	{ID: 22, Text: "It works on my machine.", Author: "Every Developer"},
	{ID: 23, Text: "Code is like humor. When you have to explain it, it's bad.", Author: "Cory House"},
	{ID: 24, Text: "Before software can be reusable it first has to be usable.", Author: "Ralph Johnson"},
	{ID: 25, Text: "The function of good software is to make the complex appear to be simple.", Author: "Grady Booch"},
	{ID: 26, Text: "A language that doesn't affect the way you think about programming is not worth knowing.", Author: "Alan Perlis"},
	{ID: 27, Text: "Optimism is an occupational hazard of programming; feedback is the treatment.", Author: "Kent Beck"},
	{ID: 28, Text: "If debugging is the process of removing software bugs, then programming must be the process of putting them in.", Author: "Edsger W. Dijkstra"},
	{ID: 29, Text: "Testing shows the presence, not the absence of bugs.", Author: "Edsger W. Dijkstra"},
	{ID: 30, Text: "Simplicity is prerequisite for reliability.", Author: "Edsger W. Dijkstra"},
	{ID: 31, Text: "There is no programming language, no matter how structured, that will prevent programmers from making bad programs.", Author: "Larry Flon"},
	{ID: 32, Text: "Programming isn't about what you know; it's about what you can figure out.", Author: "Chris Pine"},
	{ID: 33, Text: "The computer was born to solve problems that did not exist before.", Author: "Bill Gates"},
	{ID: 34, Text: "Don't comment bad code — rewrite it.", Author: "Brian Kernighan"},
	{ID: 35, Text: "Give a man a program, frustrate him for a day. Teach a man to program, frustrate him for a lifetime.", Author: "Muhammad Waseem"},
}

// RandomQuote returns a random quote from the collection.
func RandomQuote() Quote {
	return quotes[rand.IntN(len(quotes))]
}
