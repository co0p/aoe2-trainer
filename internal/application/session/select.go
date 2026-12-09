package session

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/adapters/jsonfile"
	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// SelectOrder loads the build orders in dir and asks the user to choose one.
func SelectOrder(in io.Reader, out io.Writer, dir string) (*buildorder.BuildOrder, error) {
	orders, err := jsonfile.LoadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("load build orders: %w", err)
	}
	if len(orders) == 0 {
		return nil, fmt.Errorf("no build orders found in %s", dir)
	}

	fmt.Fprintln(out, "Build orders:")
	for i, order := range orders {
		fmt.Fprintf(out, "  %d. %s\n", i+1, order.Name)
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
	return orders[choice-1], nil
}
