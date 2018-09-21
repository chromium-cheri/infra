package mock

//go:generate mockgen -source ../swarming.go -destination swarming.go -package mock SwarmingClient
