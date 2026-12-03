//go:build !auditor

package bootstrap

import laravel "go.laravel.com"

func auditorPackages() []laravel.Package {
	return nil
}
