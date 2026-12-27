package marked_test

import (
	"fmt"

	"github.com/Clickin/marked-go"
)

func ExampleParse() {
	fmt.Print(marked.Parse("Hello, **world**!", marked.Options{}))
	// Output:
	// <p>Hello, <strong>world</strong>!</p>
}

func ExampleParse_breaks() {
	fmt.Print(marked.Parse("First line\nSecond line", marked.Options{Breaks: true}))
	// Output:
	// <p>First line<br>Second line</p>
}

func ExampleOptions_onTask() {
	marked.Parse("# Today\n\n- [x] Write docs\n- [ ] Publish", marked.Options{
		OnTask: func(row int) {
			fmt.Println("Task on line", row+1)
		},
	})
	// Output:
	// Task on line 3
	// Task on line 4
}
