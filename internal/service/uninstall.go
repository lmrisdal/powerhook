package service

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// component is one removable piece of a powerhook install.
type component struct {
	name   string
	remove func() error
	// config marks the config folder, which --keep-config leaves in place.
	config bool
}

// UninstallOptions choose an unattended uninstall.
type UninstallOptions struct {
	// Yes removes every installed component without asking.
	Yes bool
	// KeepConfig leaves the config (and its token) in place, so a later
	// install picks it up again.
	KeepConfig bool
}

// Uninstall removes powerhook. By default it is interactive: it shows what's
// installed, lets the user pick what to remove, and offers a final
// "everything" option. With opts.Yes it removes everything without asking.
func Uninstall(opts UninstallOptions) error {
	if err := RequireAdmin("uninstall"); err != nil {
		return err
	}
	all, err := installedComponents()
	if err != nil {
		return err
	}
	var comps []component
	for _, c := range all {
		if !(opts.KeepConfig && c.config) {
			comps = append(comps, c)
		}
	}
	if len(comps) == 0 {
		fmt.Println("Nothing to uninstall.")
		return nil
	}
	if opts.Yes {
		return removeComponents(comps, len(all))
	}

	fmt.Println("Installed Powerhook components:")
	for i, c := range comps {
		fmt.Printf("  %d) %s\n", i+1, c.name)
	}
	everythingIdx := len(comps) + 1
	fmt.Printf("  %d) Everything\n", everythingIdx)

	r := bufio.NewReader(os.Stdin)
	sel, err := prompt(r, "Enter numbers (space/comma separated) or 'q' to cancel: ")
	if err != nil || sel == "" || strings.EqualFold(sel, "q") {
		fmt.Println("Cancelled.")
		return nil
	}
	picks, err := parseSelection(sel, everythingIdx)
	if err != nil {
		return err
	}

	var toRemove []component
	for i, c := range comps {
		if picks[everythingIdx] || picks[i+1] {
			toRemove = append(toRemove, c)
		}
	}

	fmt.Println("\nAbout to remove:")
	for _, c := range toRemove {
		fmt.Printf("  - %s\n", c.name)
	}
	ans, _ := prompt(r, "Proceed? [y/N] ")
	if !strings.HasPrefix(strings.ToLower(ans), "y") {
		fmt.Println("Aborted.")
		return nil
	}
	return removeComponents(toRemove, len(all))
}

// removeComponents removes comps in order; installed is how many components
// there were in all, to tell a full uninstall from a partial one.
func removeComponents(comps []component, installed int) error {
	for _, c := range comps {
		log.Printf("removing %s", c.name)
		if err := c.remove(); err != nil {
			return err
		}
	}
	if len(comps) == installed {
		fmt.Println("\nPowerhook has been fully uninstalled.")
	} else {
		fmt.Printf("\nRemoved %d component(s).\n", len(comps))
	}
	return nil
}

func parseSelection(s string, max int) (map[int]bool, error) {
	picks := make(map[int]bool)
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil || n < 1 || n > max {
			return nil, fmt.Errorf("invalid selection %q (choose 1-%d)", f, max)
		}
		picks[n] = true
	}
	return picks, nil
}

func prompt(r *bufio.Reader, q string) (string, error) {
	fmt.Print(q)
	line, err := r.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
