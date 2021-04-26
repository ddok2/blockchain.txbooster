package blockchain

import (
	"blockchain.txbooster/utils"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	"github.com/hyperledger/fabric-sdk-go/pkg/client/resmgmt"
	"github.com/hyperledger/fabric-sdk-go/pkg/core/config"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
	"github.com/pkg/errors"
)

type FabricSetup struct {
	ConfigFile      string
	OrgID           string
	OrdererID       string
	ChannelID       string
	ChainCodeID     string
	initialized     bool
	ChannelConfig   string
	ChainCodeGoPath string
	ChainCodePath   string
	OrgAdmin        string
	OrgName         string
	UserName        string
	client          *channel.Client
	admin           *resmgmt.Client
	sdk             *fabsdk.FabricSDK
	event           *event.Client
}

var logger = utils.NewLogger()

// Initialize reads the configuration file and sets up the client, chain and event hub
func (setup *FabricSetup) Initialize() error {

	// Add parameters for the initialization
	if setup.initialized {
		return errors.New("sdk already initialized")
	}

	// Initialize the SDK with the configuration file
	sdk, err := fabsdk.New(config.FromFile(setup.ConfigFile))
	if err != nil {
		return errors.WithMessage(err, "Failed to create new SDK")
	}
	setup.sdk = sdk
	logger.Info("SDK created")
	logger.Info("Initialization Successful")

	setup.initialized = true

	return nil
}

func (setup *FabricSetup) CreateClient() error {
	var err error
	clientContext := setup.sdk.ChannelContext(
		setup.ChannelID,
		fabsdk.WithUser(setup.UserName),
		fabsdk.WithOrg(setup.OrgName),
	)
	setup.client, err = channel.New(clientContext)
	if err != nil {
		return errors.WithMessage(err, "failed to create new channel client")
	}
	logger.Info("Channel client created")

	setup.event, err = event.New(clientContext)
	if err != nil {
		return errors.WithMessage(err, "failed to create new event client")
	}
	logger.Info("Event client created")

	return nil
}

func (setup *FabricSetup) CloseSDK() {
	if setup.sdk != nil {
		setup.sdk.Close()
	}
}
