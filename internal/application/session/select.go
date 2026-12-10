package session

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// SelectOrder lists the build orders and asks the user to choose one. A star
// marks a signature strategy. The source of the chosen order is printed.
func SelectOrder(in io.Reader, out io.Writer, orders []*buildorder.BuildOrder) (*buildorder.BuildOrder, error) {
	if len(orders) == 0 {
		return nil, fmt.Errorf("no build orders available")
	}

	fmt.Fprintln(out, "Build orders:")
	for i, order := range orders {
		mark := " "
		if order.Signature {
			mark = "★"
		}
		fmt.Fprintf(out, "  %2d. %s %s  by %s\n", i+1, mark, order.Name, order.Author)
	}

	fmt.Fprint(out, "\nSelect a build order: ")
	scanner := bufio.NewScanner(in)
	if !scanner.Scan() {
		return nil, fmt.Errorf("no selection")
	}

	choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || choice < 1 || choice > len(orders) {
		return nil, fmt.Errorf("invalid selection")
	}

	order := orders[choice-1]
	fmt.Fprintf(out, "Source: %s\n", order.SourceURL)
	return order, nil
}
