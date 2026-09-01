package handsamarar

import (
	"net/http"
	"strings"
)

// WithUser reads the user from the session once and puts them in the
// context, so the fifteen handlers that ask do not make fifteen database
// queries.
func (a *App) WithUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Static files never need the user. The browser still sends the
		// session cookie with every CSS, JS and image request, so without
		// this guard each file cost a query for a logged-in user.
		if strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}

		// In development everything on disk is reread — templates,
		// stylesheet and translations. Otherwise you see the key itself
		// and think you mistyped it.
		if IsDevelopment() {
			LastUmsetjingarPåNytt()
		}
		if id, ok := sessionUserID(r); ok {
			if user, err := a.DB.GetUserByID(id); err == nil {
				r = withUser(r, user)
			}
		}
		next.ServeHTTP(w, r)
	})
}
