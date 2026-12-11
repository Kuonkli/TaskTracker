package router

import (
	"fmt"
	"sort"

	"github.com/gin-gonic/gin"
)

func ValidatePolicies(
	routes []gin.RouteInfo,
	policies map[RouteKey]Policy,
) error {
	registered := make(map[RouteKey]struct{}, len(routes))

	var missing []string
	var unused []string

	for _, route := range routes {
		key := RouteKey{
			Method: route.Method,
			Path:   route.Path,
		}

		registered[key] = struct{}{}

		if _, exists := policies[key]; !exists {
			missing = append(
				missing,
				fmt.Sprintf("%s %s", key.Method, key.Path),
			)
		}
	}

	for key := range policies {
		if _, exists := registered[key]; !exists {
			unused = append(
				unused,
				fmt.Sprintf("%s %s", key.Method, key.Path),
			)
		}
	}

	sort.Strings(missing)
	sort.Strings(unused)

	if len(missing) == 0 && len(unused) == 0 {
		return nil
	}

	return fmt.Errorf(
		"policy registry mismatch: missing policies: %v; policies without routes: %v",
		missing,
		unused,
	)
}
