package libbox

type tunnelNameProvider interface {
	TunnelName() string
}

func platformTunnelName(platformInterface PlatformInterface) string {
	provider, ok := platformInterface.(tunnelNameProvider)
	if !ok {
		return ""
	}
	return provider.TunnelName()
}

func resolveTunnelName(fd int32, currentName string, platformName string, underNetworkExtension bool) (string, error) {
	if platformName != "" {
		return platformName, nil
	}
	if currentName != "" {
		return currentName, nil
	}
	name, err := getTunnelName(fd)
	if err == nil {
		return name, nil
	}
	if underNetworkExtension {
		return "", nil
	}
	return "", err
}
