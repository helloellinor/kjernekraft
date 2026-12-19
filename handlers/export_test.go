package handlers

// SetCSSBundleDir points the stylesheet handler at another directory and
// returns a function that puts the old one back. The external tests in
// handlers_test run with the package directory as working directory and
// cannot reach the unexported variable themselves.
func SetCSSBundleDir(dir string) (restore func()) {
	gamal := stilarkMappe
	stilarkMappe = dir
	return func() { stilarkMappe = gamal }
}
