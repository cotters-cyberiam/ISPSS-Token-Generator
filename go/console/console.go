package console

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"ispss-token/models"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

var (
	colorsOnce sync.Once
	useANSI    bool
)

func ansiSupported() bool {
	colorsOnce.Do(func() {
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			useANSI = false
			return
		}

		handle := windows.Handle(os.Stdout.Fd())
		var mode uint32
		if err := windows.GetConsoleMode(handle, &mode); err != nil {
			useANSI = false
			return
		}

		if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
			useANSI = true
			return
		}

		if err := windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
			useANSI = false
			return
		}

		useANSI = true
	})
	return useANSI
}

func isTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

type ConsoleUI struct{}

func (c *ConsoleUI) SelectMechanism(mechanisms []models.Mechanism) models.Mechanism {
	if !isTerminal() {
		return mechanisms[0]
	}

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return c.selectMechanismFallback(mechanisms)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	index := 0
	canANSI := ansiSupported()

	for {
		if canANSI {
			fmt.Print("\033[2J\033[H")
		}
		fmt.Println("Select a mechanism to authenticate with:")

		for i, mech := range mechanisms {
			if i == index {
				if canANSI {
					fmt.Printf("\033[36m> %s - %s\033[0m\n", mech.Name, mech.PromptSelectMech)
				} else {
					fmt.Printf("> %s - %s\n", mech.Name, mech.PromptSelectMech)
				}
			} else {
				fmt.Printf("  %s - %s\n", mech.Name, mech.PromptSelectMech)
			}
		}

		fmt.Println("\n(Use Up/Down arrow keys, Enter to select)")

		b := make([]byte, 3)
		os.Stdin.Read(b)

		if b[0] == 27 && b[1] == 91 {
			switch b[2] {
			case 65:
				if index > 0 {
					index--
				}
			case 66:
				if index < len(mechanisms)-1 {
					index++
				}
			}
		} else if b[0] == 13 || b[0] == 10 {
			term.Restore(int(os.Stdin.Fd()), oldState)
			return mechanisms[index]
		}
	}
}

func (c *ConsoleUI) selectMechanismFallback(mechanisms []models.Mechanism) models.Mechanism {
	fmt.Println("Select a mechanism to authenticate with:")

	for i, mech := range mechanisms {
		fmt.Printf("  %d. %s - %s\n", i+1, mech.Name, mech.PromptSelectMech)
	}

	for {
		fmt.Printf("Enter number (1-%d): ", len(mechanisms))
		var input string
		fmt.Scanln(&input)
		input = strings.TrimSpace(input)

		num, err := strconv.Atoi(input)
		if err == nil && num >= 1 && num <= len(mechanisms) {
			return mechanisms[num-1]
		}
	}
}

func (c *ConsoleUI) ReadPassword(prompt string) string {
	fmt.Printf("%s: ", prompt)

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return ""
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var password strings.Builder
	buf := make([]byte, 1)
	stdinHandle := windows.Handle(os.Stdin.Fd())

	for {
		waitResult, err := windows.WaitForSingleObject(stdinHandle, windows.INFINITE)
		if err != nil || waitResult != windows.WAIT_OBJECT_0 {
			return password.String()
		}

		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return password.String()
		}

		ch := buf[0]
		if ch == 13 || ch == 10 {
			fmt.Println()
			return password.String()
		}
		if ch == 127 || ch == 8 {
			if password.Len() > 0 {
				s := password.String()
				password.Reset()
				password.WriteString(s[:len(s)-1])
				fmt.Print("\b \b")
			}
		} else if ch >= 32 {
			password.WriteByte(ch)
			fmt.Print("*")
		}
	}
}

func (c *ConsoleUI) ReadInput(prompt string) string {
	fmt.Printf("%s: ", prompt)
	var input string
	fmt.Scanln(&input)
	return input
}

func (c *ConsoleUI) ReadInputWithTimeout(prompt string, timeoutSeconds int) *string {
	fmt.Printf("%s: ", prompt)
	return readCharsWithTimeout(timeoutSeconds)
}

func (c *ConsoleUI) ReadInputSilent(timeoutSeconds int) *string {
	return readCharsWithTimeout(timeoutSeconds)
}

func readCharsWithTimeout(timeoutSeconds int) *string {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		time.Sleep(time.Duration(timeoutSeconds) * time.Second)
		return nil
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var input strings.Builder
	buf := make([]byte, 1)
	stdinHandle := windows.Handle(os.Stdin.Fd())

	for {
		waitResult, err := windows.WaitForSingleObject(stdinHandle, uint32(timeoutSeconds*1000))
		if err != nil || waitResult != windows.WAIT_OBJECT_0 {
			return nil
		}

		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			line := input.String()
			if line == "" {
				return nil
			}
			return &line
		}

		ch := buf[0]
		if ch == 13 || ch == 10 {
			fmt.Print("\r\n")
			line := input.String()
			return &line
		}
		if ch == 127 || ch == 8 {
			if input.Len() > 0 {
				s := input.String()
				input.Reset()
				input.WriteString(s[:len(s)-1])
				fmt.Print("\b \b")
			}
		} else if ch >= 32 {
			input.WriteByte(ch)
			fmt.Print(string(ch))
		}
	}
}

func (c *ConsoleUI) WriteMessage(message string) {
	fmt.Println(message)
}

func (c *ConsoleUI) WriteWarning(message string) {
	if ansiSupported() {
		fmt.Print("\033[33m")
	}
	fmt.Println(message)
	if ansiSupported() {
		fmt.Print("\033[0m")
	}
}

func (c *ConsoleUI) WriteSuccess(message string) {
	if ansiSupported() {
		fmt.Print("\033[32m")
	}
	fmt.Println(message)
	if ansiSupported() {
		fmt.Print("\033[0m")
	}
}

func (c *ConsoleUI) OpenBrowser(url string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func (c *ConsoleUI) Red() string {
	if ansiSupported() {
		return "\033[31m"
	}
	return ""
}

func (c *ConsoleUI) Reset() string {
	if ansiSupported() {
		return "\033[0m"
	}
	return ""
}
