//go:build windows

package webui

func diskUsage(path string) (uint64, uint64, error) {
	return 0, 0, nil
}
