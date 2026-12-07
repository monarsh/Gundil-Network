//go:build !android

package mobile

import (
	"errors"

	"golang.zx2c4.com/wireguard/tun"
)

func tunFromFD(fd int) (tun.Device, error) {
	return nil, errors.New("fd-based TUN is only supported on Android")
}
