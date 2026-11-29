package channellist

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=channellist_test

// ChannelListServiceGateway is the port the handler uses to get the list.
type ChannelListServiceGateway interface {
	ListChannels() ([]Channel, error)
}
